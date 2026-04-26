package geo

import (
	"encoding/json"
	"strings"
	"time"
)

type GeoService struct{}

func NewGeoService() *GeoService {
	return &GeoService{}
}

type ArticleContent struct {
	Title      string
	Content    string
	Excerpt    string
	Author     string
	PublishedAt time.Time
	UpdatedAt   time.Time
}

type AiSummary struct {
	Summary      string   `json:"summary"`
	KeyPoints    []string `json:"key_points"`
	TargetAudience string `json:"target_audience"`
	ReadTime     int      `json:"read_time_minutes"`
}

func (s *GeoService) GenerateAiSummary(content ArticleContent) (*AiSummary, error) {
	summary := s.generateSummary(content)
	keyPoints := s.extractKeyPoints(content.Content)
	readTime := s.calculateReadTime(content.Content)

	return &AiSummary{
		Summary:       summary,
		KeyPoints:     keyPoints,
		TargetAudience: s.detectTargetAudience(content.Content),
		ReadTime:      readTime,
	}, nil
}

func (s *GeoService) generateSummary(content ArticleContent) string {
	words := strings.Fields(content.Content)
	totalWords := len(words)
	
	var summary string
	if totalWords > 100 {
		summary = words[0:50]
	} else {
		summary = words[0:]
	}
	
	if content.Title != "" {
		summary = append([]string{content.Title}, summary...)
	}
	
	return strings.Join(summary, "")[:200] + "..."
}

func (s *GeoService) extractKeyPoints(content string) []string {
	sentences := strings.Split(content, "。")
	var keyPoints []string
	
	keywords := []string{"重要", "关键", "必须", "需要", "建议", "最佳", "推荐"}
	
	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) < 10 {
			continue
		}
		
		for _, keyword := range keywords {
			if strings.Contains(sentence, keyword) {
				keyPoints = append(keyPoints, sentence)
				break
			}
		}
	}
	
	if len(keyPoints) > 5 {
		keyPoints = keyPoints[:5]
	}
	
	return keyPoints
}

func (s *GeoService) detectTargetAudience(content string) string {
	audiences := map[string][]string{
		"初学者":    {"入门", "基础", "初学者", "开始", "第一步"},
		"进阶用户":   {"高级", "深入", "优化", "扩展", "进阶"},
		"开发者":    {"API", "代码", "函数", "实现", "开发"},
		"运维人员":   {"部署", "配置", "服务器", "监控", "运维"},
	}
	
	contentLower := strings.ToLower(content)
	maxCount := 0
	audience := "通用"
	
	for aud, keywords := range audiences {
		count := 0
		for _, kw := range keywords {
			count += strings.Count(contentLower, strings.ToLower(kw))
		}
		if count > maxCount {
			maxCount = count
			audience = aud
		}
	}
	
	return audience
}

func (s *GeoService) calculateReadTime(content string) int {
	words := len(strings.Fields(content))
	minutes := words / 200
	if minutes < 1 {
		minutes = 1
	}
	return minutes
}

type FAQItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type FaqCollection struct {
	Items []FAQItem `json:"items"`
}

func (s *GeoService) GenerateFAQ(content string, count int) (*FaqCollection, error) {
	faqs := s.extractFAQFromContent(content, count)
	
	if len(faqs) < count {
		faqs = append(faqs, s.generateDefaultFAQs(count-len(faqs))...)
	}
	
	return &FaqCollection{Items: faqs}, nil
}

func (s *GeoService) extractFAQFromContent(content string, count int) []FAQItem {
	var faqs []FAQItem
	sentences := strings.Split(content, "。")
	
	questionPatterns := []string{
		"什么是", "如何", "怎么", "为什么", "哪个", "什么",
		"哪些", "怎样", "如何进行", "能否", "是否",
	}
	
	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if len(sentence) < 20 {
			continue
		}
		
		for _, pattern := range questionPatterns {
			if strings.Contains(sentence, pattern) && len(faqs) < count {
				question := s.convertToQuestion(sentence)
				if question != "" {
					faqs = append(faqs, FAQItem{
						Question: question,
						Answer:   sentence + "。",
					})
					break
				}
			}
		}
	}
	
	return faqs
}

func (s *GeoService) convertToQuestion(sentence string) string {
	if strings.Contains(sentence, "什么是") {
		return sentence
	}
	if strings.Contains(sentence, "如何") {
		return strings.Replace(sentence, "如何", "如何进行？", 1)
	}
	if strings.Contains(sentence, "怎么") {
		return strings.Replace(sentence, "怎么", "怎么进行？", 1)
	}
	if strings.Contains(sentence, "为什么") {
		return sentence
	}
	return ""
}

func (s *GeoService) generateDefaultFAQs(count int) []FAQItem {
	defaultFAQs := []FAQItem{
		{Question: "这个教程适合谁？", Answer: "本教程适合希望学习和掌握相关技术的开发者。"},
		{Question: "需要什么基础？", Answer: "建议具备基本的编程知识和相关领域的基础概念。"},
		{Question: "学习完成后能做什么？", Answer: "完成后将能够独立完成相关项目的开发和部署。"},
	}
	
	if count > len(defaultFAQs) {
		count = len(defaultFAQs)
	}
	return defaultFAQs[:count]
}

type Entity struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	aliases  []string `json:"aliases,omitempty"`
}

type EntityCollection struct {
	Entities []Entity `json:"entities"`
}

func (s *GeoService) ExtractEntities(content string) (*EntityCollection, error) {
	var entities []Entity
	
	techTerms := map[string]string{
		"Vue":       "框架",
		"React":     "框架",
		"Nuxt":      "框架",
		"Go":        "语言",
		"TypeScript": "语言",
		"Docker":    "工具",
		"Kubernetes": "工具",
		"API":       "概念",
		"REST":      "概念",
		"GraphQL":   "概念",
	}
	
	for term, typ := range techTerms {
		if strings.Contains(content, term) {
			entities = append(entities, Entity{
				Name: term,
				Type: typ,
			})
		}
	}
	
	if len(entities) > 10 {
		entities = entities[:10]
	}
	
	return &EntityCollection{Entities: entities}, nil
}

type ContentOutline struct {
	Title    string     `json:"title"`
	Sections []Section  `json:"sections"`
}

type Section struct {
	Heading string `json:"heading"`
	Level   int    `json:"level"`
}

func (s *GeoService) GenerateOutline(content string) (*ContentOutline, error) {
	lines := strings.Split(content, "\n")
	var sections []Section
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			level := len(strings.Split(line, " ")[0])
			if level <= 3 {
				heading := strings.TrimPrefix(line, strings.Repeat("#", level))
				heading = strings.TrimSpace(heading)
				
				if heading != "" {
					sections = append(sections, Section{
						Heading: heading,
						Level:   level,
					})
				}
			}
		}
	}
	
	if len(sections) == 0 {
		paragraphs := strings.Split(content, "\n\n")
		for i, para := range paragraphs {
			if len(para) > 10 && i < 5 {
				sections = append(sections, Section{
					Heading: strings.Split(para, "\n")[0][:50],
					Level:   2,
				})
			}
		}
	}
	
	return &ContentOutline{
		Title:    "目录",
		Sections: sections,
	}, nil
}

func (s *GeoService) ToJsonLd(data interface{}) (string, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(jsonData), nil
}
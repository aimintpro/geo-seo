export interface GEOData {
  summary: string;
  keyTakeaways: string[];
  targetAudience?: string;
  readingTime: number;
  faq: FAQItem[];
  entities: Entity[];
  outline: ContentOutline;
}

export interface FAQItem {
  question: string;
  answer: string;
}

export interface Entity {
  name: string;
  type: string;
}

export interface ContentOutline {
  title: string;
  sections: OutlineSection[];
}

export interface OutlineSection {
  heading: string;
  level: number;
}

export function extractEntities(text: string): Entity[] {
  const entities: Entity[] = [];
  const techPatterns = [
    /\b(JavaScript|TypeScript|Python|Go|Rust|Java|React|Vue|Angular|Astro|Next\.js|Nuxt|Gin|Fiber|Laravel|Django|Flask|Spring)/gi,
    /\b(API|REST|GraphQL|gRPC|WebSocket|JWT|OAuth)/gi,
    /\b(Docker|Kubernetes|GitHub Actions|CI\/CD|API Gateway)/gi,
    /\b(AWS|Azure|GCP|Vercel|Netlify|Cloudflare)/gi,
    /\b(SEO|GEO|Sitemap|RSS|Open Graph|Twitter Card)/gi,
    /\b(AI|ML|LLM|GPT|Claude|Machine Learning|Deep Learning)/gi,
  ];
  
  const entityTypeMap: Record<number, string> = {
    0: '编程语言',
    1: '框架',
    2: '协议',
    3: '工具',
    4: '云服务',
    5: '优化',
    6: 'AI',
  };
  
  techPatterns.forEach((pattern, index) => {
    const matches = text.match(pattern);
    if (matches) {
      const uniqueMatches = [...new Set(matches)];
      uniqueMatches.forEach(match => {
        entities.push({
          name: match,
          type: entityTypeMap[index] || '技术',
        });
      });
    }
  });
  
  return entities;
}

export function generateKeyTakeaways(content: string, count: number = 5): string[] {
  const sentences = content
    .replace(/<[^>]*>/g, '')
    .split(/[.!?]+/)
    .filter(s => s.trim().length > 20)
    .map(s => s.trim());
  
  const takeaways: string[] = [];
  
  sentences.slice(0, Math.min(count * 2, sentences.length).forEach((sentence, index) => {
    if (takeaways.length < count && sentence.length > 30) {
      takeaways.push(sentence);
    }
  });
  
  return takeaways.slice(0, count);
}

export function generateOutline(content: string): ContentOutline {
  const headings: OutlineSection[] = [];
  const headingPattern = /^#{1,6}\s+(.+)$/gm;
  let match;
  
  while ((match = headingPattern.exec(content)) !== null) {
    const level = match[0].indexOf(' ');
    const heading = match[1].trim();
    headings.push({
      heading,
      level,
    });
  }
  
  if (headings.length === 0) {
    const sentences = content.replace(/<[^>]*>/g, '').split(/[.!?]+/);
    const title = sentences[0]?.trim() || '文章内容';
    return {
      title: title.slice(0, 50),
      sections: [],
    };
  }
  
  return {
    title: headings[0]?.heading || '文章内容',
    sections: headings.slice(1),
  };
}

export function generateFAQ(content: string): FAQItem[] {
  const faqs: FAQItem[] = [];
  
  const qaPattern = /(?:Q:|问题：)(.+?)(?:A:|答案：)(.+?)(?=(?:Q:|问题：)|$)/gs;
  let match;
  
  while ((match = qaPattern.exec(content)) !== null) {
    if (match[1] && match[2]) {
      faqs.push({
        question: match[1].trim(),
        answer: match[2].trim(),
      });
    }
  }
  
  return faqs;
}

export function generateSummary(content: string, maxLength: number = 200): string {
  const plainText = content
    .replace(/<[^>]*>/g, '')
    .replace(/\s+/g, ' ')
    .trim();
  
  const sentences = plainText.split(/[.!?]+/).filter(s => s.trim().length > 20);
  
  let summary = '';
  for (const sentence of sentences) {
    if ((summary + sentence).length > maxLength) break;
    summary += sentence + '. ';
  }
  
  return summary.trim() || plainText.slice(0, maxLength);
}

export function calculateReadingTime(content: string, wordsPerMinute: number = 200): number {
  const words = content.trim().split(/\s+/).length;
  return Math.ceil(words / wordsPerMinute);
}

export function generateTargetAudience(topics: string[]): string {
  const audienceMap: Record<string, string[]> = {
    'frontend': ['前端开发者', '全栈开发者', 'UI/UX 设计师'],
    'backend': ['后端开发者', 'DevOps 工程师', '系统架构师'],
    'ai': ['AI 研究者', '数据科学家', '机器学习工程师'],
    'devops': ['DevOps 工程师', '系统管理员', '云工程师'],
    'default': ['开发者', '技术爱好者', '产品经理'],
  };
  
  const audiences = new Set<string>();
  
  topics.forEach(topic => {
    const lowerTopic = topic.toLowerCase();
    for (const [key, value] of Object.entries(audienceMap)) {
      if (lowerTopic.includes(key)) {
        value.forEach(a => audiences.add(a));
      }
    }
  });
  
  if (audiences.size === 0) {
    return audienceMap.default.join('、');
  }
  
  return Array.from(audiences).join('、');
}

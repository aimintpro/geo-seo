package seo

import (
	"encoding/json"
	"time"
)

type StructuredData struct{}

func NewStructuredData() *StructuredData {
	return &StructuredData{}
}

type WebSiteSD struct {
	Type       string `json:"@type"`
	Name       string `json:"name"`
	URL        string `json:"url"`
	Desc       string `json:"description"`
	SearchType string `json:"potentialAction.@type"`
	SearchURL  string `json:"potentialAction.target.@type"`
	SearchTemplate string `json:"potentialAction.target.templateUrl"`
	QueryInput string `json:"potentialAction.query-input"`
}

func (sd *StructuredData) GenerateWebSite(siteName, siteUrl, siteDesc string) string {
	ws := WebSiteSD{
		Type:           "WebSite",
		Name:           siteName,
		URL:            siteUrl,
		Desc:           siteDesc,
		SearchType:     "SearchAction",
		SearchTemplate: siteUrl + "/search?q={search_term_string}",
		QueryInput:     "required name=search_term_string",
	}
	data, _ := json.Marshal(ws)
	return string(data)
}

type OrganizationSD struct {
	Type      string `json:"@type"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Logo      string `json:"logo"`
	Contact   string `json:"contactPoint,omitempty"`
	Social    []SocialLink `json:"sameAs,omitempty"`
}

type SocialLink struct {
	Type string `json:"@type"`
	URL  string `json:"url"`
}

func (sd *StructuredData) GenerateOrganization(name, url, logo string, social []string) string {
	org := OrganizationSD{
		Type:   "Organization",
		Name:   name,
		URL:    url,
		Logo:   logo,
		Social: make([]SocialLink, len(social)),
	}
	for i, s := range social {
		org.Social[i] = SocialLink{Type: "WebPage", URL: s}
	}
	data, _ := json.Marshal(org)
	return string(data)
}

type ArticleSD struct {
	Type        string    `json:"@type"`
	Headline    string    `json:"headline"`
	Desc        string    `json:"description"`
	Image       string    `json:"image"`
	Author      string    `json:"author.@type"`
	AuthorName  string    `json:"author.name"`
	PubDate     time.Time `json:"datePublished"`
	ModDate     time.Time `json:"dateModified"`
	PubName     string    `json:"publisher.@type"`
	PubNameStr  string    `json:"publisher.name"`
	URL         string    `json:"url"`
	MainEntity  string    `json:"mainEntityOfPage.@id"`
}

func (sd *StructuredData) GenerateArticle(title, desc, image, author, siteUrl, articleUrl string, publishedAt, updatedAt time.Time) string {
	article := ArticleSD{
		Type:        "Article",
		Headline:    title,
		Desc:        desc,
		Image:       image,
		Author:      "Person",
		AuthorName:  author,
		PubDate:     publishedAt,
		ModDate:     updatedAt,
		PubName:     "Organization",
		PubNameStr:  siteUrl,
		URL:         siteUrl + articleUrl,
		MainEntity:  siteUrl + articleUrl,
	}
	data, _ := json.Marshal(article)
	return string(data)
}

type BreadcrumbItem struct {
	Type   string `json:"@type"`
	Name   string `json:"name"`
	URL    string `json:"item"`
}

type BreadcrumbSD struct {
	Type  string          `json:"@type"`
	Items []BreadcrumbItem `json:"itemListElement"`
}

func (sd *StructuredData) GenerateBreadcrumb(items map[string]string) string {
	itemsList := make([]BreadcrumbItem, 0, len(items))
	for name, url := range items {
		itemsList = append(itemsList, BreadcrumbItem{
			Type:   "ListItem",
			Name:   name,
			URL:    url,
		})
	}
	bc := BreadcrumbSD{
		Type:  "BreadcrumbList",
		Items: itemsList,
	}
	data, _ := json.Marshal(bc)
	return string(data)
}

type FAQItem struct {
	Type      string `json:"@type"`
	Name     string `json:"name"`
	Accepted string `json:"acceptedAnswer.@type"`
	Answer   string `json:"acceptedAnswer.text"`
}

type FAQSD struct {
	Type  string    `json:"@type"`
	Items []FAQItem `json:"mainEntity"`
}

func (sd *StructuredData) GenerateFAQ(questions []map[string]string) string {
	items := make([]FAQItem, len(questions))
	for i, q := range questions {
		items[i] = FAQItem{
			Type:      "Question",
			Name:     q["question"],
			Accepted: "Answer",
			Answer:   q["answer"],
		}
	}
	faq := FAQSD{
		Type:  "FAQPage",
		Items: items,
	}
	data, _ := json.Marshal(faq)
	return string(data)
}

type CollectionPageSD struct {
	Type        string   `json:"@type"`
	Name        string   `json:"name"`
	Desc        string   `json:"description"`
	URL         string   `json:"url"`
	ItemList    []ItemEl `json:"itemListElement"`
}

type ItemEl struct {
	Type    string `json:"@type"`
	Pos     int    `json:"position"`
	URL     string `json:"item.url"`
	Title   string `json:"item.name"`
}

func (sd *StructuredData) GenerateCollection(name, desc, url string, articles []map[string]string) string {
	items := make([]ItemEl, len(articles))
	for i, a := range articles {
		items[i] = ItemEl{
			Type:  "ListItem",
			Pos:   i + 1,
			URL:   url + "/article/" + a["slug"],
			Title: a["title"],
		}
	}
	cp := CollectionPageSD{
		Type:     "CollectionPage",
		Name:     name,
		Desc:     desc,
		URL:      url,
		ItemList: items,
	}
	data, _ := json.Marshal(cp)
	return string(data)
}
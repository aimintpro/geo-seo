package dto

import (
	"time"
)

type ArticleDTO struct {
	ID              uint           `json:"id"`
	Title          string         `json:"title"`
	Slug           string         `json:"slug"`
	Content        string         `json:"content"`
	Excerpt        string         `json:"excerpt"`
	CoverImage     string         `json:"cover_image"`
	Status         string         `json:"status"`
	CategoryID     uint           `json:"category_id"`
	ViewCount      int            `json:"view_count"`
	PublishedAt    *time.Time     `json:"published_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	SeoTitle       string         `json:"seo_title"`
	SeoDescription string         `json:"seo_description"`
	AiSummary      string         `json:"ai_summary"`
	KeyTakeaways   []string       `json:"key_takeaways"`
	EntityKeywords []string       `json:"entity_keywords"`
	FaqItems       []FAQItemDTO   `json:"faq_items"`
	ContentOutline interface{}    `json:"content_outline"`
	Category       *CategoryDTO   `json:"category,omitempty"`
	Tags           []TagDTO       `json:"tags,omitempty"`
}

type FAQItemDTO struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type CreateArticleRequest struct {
	Title          string       `json:"title" binding:"required"`
	Slug           string       `json:"slug"`
	Content        string       `json:"content" binding:"required"`
	Excerpt        string       `json:"excerpt"`
	CoverImage     string       `json:"cover_image"`
	Status         string       `json:"status"`
	CategoryID     uint         `json:"category_id"`
	TagIDs         []uint       `json:"tag_ids"`
	SeoTitle       string       `json:"seo_title"`
	SeoDescription string       `json:"seo_description"`
	AiSummary      string       `json:"ai_summary"`
	KeyTakeaways   []string     `json:"key_takeaways"`
	FaqItems       []FAQItemDTO `json:"faq_items"`
}

type UpdateArticleRequest struct {
	Title          string       `json:"title"`
	Slug           string       `json:"slug"`
	Content        string       `json:"content"`
	Excerpt        string       `json:"excerpt"`
	CoverImage     string       `json:"cover_image"`
	Status         string       `json:"status"`
	CategoryID     uint         `json:"category_id"`
	TagIDs         []uint       `json:"tag_ids"`
	SeoTitle       string       `json:"seo_title"`
	SeoDescription string       `json:"seo_description"`
	AiSummary      string       `json:"ai_summary"`
	KeyTakeaways   []string     `json:"key_takeaways"`
	FaqItems       []FAQItemDTO `json:"faq_items"`
}

type ArticleListDTO struct {
	ID          uint         `json:"id"`
	Title       string       `json:"title"`
	Slug        string       `json:"slug"`
	Excerpt     string       `json:"excerpt"`
	CoverImage  string       `json:"cover_image"`
	Status      string       `json:"status"`
	ViewCount   int          `json:"view_count"`
	PublishedAt *time.Time   `json:"published_at,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	Category    *CategoryDTO `json:"category,omitempty"`
	Tags        []TagDTO     `json:"tags,omitempty"`
}

type CategoryDTO struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Order       int    `json:"order"`
}

type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Order       int    `json:"order"`
}

type UpdateCategoryRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Order       int    `json:"order"`
}

type TagDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CreateTagRequest struct {
	Name string `json:"name" binding:"required"`
	Slug string `json:"slug"`
}

type UpdateTagRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

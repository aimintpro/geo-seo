package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type StringArray []string

func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, s)
}

func (s StringArray) Value() (driver.Value, error) {
	return json.Marshal(s)
}

type FAQItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type FAQArray []FAQItem

func (f *FAQArray) Scan(value interface{}) error {
	if value == nil {
		*f = []FAQItem{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, f)
}

func (f FAQArray) Value() (driver.Value, error) {
	return json.Marshal(f)
}

type ContentOutline struct {
	Title   string           `json:"title"`
	Sections []OutlineSection `json:"sections"`
}

type OutlineSection struct {
	Heading string `json:"heading"`
	Level   int    `json:"level"`
}

func (c *ContentOutline) Scan(value interface{}) error {
	if value == nil {
		*c = ContentOutline{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, c)
}

func (c ContentOutline) Value() (driver.Value, error) {
	return json.Marshal(c)
}

type Article struct {
	ID             uint         `gorm:"primaryKey" json:"id"`
	Title          string       `gorm:"size:200;not null" json:"title"`
	Slug           string       `gorm:"size:200;uniqueIndex" json:"slug"`
	Content        string       `gorm:"type:text" json:"content"`
	Excerpt        string       `gorm:"size:500" json:"excerpt"`
	CoverImage     string       `gorm:"size:255" json:"cover_image"`
	Status         string       `gorm:"size:20;default:'draft'" json:"status"`
	CategoryID     uint         `gorm:"index" json:"category_id"`
	ViewCount      int          `gorm:"default:0" json:"view_count"`
	PublishedAt    *time.Time   `json:"published_at,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`

	SeoTitle       string       `gorm:"size:200" json:"seo_title"`
	SeoDescription string       `gorm:"size:300" json:"seo_description"`

	AiSummary      string       `gorm:"type:text" json:"ai_summary"`
	KeyTakeaways   StringArray  `gorm:"type:text" json:"key_takeaways"`
	EntityKeywords StringArray  `gorm:"type:text" json:"entity_keywords"`
	FaqItems       FAQArray     `gorm:"type:text" json:"faq_items"`
	ContentOutline ContentOutline `gorm:"type:text" json:"content_outline"`

	Category       *Category    `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags           []Tag        `gorm:"many2many:article_tags" json:"tags,omitempty"`
}

func (Article) TableName() string {
	return "articles"
}
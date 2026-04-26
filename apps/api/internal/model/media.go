package model

import (
	"time"

	"gorm.io/gorm"
)

type MediaFile struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Filename    string        `gorm:"size:255;not null" json:"filename"`
	OriginalName string        `gorm:"size:255" json:"original_name"`
	URL         string        `gorm:"size:500;not null" json:"url"`
	MimeType    string        `gorm:"size:100" json:"mime_type"`
	Size        int64         `gorm:"default:0" json:"size"`
	Category    string        `gorm:"size:50" json:"category"`
	UploaderID  uint         `json:"uploader_id"`
	ArticleID   *uint        `gorm:"index" json:"article_id,omitempty"`
}

func (MediaFile) TableName() string {
	return "media_files"
}

type Comment struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	ArticleID uint      `gorm:"index;not null" json:"article_id"`
	UserID    uint      `json:"user_id"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	ParentID  *uint    `gorm:"index" json:"parent_id,omitempty"`
	Status    string    `gorm:"size:50;default:pending" json:"status"`
}

func (Comment) TableName() string {
	return "comments"
}

type Topic struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Slug        string    `gorm:"size:255;uniqueIndex;not null" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	CoverImage  string    `gorm:"size:500" json:"cover_image"`
	Featured    bool      `gorm:"default:false" json:"featured"`
	ArticleCount int      `gorm:"default:0" json:"article_count"`
}

func (Topic) TableName() string {
	return "topics"
}

type TopicArticle struct {
	TopicID   uint `gorm:"primaryKey"`
	ArticleID uint `gorm:"primaryKey"`
	SortOrder int  `gorm:"default:0" json:"sort_order"`
}

func (TopicArticle) TableName() string {
	return "topic_articles"
}
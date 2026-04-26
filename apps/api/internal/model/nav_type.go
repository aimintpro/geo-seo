package model

import "time"

type NavType struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Slug        string    `gorm:"size:100;uniqueIndex" json:"slug"`
	Description string    `gorm:"size:300" json:"description"`
	Icon        string    `gorm:"size:100" json:"icon"`
	Color       string    `gorm:"size:20" json:"color"`
	Order       int       `gorm:"default:0" json:"order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Links       []NavLink `gorm:"foreignKey:NavTypeID" json:"links,omitempty"`
}

func (NavType) TableName() string {
	return "nav_types"
}

type NavLink struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:200;not null" json:"title"`
	Description string    `gorm:"size:500" json:"description"`
	URL         string    `gorm:"size:255;not null" json:"url"`
	Logo        string    `gorm:"size:255" json:"logo"`
	NavTypeID   uint      `gorm:"index" json:"nav_type_id"`
	Status      string    `gorm:"size:20;default:'active'" json:"status"`
	Order       int       `gorm:"default:0" json:"order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (NavLink) TableName() string {
	return "nav_links"
}
package model

import "time"

type NavItem struct {
	ID       uint      `gorm:"primaryKey" json:"id"`
	Label    string    `gorm:"size:100;not null" json:"label"`
	Path     string    `gorm:"size:255" json:"path"`
	Icon     string    `gorm:"size:100" json:"icon"`
	Order    int       `gorm:"default:0" json:"order"`
	Status   string    `gorm:"size:20;default:'active'" json:"status"`
	ParentID *uint     `gorm:"index" json:"parent_id,omitempty"`
	Type     string    `gorm:"size:50;default:'link'" json:"type"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (NavItem) TableName() string {
	return "nav_items"
}

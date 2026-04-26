package model

import "time"

type FooterConfig struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	BrandName    string    `gorm:"size:100" json:"brand_name"`
	BrandLogo    string    `gorm:"size:255" json:"brand_logo"`
	BrandDesc    string    `gorm:"size:500" json:"brand_desc"`
	Copyright     string    `gorm:"size:200" json:"copyright"`
	IcpNumber    string    `gorm:"size:100" json:"icp_number"`
	PoliceNumber string    `gorm:"size:100" json:"police_number"`
	SocialLinks   string    `gorm:"type:text" json:"social_links"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Columns      []FooterColumn `gorm:"foreignKey:FooterID" json:"columns,omitempty"`
}

func (FooterConfig) TableName() string {
	return "footer_configs"
}

type FooterColumn struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:100;not null" json:"title"`
	Order     int       `gorm:"default:0" json:"order"`
	FooterID  uint      `gorm:"index" json:"footer_id"`
	Links     string    `gorm:"type:text" json:"links"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (FooterColumn) TableName() string {
	return "footer_columns"
}

package model

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	log.Println("Starting database migration...")

	err := db.AutoMigrate(
		&User{},
		&Category{},
		&Tag{},
		&Article{},
		&NavItem{},
		&FooterConfig{},
		&FooterColumn{},
		&NavType{},
		&NavLink{},
	)

	if err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	log.Println("Database migration completed")
	return nil
}

func SeedData(db *gorm.DB) error {
	log.Println("Seeding initial data...")

	var count int64
	db.Model(&User{}).Count(&count)

	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := User{
			Username: "admin",
			Email:    "admin@example.com",
			Password: string(hashedPassword),
			Nickname: "Administrator",
			Role:     "admin",
		}

		if err := db.Create(&admin).Error; err != nil {
			log.Printf("Failed to create admin user: %v", err)
		} else {
			log.Println("Default admin user created")
		}
	}

	db.Model(&FooterConfig{}).Count(&count)
	if count == 0 {
		footer := FooterConfig{
			BrandName: "AI Nav Site",
			BrandDesc: "Your AI Navigation Hub",
			Copyright: "© 2024 AI Nav Site. All rights reserved.",
			SocialLinks: `[{"name":"GitHub","url":"https://github.com"},{"name":"Twitter","url":"https://twitter.com"}]`,
		}

		if err := db.Create(&footer).Error; err != nil {
			log.Printf("Failed to create footer config: %v", err)
		} else {
			log.Println("Default footer config created")
		}
	}

	log.Println("Data seeding completed")
	return nil
}
package handler

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"blog-api/internal/model"
)

func InitDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := model.AutoMigrate(db); err != nil {
		return nil, err
	}

	return db, nil
}
package main

import (
	"log"

	"api/internal/config"
	"api/internal/handler"
	"api/internal/middleware"
	"api/internal/model"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if err := model.SeedData(db); err != nil {
		log.Printf("Failed to seed data: %v", err)
	}

	middleware.SetJWTSecret(cfg.JWTSecret)

	r := handler.SetupRouter(db)

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

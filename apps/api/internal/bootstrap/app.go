package bootstrap

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/your-org/ai-blog-platform/apps/api/internal/config"
	"github.com/your-org/ai-blog-platform/apps/api/internal/handler"
	"gorm.io/gorm"
)

type App struct {
	cfg    *config.Config
	db     *gorm.DB
	router *gin.Engine
}

func NewApp() (*App, error) {
	cfg := config.Load()

	os.MkdirAll("./data", 0755)

	db, err := config.InitDB(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	handler.SetupRoutes(router, db, cfg)

	return &App{
		cfg:    cfg,
		db:     db,
		router: router,
	}, nil
}

func (a *App) Run() error {
	log.Printf("Server starting on port %s", a.cfg.ServerPort)
	return a.router.Run(fmt.Sprintf(":%s", a.cfg.ServerPort))
}

func init() {
	gin.SetMode(gin.ReleaseMode)
}

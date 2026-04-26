package handler

import (
	"api/internal/middleware"
	"api/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	navRepo := repository.NewNavRepository(db)
	footerRepo := repository.NewFooterRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	tagRepo := repository.NewTagRepository(db)
	navTypeRepo := repository.NewNavTypeRepository(db)
	userRepo := repository.NewUserRepository(db)

	navHandler := NewNavHandler(navRepo)
	footerHandler := NewFooterHandler(footerRepo)
	articleHandler := NewArticleHandler(articleRepo)
	categoryHandler := NewCategoryHandler(categoryRepo)
	tagHandler := NewTagHandler(tagRepo)
	navTypeHandler := NewNavTypeHandler(navTypeRepo)
	authHandler := NewAuthHandler(userRepo)
	userHandler := NewUserHandler(userRepo)

	v1 := r.Group("/api/v1")
	{
		public := v1.Group("/public")
		{
			public.GET("/nav", navHandler.GetAll)
			public.GET("/footer", footerHandler.Get)
			public.GET("/articles", articleHandler.GetAll)
			public.GET("/articles/:slug", articleHandler.GetBySlug)
			public.GET("/categories", categoryHandler.GetAll)
			public.GET("/categories/:slug", categoryHandler.GetBySlug)
			public.GET("/tags", tagHandler.GetAll)
			public.GET("/tags/:slug", tagHandler.GetBySlug)
			public.GET("/nav-types", navTypeHandler.GetAll)
		}

		admin := v1.Group("/admin")
		admin.Use(middleware.JWTAuth())
		{
			admin.GET("/nav", navHandler.GetAll)
			admin.POST("/nav", navHandler.Create)
			admin.PUT("/nav/:id", navHandler.Update)
			admin.DELETE("/nav/:id", navHandler.Delete)
			admin.PUT("/nav/reorder", navHandler.Reorder)

			admin.GET("/footer", footerHandler.Get)
			admin.PUT("/footer", footerHandler.Update)
			admin.GET("/footer/columns", footerHandler.GetColumns)
			admin.POST("/footer/columns", footerHandler.CreateColumn)
			admin.PUT("/footer/columns/:id", footerHandler.UpdateColumn)
			admin.DELETE("/footer/columns/:id", footerHandler.DeleteColumn)

			admin.GET("/articles", articleHandler.GetAll)
			admin.GET("/articles/:id", articleHandler.GetByID)
			admin.POST("/articles", articleHandler.Create)
			admin.PUT("/articles/:id", articleHandler.Update)
			admin.DELETE("/articles/:id", articleHandler.Delete)
			admin.POST("/articles/:id/publish", articleHandler.Publish)
			admin.POST("/articles/:id/unpublish", articleHandler.Unpublish)

			admin.GET("/categories", categoryHandler.GetAll)
			admin.GET("/categories/:id", categoryHandler.GetByID)
			admin.POST("/categories", categoryHandler.Create)
			admin.PUT("/categories/:id", categoryHandler.Update)
			admin.DELETE("/categories/:id", categoryHandler.Delete)

			admin.GET("/tags", tagHandler.GetAll)
			admin.GET("/tags/:id", tagHandler.GetByID)
			admin.POST("/tags", tagHandler.Create)
			admin.PUT("/tags/:id", tagHandler.Update)
			admin.DELETE("/tags/:id", tagHandler.Delete)

			admin.GET("/nav-types", navTypeHandler.GetAll)
			admin.GET("/nav-types/:id", navTypeHandler.GetByID)
			admin.POST("/nav-types", navTypeHandler.Create)
			admin.PUT("/nav-types/:id", navTypeHandler.Update)
			admin.DELETE("/nav-types/:id", navTypeHandler.Delete)
			admin.POST("/nav-links", navTypeHandler.CreateLink)
			admin.PUT("/nav-links/:id", navTypeHandler.UpdateLink)
			admin.DELETE("/nav-links/:id", navTypeHandler.DeleteLink)

			admin.GET("/users", userHandler.GetAll)
			admin.GET("/users/:id", userHandler.GetByID)
			admin.POST("/users", userHandler.Create)
			admin.PUT("/users/:id", userHandler.Update)
			admin.DELETE("/users/:id", userHandler.Delete)

			admin.GET("/me", authHandler.GetCurrentUser)
		}

		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}

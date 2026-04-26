package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/your-org/ai-blog-platform/apps/api/internal/dto"
)

func RegisterHealthRoutes(router *gin.RouterGroup) {
	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, dto.HealthResponse{
			Status:  "ok",
			Service: "api",
			Version: "0.1.0",
		})
	})
}

package handler

import (
	"net/http"

	"blog-api/internal/seo"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SeoToolsHandler struct {
	seoService *seo.SeoService
}

func NewSeoToolsHandler(db *gorm.DB) *SeoToolsHandler {
	cfg := seo.SeoConfig{
		SiteUrl:          "http://localhost:3000",
		SiteName:         "AI Blog Platform",
		SiteDescription: "一个支持 SEO、GEO、内容管理和数据分析的现代博客系统",
		DefaultChangefreq: "weekly",
		DefaultPriority: 0.7,
	}
	return &SeoToolsHandler{
		seoService: seo.NewSeoService(db, cfg),
	}
}

func (h *SeoToolsHandler) GetSitemap(c *gin.Context) {
	sitemap, err := h.seoService.GenerateSitemap()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "Failed to generate sitemap",
		})
		return
	}

	c.Header("Content-Type", "application/xml")
	c.Header("Cache-Control", "public, max-age=3600")
	c.String(http.StatusOK, sitemap)
}

func (h *SeoToolsHandler) GetRobotsTxt(c *gin.Context) {
	robots := h.seoService.GenerateRobotsTxt()

	c.Header("Content-Type", "text/plain")
	c.Header("Cache-Control", "public, max-age=86400")
	c.String(http.StatusOK, robots)
}

func (h *SeoToolsHandler) GetRSS(c *gin.Context) {
	rss, err := h.seoService.GenerateRSS()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "Failed to generate RSS",
		})
		return
	}

	c.Header("Content-Type", "application/rss+xml")
	c.Header("Cache-Control", "public, max-age=1800")
	c.String(http.StatusOK, rss)
}
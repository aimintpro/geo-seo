package handler

import (
	"net/http"
	"strconv"

	"blog-api/internal/dto"
	"blog-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type AnalyticsHandler struct {
	repo *repository.AnalyticsRepository
}

func NewAnalyticsHandler(repo *repository.AnalyticsRepository) *AnalyticsHandler {
	return &AnalyticsHandler{repo: repo}
}

func (h *AnalyticsHandler) RecordPageView(c *gin.Context) {
	var req dto.RecordPageViewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	ip := c.ClientIP()
	ua := c.Request.UserAgent()
	referrer := req.Referrer
	if referrer == "" {
		referrer = c.GetHeader("Referer")
	}

	if err := h.repo.RecordPageView(req.ArticleID, req.UserID, ip, ua, referrer); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to record page view",
		})
		return
	}

	if err := h.repo.IncrementArticleViews(req.ArticleID); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to update article views",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Page view recorded",
	})
}

func (h *AnalyticsHandler) RecordSearch(c *gin.Context) {
	var req dto.RecordSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	var userID uint
	if uid, exists := c.Get("userID"); exists {
		userID = uid.(uint)
	}

	if err := h.repo.RecordSearch(userID, req.Keyword, req.Results); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to record search",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Search recorded",
	})
}

func (h *AnalyticsHandler) GetSiteStats(c *gin.Context) {
	stats, err := h.repo.GetSiteStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to get site stats",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    stats,
	})
}

func (h *AnalyticsHandler) GetTopArticles(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit > 50 {
		limit = 50
	}

	articles, err := h.repo.GetTopArticles(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to get top articles",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    articles,
	})
}

func (h *AnalyticsHandler) GetTopSearches(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit > 50 {
		limit = 50
	}

	searches, err := h.repo.GetTopSearches(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to get top searches",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    searches,
	})
}

func (h *AnalyticsHandler) GetDailyStats(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	if days > 90 {
		days = 90
	}

	stats, err := h.repo.GetDailyStats(days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to get daily stats",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    stats,
	})
}

func (h *AnalyticsHandler) GetSourceStats(c *gin.Context) {
	stats, err := h.repo.GetSourceStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to get source stats",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    stats,
	})
}

func (h *AnalyticsHandler) GetAnalyticsSummary(c *gin.Context) {
	stats, err := h.repo.GetSiteStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to get site stats",
		})
		return
	}

	topArticles, _ := h.repo.GetTopArticles(10)
	topSearches, _ := h.repo.GetTopSearches(10)
	dailyStats, _ := h.repo.GetDailyStats(7)
	sourceStats, _ := h.repo.GetSourceStats()

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.AnalyticsSummaryDTO{
			SiteStats:   stats,
			TopArticles: topArticles,
			TopSearches: topSearches,
			DailyStats:  dailyStats,
			SourceStats: sourceStats,
		},
	})
}
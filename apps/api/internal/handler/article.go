package handler

import (
	"net/http"
	"strconv"
	"time"

	"blog-api/internal/dto"
	"blog-api/internal/model"
	"blog-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	repo *repository.ArticleRepository
}

func NewArticleHandler(repo *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{repo: repo}
}

func (h *ArticleHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status := c.Query("status")
	categoryID, _ := strconv.ParseUint(c.Query("category_id"), 10, 64)
	search := c.Query("search")

	filters := map[string]interface{}{}
	if status != "" {
		filters["status"] = status
	}
	if categoryID != 0 {
		filters["category_id"] = uint(categoryID)
	}
	if search != "" {
		filters["search"] = search
	}

	articles, total, err := h.repo.FindAll(page, pageSize, filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to fetch articles",
		})
		return
	}

	items := make([]dto.ArticleDTO, len(articles))
	for i, a := range articles {
		items[i] = h.repo.ToDTO(&a)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.PageResponse{
			Items:      items,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

func (h *ArticleHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid article ID",
		})
		return
	}

	article, err := h.repo.FindByID(uint(id))
	if err != nil || article == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "Article not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    h.repo.ToDTO(article),
	})
}

func (h *ArticleHandler) Create(c *gin.Context) {
	var req dto.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	if req.Status == "" {
		req.Status = "draft"
	}

	article := &model.Article{
		Title:          req.Title,
		Slug:           req.Slug,
		Excerpt:        req.Excerpt,
		Content:        req.Content,
		CoverImage:     req.CoverImage,
		Status:         req.Status,
		SeoTitle:       req.SeoTitle,
		SeoDescription: req.SeoDescription,
		AiSummary:      req.AiSummary,
		CategoryID:     req.CategoryID,
	}

	if req.Status == "published" {
		now := time.Now()
		article.PublishedAt = &now
	}

	if err := h.repo.Create(article); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to create article: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.Response{
		Code:    201,
		Message: "Article created successfully",
		Data:    h.repo.ToDTO(article),
	})
}

func (h *ArticleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid article ID",
		})
		return
	}

	var req dto.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Slug != "" {
		updates["slug"] = req.Slug
	}
	if req.Excerpt != "" {
		updates["excerpt"] = req.Excerpt
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.SeoTitle != "" {
		updates["seo_title"] = req.SeoTitle
	}
	if req.SeoDescription != "" {
		updates["seo_description"] = req.SeoDescription
	}
	if req.AiSummary != "" {
		updates["ai_summary"] = req.AiSummary
	}
	if req.CategoryID != 0 {
		updates["category_id"] = req.CategoryID
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "No fields to update",
		})
		return
	}

	err = h.repo.Update(uint(id), updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to update article",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Article updated successfully",
	})
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid article ID",
		})
		return
	}

	err = h.repo.Delete(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to delete article",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Article deleted successfully",
	})
}
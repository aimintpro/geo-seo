package handler

import (
	"api/internal/dto"
	"api/internal/model"
	"api/internal/repository"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type ArticleHandler struct {
	repo *repository.ArticleRepository
}

func NewArticleHandler(repo *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{repo: repo}
}

func (h *ArticleHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status := c.Query("status")
	categoryID, _ := strconv.ParseUint(c.Query("category_id"), 10, 32)
	tagID, _ := strconv.ParseUint(c.Query("tag_id"), 10, 32)
	keyword := c.Query("keyword")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	filter := repository.ArticleFilter{
		Status:     status,
		Page:       page,
		PageSize:   pageSize,
		Keyword:    keyword,
	}

	if categoryID > 0 {
		filter.CategoryID = uint(categoryID)
	}
	if tagID > 0 {
		filter.TagID = uint(tagID)
	}

	articles, total, err := h.repo.FindAll(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to get articles"))
		return
	}

	var articleListDTOs []dto.ArticleListDTO
	for _, article := range articles {
		dto := dto.ArticleListDTO{
			ID:          article.ID,
			Title:       article.Title,
			Slug:        article.Slug,
			Excerpt:     article.Excerpt,
			CoverImage:  article.CoverImage,
			Status:      article.Status,
			ViewCount:   article.ViewCount,
			PublishedAt: article.PublishedAt,
			CreatedAt:   article.CreatedAt,
		}
		if article.Category != nil {
			dto.Category = &dto.CategoryDTO{
				ID:   article.Category.ID,
				Name: article.Category.Name,
				Slug: article.Category.Slug,
			}
		}
		for _, tag := range article.Tags {
			dto.Tags = append(dto.Tags, dto.TagDTO{
				ID:   tag.ID,
				Name: tag.Name,
				Slug: tag.Slug,
			})
		}
		articleListDTOs = append(articleListDTOs, dto)
	}

	c.JSON(http.StatusOK, dto.Paginated(articleListDTOs, page, pageSize, total))
}

func (h *ArticleHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	article, err := h.repo.FindBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "article not found"))
		return
	}

	h.repo.IncrementViewCount(article.ID)

	articleDTO := convertArticleToDTO(article)
	c.JSON(http.StatusOK, dto.Success(articleDTO))
}

func (h *ArticleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	article, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "article not found"))
		return
	}

	articleDTO := convertArticleToDTO(article)
	c.JSON(http.StatusOK, dto.Success(articleDTO))
}

func (h *ArticleHandler) Create(c *gin.Context) {
	var req dto.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	if req.Slug == "" {
		req.Slug = generateSlug(req.Title)
	}

	keyTakeawaysJSON, _ := json.Marshal(req.KeyTakeaways)
	faqItemsJSON, _ := json.Marshal(req.FaqItems)

	article := &model.Article{
		Title:          req.Title,
		Slug:           req.Slug,
		Content:        req.Content,
		Excerpt:        req.Excerpt,
		CoverImage:     req.CoverImage,
		Status:         req.Status,
		CategoryID:     req.CategoryID,
		SeoTitle:       req.SeoTitle,
		SeoDescription: req.SeoDescription,
		AiSummary:      req.AiSummary,
		KeyTakeaways:   model.StringArray(req.KeyTakeaways),
		FaqItems:       model.FAQArray(req.FaqItems),
	}

	if article.Status == "" {
		article.Status = "draft"
	}

	if err := h.repo.Create(article); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to create article"))
		return
	}

	articleDTO := convertArticleToDTO(article)
	c.JSON(http.StatusCreated, dto.Created(articleDTO))
}

func (h *ArticleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	article, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "article not found"))
		return
	}

	var req dto.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	if req.Title != "" {
		article.Title = req.Title
	}
	if req.Slug != "" {
		article.Slug = req.Slug
	}
	if req.Content != "" {
		article.Content = req.Content
	}
	if req.Excerpt != "" {
		article.Excerpt = req.Excerpt
	}
	if req.CoverImage != "" {
		article.CoverImage = req.CoverImage
	}
	if req.Status != "" {
		article.Status = req.Status
	}
	if req.CategoryID > 0 {
		article.CategoryID = req.CategoryID
	}
	if req.SeoTitle != "" {
		article.SeoTitle = req.SeoTitle
	}
	if req.SeoDescription != "" {
		article.SeoDescription = req.SeoDescription
	}
	if req.AiSummary != "" {
		article.AiSummary = req.AiSummary
	}
	if req.KeyTakeaways != nil {
		article.KeyTakeaways = model.StringArray(req.KeyTakeaways)
	}
	if req.FaqItems != nil {
		article.FaqItems = model.FAQArray(req.FaqItems)
	}

	if err := h.repo.Update(uint(id), article); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update article"))
		return
	}

	articleDTO := convertArticleToDTO(article)
	c.JSON(http.StatusOK, dto.Success(articleDTO))
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to delete article"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("deleted", nil))
}

func (h *ArticleHandler) Publish(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.Publish(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to publish article"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("published", nil))
}

func (h *ArticleHandler) Unpublish(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.Unpublish(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to unpublish article"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("unpublished", nil))
}

func convertArticleToDTO(article *model.Article) dto.ArticleDTO {
	articleDTO := dto.ArticleDTO{
		ID:              article.ID,
		Title:          article.Title,
		Slug:           article.Slug,
		Content:        article.Content,
		Excerpt:        article.Excerpt,
		CoverImage:     article.CoverImage,
		Status:         article.Status,
		CategoryID:     article.CategoryID,
		ViewCount:      article.ViewCount,
		PublishedAt:    article.PublishedAt,
		CreatedAt:      article.CreatedAt,
		UpdatedAt:      article.UpdatedAt,
		SeoTitle:       article.SeoTitle,
		SeoDescription: article.SeoDescription,
		AiSummary:      article.AiSummary,
		KeyTakeaways:   article.KeyTakeaways,
		EntityKeywords: article.EntityKeywords,
		FaqItems:       article.FaqItems,
	}

	if article.Category != nil {
		articleDTO.Category = &dto.CategoryDTO{
			ID:          article.Category.ID,
			Name:        article.Category.Name,
			Slug:        article.Category.Slug,
			Description: article.Category.Description,
			Icon:        article.Category.Icon,
			Order:       article.Category.Order,
		}
	}

	for _, tag := range article.Tags {
		articleDTO.Tags = append(articleDTO.Tags, dto.TagDTO{
			ID:   tag.ID,
			Name: tag.Name,
			Slug: tag.Slug,
		})
	}

	return articleDTO
}

func generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "'", "")
	slug = strings.ReplaceAll(slug, "\"", "")
	return slug + "-" + strconv.FormatInt(time.Now().Unix(), 10)
}

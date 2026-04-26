package handler

import (
	"api/internal/dto"
	"api/internal/model"
	"api/internal/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	repo *repository.CategoryRepository
}

func NewCategoryHandler(repo *repository.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{repo: repo}
}

func (h *CategoryHandler) GetAll(c *gin.Context) {
	categories, err := h.repo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to get categories"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(categories))
}

func (h *CategoryHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	category, err := h.repo.FindBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "category not found"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(category))
}

func (h *CategoryHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	category, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "category not found"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(category))
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	category := &model.Category{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Icon:        req.Icon,
		Order:       req.Order,
	}

	if err := h.repo.Create(category); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to create category"))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(category))
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Slug != "" {
		updates["slug"] = req.Slug
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}
	updates["order"] = req.Order

	if err := h.repo.Update(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update category"))
		return
	}

	category, _ := h.repo.FindByID(uint(id))
	c.JSON(http.StatusOK, dto.Success(category))
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to delete category"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("deleted", nil))
}

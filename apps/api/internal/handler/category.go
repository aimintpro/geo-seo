package handler

import (
	"net/http"
	"strconv"

	"blog-api/internal/dto"
	"blog-api/internal/model"
	"blog-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	repo *repository.CategoryRepository
}

func NewCategoryHandler(repo *repository.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{repo: repo}
}

func (h *CategoryHandler) List(c *gin.Context) {
	categories, err := h.repo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to fetch categories",
		})
		return
	}

	items := make([]dto.CategoryDTO, len(categories))
	for i, cat := range categories {
		count, _ := h.repo.CountArticles(cat.ID)
		items[i] = h.repo.ToDTO(&cat, count)
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    items,
	})
}

func (h *CategoryHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid category ID",
		})
		return
	}

	category, err := h.repo.FindByID(uint(id))
	if err != nil || category == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "Category not found",
		})
		return
	}

	count, _ := h.repo.CountArticles(category.ID)
	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    h.repo.ToDTO(category, count),
	})
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	existing, _ := h.repo.FindBySlug(req.Slug)
	if existing != nil {
		c.JSON(http.StatusConflict, dto.Response{
			Code:    409,
			Message: "Slug already exists",
		})
		return
	}

	category := &model.Category{
		Name:     req.Name,
		Slug:     req.Slug,
		Sort:     req.Sort,
		ParentID: req.ParentID,
	}

	err := h.repo.Create(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to create category",
		})
		return
	}

	c.JSON(http.StatusCreated, dto.Response{
		Code:    201,
		Message: "Category created successfully",
		Data:    h.repo.ToDTO(category, 0),
	})
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid category ID",
		})
		return
	}

	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Slug != "" {
		updates["slug"] = req.Slug
	}
	updates["sort"] = req.Sort
	if req.ParentID != nil {
		updates["parent_id"] = req.ParentID
	}

	err = h.repo.Update(uint(id), updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to update category",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Category updated successfully",
	})
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid category ID",
		})
		return
	}

	count, _ := h.repo.CountArticles(uint(id))
	if count > 0 {
		c.JSON(http.StatusConflict, dto.Response{
			Code:    409,
			Message: "Cannot delete category with articles",
		})
		return
	}

	err = h.repo.Delete(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to delete category",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Category deleted successfully",
	})
}
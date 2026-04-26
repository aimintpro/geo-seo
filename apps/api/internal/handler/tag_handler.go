package handler

import (
	"api/internal/dto"
	"api/internal/model"
	"api/internal/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TagHandler struct {
	repo *repository.TagRepository
}

func NewTagHandler(repo *repository.TagRepository) *TagHandler {
	return &TagHandler{repo: repo}
}

func (h *TagHandler) GetAll(c *gin.Context) {
	tags, err := h.repo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to get tags"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(tags))
}

func (h *TagHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	tag, err := h.repo.FindBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "tag not found"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(tag))
}

func (h *TagHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	tag, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "tag not found"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(tag))
}

func (h *TagHandler) Create(c *gin.Context) {
	var req dto.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	tag := &model.Tag{
		Name: req.Name,
		Slug: req.Slug,
	}

	if err := h.repo.Create(tag); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to create tag"))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(tag))
}

func (h *TagHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	var req dto.UpdateTagRequest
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

	if err := h.repo.Update(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update tag"))
		return
	}

	tag, _ := h.repo.FindByID(uint(id))
	c.JSON(http.StatusOK, dto.Success(tag))
}

func (h *TagHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to delete tag"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("deleted", nil))
}

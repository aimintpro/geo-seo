package handler

import (
	"net/http"
	"strconv"

	"blog-api/internal/dto"
	"blog-api/internal/model"
	"blog-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type TagHandler struct {
	repo *repository.TagRepository
}

func NewTagHandler(repo *repository.TagRepository) *TagHandler {
	return &TagHandler{repo: repo}
}

func (h *TagHandler) List(c *gin.Context) {
	tags, err := h.repo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to fetch tags",
		})
		return
	}

	items := make([]dto.TagDTO, len(tags))
	for i, tag := range tags {
		count, _ := h.repo.CountArticles(tag.ID)
		items[i] = h.repo.ToDTO(&tag, count)
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    items,
	})
}

func (h *TagHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid tag ID",
		})
		return
	}

	tag, err := h.repo.FindByID(uint(id))
	if err != nil || tag == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "Tag not found",
		})
		return
	}

	count, _ := h.repo.CountArticles(tag.ID)
	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    h.repo.ToDTO(tag, count),
	})
}

func (h *TagHandler) Create(c *gin.Context) {
	var req dto.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	tag := &model.Tag{
		Name: req.Name,
		Slug: req.Slug,
	}

	err := h.repo.Create(tag)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to create tag",
		})
		return
	}

	c.JSON(http.StatusCreated, dto.Response{
		Code:    201,
		Message: "Tag created successfully",
		Data:    h.repo.ToDTO(tag, 0),
	})
}

func (h *TagHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid tag ID",
		})
		return
	}

	var req dto.UpdateTagRequest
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
			Message: "Failed to update tag",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Tag updated successfully",
	})
}

func (h *TagHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid tag ID",
		})
		return
	}

	err = h.repo.Delete(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to delete tag",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Tag deleted successfully",
	})
}
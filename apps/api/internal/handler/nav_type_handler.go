package handler

import (
	"api/internal/dto"
	"api/internal/model"
	"api/internal/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NavTypeHandler struct {
	repo *repository.NavTypeRepository
}

func NewNavTypeHandler(repo *repository.NavTypeRepository) *NavTypeHandler {
	return &NavTypeHandler{repo: repo}
}

func (h *NavTypeHandler) GetAll(c *gin.Context) {
	navTypes, err := h.repo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to get nav types"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(navTypes))
}

func (h *NavTypeHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	navType, err := h.repo.FindBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "nav type not found"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(navType))
}

func (h *NavTypeHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	navType, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "nav type not found"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(navType))
}

func (h *NavTypeHandler) Create(c *gin.Context) {
	var req dto.CreateNavTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	navType := &model.NavType{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Icon:        req.Icon,
		Color:       req.Color,
		Order:       req.Order,
	}

	if err := h.repo.Create(navType); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to create nav type"))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(navType))
}

func (h *NavTypeHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	var req dto.UpdateNavTypeRequest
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
	if req.Color != "" {
		updates["color"] = req.Color
	}
	updates["order"] = req.Order

	if err := h.repo.Update(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update nav type"))
		return
	}

	navType, _ := h.repo.FindByID(uint(id))
	c.JSON(http.StatusOK, dto.Success(navType))
}

func (h *NavTypeHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to delete nav type"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("deleted", nil))
}

func (h *NavTypeHandler) CreateLink(c *gin.Context) {
	var req dto.CreateNavLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	link := &model.NavLink{
		Title:       req.Title,
		Description: req.Description,
		URL:         req.URL,
		Logo:        req.Logo,
		NavTypeID:   req.NavTypeID,
		Status:      req.Status,
		Order:       req.Order,
	}

	if link.Status == "" {
		link.Status = "active"
	}

	if err := h.repo.CreateLink(link); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to create nav link"))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(link))
}

func (h *NavTypeHandler) UpdateLink(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	var req dto.UpdateNavLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.URL != "" {
		updates["url"] = req.URL
	}
	if req.Logo != "" {
		updates["logo"] = req.Logo
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	updates["order"] = req.Order

	if err := h.repo.UpdateLink(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update nav link"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("updated", nil))
}

func (h *NavTypeHandler) DeleteLink(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.DeleteLink(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to delete nav link"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("deleted", nil))
}

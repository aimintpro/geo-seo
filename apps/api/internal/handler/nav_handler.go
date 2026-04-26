package handler

import (
	"api/internal/dto"
	"api/internal/model"
	"api/internal/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NavHandler struct {
	repo *repository.NavRepository
}

func NewNavHandler(repo *repository.NavRepository) *NavHandler {
	return &NavHandler{repo: repo}
}

func (h *NavHandler) GetAll(c *gin.Context) {
	navs, err := h.repo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to get nav items"))
		return
	}

	tree := buildNavTree(navs)
	c.JSON(http.StatusOK, dto.Success(tree))
}

func (h *NavHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	nav, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "nav item not found"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(nav))
}

func (h *NavHandler) Create(c *gin.Context) {
	var req dto.CreateNavRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	nav := &model.NavItem{
		Label:    req.Label,
		Path:     req.Path,
		Icon:     req.Icon,
		Order:    req.Order,
		Status:   req.Status,
		ParentID: req.ParentID,
		Type:     req.Type,
	}

	if nav.Status == "" {
		nav.Status = "active"
	}
	if nav.Type == "" {
		nav.Type = "link"
	}

	if err := h.repo.Create(nav); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to create nav item"))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(nav))
}

func (h *NavHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	var req dto.UpdateNavRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	updates := map[string]interface{}{}
	if req.Label != "" {
		updates["label"] = req.Label
	}
	if req.Path != "" {
		updates["path"] = req.Path
	}
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	updates["order"] = req.Order
	if req.ParentID != nil {
		updates["parent_id"] = req.ParentID
	}

	if err := h.repo.Update(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update nav item"))
		return
	}

	nav, _ := h.repo.FindByID(uint(id))
	c.JSON(http.StatusOK, dto.Success(nav))
}

func (h *NavHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to delete nav item"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("deleted", nil))
}

func (h *NavHandler) Reorder(c *gin.Context) {
	var req dto.ReorderNavRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	var navs []model.NavItem
	for _, item := range req.Items {
		nav, err := h.repo.FindByID(item.ID)
		if err != nil {
			continue
		}
		nav.Order = item.Order
		if item.ParentID != nil {
			nav.ParentID = item.ParentID
		}
		navs = append(navs, *nav)
	}

	if err := h.repo.BulkUpdate(navs); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to reorder nav items"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("reordered", nil))
}

func buildNavTree(navs []model.NavItem) []dto.NavItemDTO {
	var rootNavs []dto.NavItemDTO
	navMap := make(map[uint]*dto.NavItemDTO)

	for _, nav := range navs {
		navMap[nav.ID] = &dto.NavItemDTO{
			ID:       nav.ID,
			Label:    nav.Label,
			Path:     nav.Path,
			Icon:     nav.Icon,
			Order:    nav.Order,
			Status:   nav.Status,
			ParentID: nav.ParentID,
			Type:     nav.Type,
			Children: []dto.NavItemDTO{},
		}
	}

	for _, nav := range navs {
		if nav.ParentID != nil {
			if parent, ok := navMap[*nav.ParentID]; ok {
				parent.Children = append(parent.Children, *navMap[nav.ID])
			}
		} else {
			rootNavs = append(rootNavs, *navMap[nav.ID])
		}
	}

	return rootNavs
}

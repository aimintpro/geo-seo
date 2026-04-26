package handler

import (
	"api/internal/dto"
	"api/internal/model"
	"api/internal/repository"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FooterHandler struct {
	repo *repository.FooterRepository
}

func NewFooterHandler(repo *repository.FooterRepository) *FooterHandler {
	return &FooterHandler{repo: repo}
}

func (h *FooterHandler) Get(c *gin.Context) {
	footer, err := h.repo.Get()
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "footer config not found"))
		return
	}

	footerDTO := dto.FooterConfigDTO{
		ID:           footer.ID,
		BrandName:    footer.BrandName,
		BrandLogo:    footer.BrandLogo,
		BrandDesc:    footer.BrandDesc,
		Copyright:    footer.Copyright,
		IcpNumber:    footer.IcpNumber,
		PoliceNumber: footer.PoliceNumber,
		SocialLinks:  dto.ParseSocialLinks(footer.SocialLinks),
	}

	for _, col := range footer.Columns {
		footerDTO.Columns = append(footerDTO.Columns, dto.FooterColumnDTO{
			ID:       col.ID,
			Title:    col.Title,
			Order:    col.Order,
			FooterID: col.FooterID,
			Links:    dto.ParseFooterLinks(col.Links),
		})
	}

	c.JSON(http.StatusOK, dto.Success(footerDTO))
}

func (h *FooterHandler) Update(c *gin.Context) {
	var req dto.UpdateFooterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	footer, err := h.repo.Get()
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(404, "footer config not found"))
		return
	}

	if req.BrandName != "" {
		footer.BrandName = req.BrandName
	}
	if req.BrandLogo != "" {
		footer.BrandLogo = req.BrandLogo
	}
	if req.BrandDesc != "" {
		footer.BrandDesc = req.BrandDesc
	}
	if req.Copyright != "" {
		footer.Copyright = req.Copyright
	}
	if req.IcpNumber != "" {
		footer.IcpNumber = req.IcpNumber
	}
	if req.PoliceNumber != "" {
		footer.PoliceNumber = req.PoliceNumber
	}
	if req.SocialLinks != "" {
		footer.SocialLinks = req.SocialLinks
	}

	if err := h.repo.Update(footer); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update footer"))
		return
	}

	c.JSON(http.StatusOK, dto.Success(footer))
}

func (h *FooterHandler) GetColumns(c *gin.Context) {
	columns, err := h.repo.GetColumns()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to get columns"))
		return
	}

	var columnDTOs []dto.FooterColumnDTO
	for _, col := range columns {
		columnDTOs = append(columnDTOs, dto.FooterColumnDTO{
			ID:       col.ID,
			Title:    col.Title,
			Order:    col.Order,
			FooterID: col.FooterID,
			Links:    dto.ParseFooterLinks(col.Links),
		})
	}

	c.JSON(http.StatusOK, dto.Success(columnDTOs))
}

func (h *FooterHandler) CreateColumn(c *gin.Context) {
	var req dto.CreateFooterColumnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	linksJSON, _ := json.Marshal(req.Links)

	column := &model.FooterColumn{
		Title:   req.Title,
		Order:   req.Order,
		FooterID: req.FooterID,
		Links:   string(linksJSON),
	}

	if err := h.repo.CreateColumn(column); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to create column"))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(column))
}

func (h *FooterHandler) UpdateColumn(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	var req dto.UpdateFooterColumnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, err.Error()))
		return
	}

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	updates["order"] = req.Order
	if req.Links != nil {
		linksJSON, _ := json.Marshal(req.Links)
		updates["links"] = string(linksJSON)
	}

	if err := h.repo.UpdateColumn(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to update column"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("updated", nil))
}

func (h *FooterHandler) DeleteColumn(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "invalid id"))
		return
	}

	if err := h.repo.DeleteColumn(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(500, "failed to delete column"))
		return
	}

	c.JSON(http.StatusOK, dto.SuccessWithMessage("deleted", nil))
}

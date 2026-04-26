package handler

import (
	"net/http"

	"blog-api/internal/dto"
	"blog-api/internal/repository"

	"github.com/gin-gonic/gin"
)

type SeoHandler struct {
	repo *repository.SeoRepository
}

func NewSeoHandler(repo *repository.SeoRepository) *SeoHandler {
	return &SeoHandler{repo: repo}
}

func (h *SeoHandler) Get(c *gin.Context) {
	key := c.Param("key")

	setting, err := h.repo.FindByKey(key)
	if err != nil || setting == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "Setting not found",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.SeoSettingsDTO{
			Key:   setting.Key,
			Value: setting.Value,
		},
	})
}

func (h *SeoHandler) List(c *gin.Context) {
	settings, err := h.repo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to fetch settings",
		})
		return
	}

	items := make([]dto.SeoSettingsDTO, len(settings))
	for i, s := range settings {
		items[i] = dto.SeoSettingsDTO{
			Key:   s.Key,
			Value: s.Value,
		}
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data:    items,
	})
}

func (h *SeoHandler) Update(c *gin.Context) {
	key := c.Param("key")

	var req dto.CreateSeoSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	err := h.repo.Update(req.Key, req.Value)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to update setting",
		})
		return
	}

	_ = key
	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Setting updated successfully",
	})
}
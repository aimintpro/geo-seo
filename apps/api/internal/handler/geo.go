package handler

import (
	"net/http"

	"blog-api/internal/dto"
	"blog-api/internal/geo"

	"github.com/gin-gonic/gin"
)

type GeoHandler struct {
	geoService *geo.GeoService
}

func NewGeoHandler() *GeoHandler {
	return &GeoHandler{
		geoService: geo.NewGeoService(),
	}
}

func (h *GeoHandler) GenerateSummary(c *gin.Context) {
	var req dto.GenerateSummaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	content := geo.ArticleContent{
		Title:   req.Title,
		Content: req.Content,
		Excerpt: req.Excerpt,
		Author:  req.Author,
	}

	summary, err := h.geoService.GenerateAiSummary(content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to generate summary",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.AiSummaryDTO{
			Summary:        summary.Summary,
			KeyPoints:      summary.KeyPoints,
			TargetAudience: summary.TargetAudience,
			ReadTime:       summary.ReadTime,
		},
	})
}

func (h *GeoHandler) GenerateFAQ(c *gin.Context) {
	var req dto.GenerateFAQRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	count := req.Count
	if count <= 0 {
		count = 5
	}

	faqs, err := h.geoService.GenerateFAQ(req.Content, count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to generate FAQ",
		})
		return
	}

	items := make([]dto.FAQItemDTO, len(faqs.Items))
	for i, faq := range faqs.Items {
		items[i] = dto.FAQItemDTO{
			Question: faq.Question,
			Answer:   faq.Answer,
		}
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.FAQCollectionDTO{
			Items: items,
		},
	})
}

func (h *GeoHandler) ExtractEntities(c *gin.Context) {
	var req dto.ExtractEntitiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	entities, err := h.geoService.ExtractEntities(req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to extract entities",
		})
		return
	}

	items := make([]dto.EntityDTO, len(entities.Entities))
	for i, e := range entities.Entities {
		items[i] = dto.EntityDTO{
			Name: e.Name,
			Type: e.Type,
		}
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.EntityCollectionDTO{
			Entities: items,
		},
	})
}

func (h *GeoHandler) GenerateOutline(c *gin.Context) {
	var req dto.GenerateOutlineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	outline, err := h.geoService.GenerateOutline(req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to generate outline",
		})
		return
	}

	sections := make([]dto.SectionDTO, len(outline.Sections))
	for i, s := range outline.Sections {
		sections[i] = dto.SectionDTO{
			Heading: s.Heading,
			Level:   s.Level,
		}
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.ContentOutlineDTO{
			Title:    outline.Title,
			Sections: sections,
		},
	})
}

func (h *GeoHandler) AnalyzeContent(c *gin.Context) {
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content" binding:"required"`
		Excerpt string `json:"excerpt"`
		Author  string `json:"author"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	content := geo.ArticleContent{
		Title:   req.Title,
		Content: req.Content,
		Excerpt: req.Excerpt,
		Author:  req.Author,
	}

	summary, _ := h.geoService.GenerateAiSummary(content)
	faqs, _ := h.geoService.GenerateFAQ(req.Content, 5)
	entities, _ := h.geoService.ExtractEntities(req.Content)
	outline, _ := h.geoService.GenerateOutline(req.Content)

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.GeoAnalysisDTO{
			AiSummary: &dto.AiSummaryDTO{
				Summary:        summary.Summary,
				KeyPoints:      summary.KeyPoints,
				TargetAudience: summary.TargetAudience,
				ReadTime:       summary.ReadTime,
			},
			FAQ: &dto.FAQCollectionDTO{
				Items: func() []dto.FAQItemDTO {
					items := make([]dto.FAQItemDTO, len(faqs.Items))
					for i, f := range faqs.Items {
						items[i] = dto.FAQItemDTO{Question: f.Question, Answer: f.Answer}
					}
					return items
				}(),
			},
			Entities: &dto.EntityCollectionDTO{
				Entities: func() []dto.EntityDTO {
					items := make([]dto.EntityDTO, len(entities.Entities))
					for i, e := range entities.Entities {
						items[i] = dto.EntityDTO{Name: e.Name, Type: e.Type}
					}
					return items
				}(),
			},
			Outline: &dto.ContentOutlineDTO{
				Title: outline.Title,
				Sections: func() []dto.SectionDTO {
					items := make([]dto.SectionDTO, len(outline.Sections))
					for i, s := range outline.Sections {
						items[i] = dto.SectionDTO{Heading: s.Heading, Level: s.Level}
					}
					return items
				}(),
			},
		},
	})
}
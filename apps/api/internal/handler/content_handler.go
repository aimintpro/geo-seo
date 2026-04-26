package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"blog-api/internal/dto"
	"blog-api/internal/model"
	"blog-api/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MediaHandler struct {
	mediaRepo *repository.MediaRepository
	uploadDir string
	baseURL   string
}

func NewMediaHandler(mediaRepo *repository.MediaRepository) *MediaHandler {
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	os.MkdirAll(uploadDir, 0755)

	baseURL := os.Getenv("MEDIA_BASE_URL")
	if baseURL == "" {
		baseURL = "/uploads"
	}

	return &MediaHandler{
		mediaRepo: mediaRepo,
		uploadDir: uploadDir,
		baseURL:   baseURL,
	}
}

func (h *MediaHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	category := c.Query("category")

	files, total, err := h.mediaRepo.FindAll(page, pageSize, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to fetch media files",
		})
		return
	}

	items := make([]dto.MediaDTO, len(files))
	for i, f := range files {
		items[i] = h.mediaRepo.ToDTO(&f)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.PageResponse{
			Items:      items,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

func (h *MediaHandler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "No file uploaded",
		})
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filePath := filepath.Join(h.uploadDir, filename)

	out, err := os.Create(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to save file",
		})
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to save file",
		})
		return
	}

	userID, _ := c.Get("userID")
	uploaderID := uint(0)
	if uid, ok := userID.(uint); ok {
		uploaderID = uid
	}

	mediaFile := &model.MediaFile{
		Filename:     filename,
		OriginalName: header.Filename,
		URL:          h.baseURL + "/" + filename,
		MimeType:     header.Header.Get("Content-Type"),
		Size:         header.Size,
		UploaderID:   uploaderID,
	}

	if err := h.mediaRepo.Create(mediaFile); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to save file record: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code: 200,
		Message: "File uploaded successfully",
		Data: gin.H{
			"id":         mediaFile.ID,
			"url":        mediaFile.URL,
			"filename":  filename,
			"size":       header.Size,
			"mime_type":  header.Header.Get("Content-Type"),
		},
	})
}

func (h *MediaHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid media ID",
		})
		return
	}

	mediaFile, err := h.mediaRepo.FindByID(uint(id))
	if err != nil || mediaFile == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "Media not found",
		})
		return
	}

	filePath := filepath.Join(h.uploadDir, mediaFile.Filename)
	if err := os.Remove(filePath); err != nil {
		// Log error but continue with DB deletion
	}

	if err := h.mediaRepo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to delete media record",
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Media deleted successfully",
	})
}

type CommentHandler struct {
	commentRepo *repository.CommentRepository
}

func NewCommentHandler(commentRepo *repository.CommentRepository) *CommentHandler {
	return &CommentHandler{commentRepo: commentRepo}
}

func (h *CommentHandler) ListByArticle(c *gin.Context) {
	articleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid article ID",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	comments, total, err := h.commentRepo.FindByArticleID(uint(articleID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to fetch comments",
		})
		return
	}

	items := make([]dto.CommentDTO, len(comments))
	for i, comment := range comments {
		replies, _ := h.commentRepo.FindReplies(comment.ID)
		items[i] = h.commentRepo.ToDTO(&comment, replies)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.PageResponse{
			Items:      items,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

func (h *CommentHandler) Create(c *gin.Context) {
	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	userIDVal, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Code:    401,
			Message: "Please login to comment",
		})
		return
	}

	userID := userIDVal.(uint)

	comment := &model.Comment{
		ArticleID: req.ArticleID,
		UserID:    userID,
		Content:   req.Content,
		ParentID:  req.ParentID,
		Status:    "pending",
	}

	if err := h.commentRepo.Create(comment); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to create comment: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.Response{
		Code:    201,
		Message: "Comment created successfully",
		Data:    h.commentRepo.ToDTO(comment, nil),
	})
}

func (h *CommentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid comment ID",
		})
		return
	}

	if err := h.commentRepo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to delete comment: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Comment deleted successfully",
	})
}

type TopicHandler struct {
	topicRepo *repository.TopicRepository
}

func NewTopicHandler(topicRepo *repository.TopicRepository) *TopicHandler {
	return &TopicHandler{topicRepo: topicRepo}
}

func (h *TopicHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	topics, total, err := h.topicRepo.FindAll(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to fetch topics",
		})
		return
	}

	items := make([]dto.TopicDTO, len(topics))
	for i, t := range topics {
		items[i] = dto.TopicDTO{
			ID:           t.ID,
			Name:         t.Name,
			Slug:         t.Slug,
			Description:  t.Description,
			CoverImage:    t.CoverImage,
			Featured:     t.Featured,
			ArticleCount: t.ArticleCount,
			CreatedAt:    t.CreatedAt.Format("2006-01-02"),
		}
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "success",
		Data: dto.PageResponse{
			Items:      items,
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

func (h *TopicHandler) Get(c *gin.Context) {
	slug := c.Param("slug")

	topic, err := h.topicRepo.FindBySlug(slug)
	if err != nil || topic == nil {
		c.JSON(http.StatusNotFound, dto.Response{
			Code:    404,
			Message: "Topic not found",
		})
		return
	}

	articleIDs, _ := h.topicRepo.GetArticleIDs(topic.ID)
	_ = articleIDs

	c.JSON(http.StatusOK, dto.Response{
		Code: 200,
		Message: "success",
		Data: dto.TopicDTO{
			ID:           topic.ID,
			Name:         topic.Name,
			Slug:         topic.Slug,
			Description:  topic.Description,
			CoverImage:   topic.CoverImage,
			Featured:     topic.Featured,
			ArticleCount: topic.ArticleCount,
			CreatedAt:    topic.CreatedAt.Format("2006-01-02"),
		},
	})
}

func (h *TopicHandler) Create(c *gin.Context) {
	var req dto.CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	topic := &model.Topic{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		CoverImage:  req.CoverImage,
		Featured:    req.Featured,
	}

	if err := h.topicRepo.Create(topic); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to create topic: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.Response{
		Code:    201,
		Message: "Topic created successfully",
		Data: dto.TopicDTO{
			ID:           topic.ID,
			Name:         topic.Name,
			Slug:         topic.Slug,
			Description:  topic.Description,
			CoverImage:   topic.CoverImage,
			Featured:     topic.Featured,
			ArticleCount: topic.ArticleCount,
			CreatedAt:    topic.CreatedAt.Format("2006-01-02"),
		},
	})
}

func (h *TopicHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid topic ID",
		})
		return
	}

	var req dto.UpdateTopicRequest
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
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.CoverImage != "" {
		updates["cover_image"] = req.CoverImage
	}
	if req.Featured != nil {
		updates["featured"] = *req.Featured
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "No fields to update",
		})
		return
	}

	if err := h.topicRepo.Update(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to update topic: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Topic updated successfully",
	})
}

func (h *TopicHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid topic ID",
		})
		return
	}

	if err := h.topicRepo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to delete topic: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Topic deleted successfully",
	})
}

func (h *TopicHandler) AddArticles(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid topic ID",
		})
		return
	}

	var req dto.AddArticleToTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	if len(req.ArticleIDs) == 0 {
		c.JSON(http.StatusBadRequest, dto.Response{
			Code:    400,
			Message: "No article IDs provided",
		})
		return
	}

	if err := h.topicRepo.AddArticles(uint(id), req.ArticleIDs); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Code:    500,
			Message: "Failed to add articles to topic: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code:    200,
		Message: "Articles added to topic successfully",
	})
}
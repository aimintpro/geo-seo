package repository

import (
	"blog-api/internal/dto"
	"blog-api/internal/model"
	"errors"

	"gorm.io/gorm"
)

type MediaRepository struct {
	*Repository
}

func NewMediaRepository(db *gorm.DB) *MediaRepository {
	return &MediaRepository{NewRepository(db)}
}

func (r *MediaRepository) FindAll(page, pageSize int, category string) ([]model.MediaFile, int64, error) {
	var files []model.MediaFile
	var total int64

	query := r.DB().Model(&model.MediaFile{})
	if category != "" {
		query = query.Where("category = ?", category)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&files).Error
	return files, total, err
}

func (r *MediaRepository) FindByID(id uint) (*model.MediaFile, error) {
	var file model.MediaFile
	err := r.DB().First(&file, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &file, nil
}

func (r *MediaRepository) Create(file *model.MediaFile) error {
	return r.DB().Create(file).Error
}

func (r *MediaRepository) Update(id uint, updates map[string]interface{}) error {
	return r.DB().Model(&model.MediaFile{}).Where("id = ?", id).Updates(updates).Error
}

func (r *MediaRepository) Delete(id uint) error {
	return r.DB().Delete(&model.MediaFile{}, id).Error
}

func (r *MediaRepository) ToDTO(file *model.MediaFile) dto.MediaDTO {
	return dto.MediaDTO{
		ID:           file.ID,
		Filename:     file.Filename,
		OriginalName: file.OriginalName,
		URL:         file.URL,
		MimeType:     file.MimeType,
		Size:         file.Size,
		Category:     file.Category,
		UploaderID:   file.UploaderID,
		CreatedAt:    file.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

type CommentRepository struct {
	*Repository
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{NewRepository(db)}
}

func (r *CommentRepository) FindByArticleID(articleID uint, page, pageSize int) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64

	query := r.DB().Model(&model.Comment{}).Where("article_id = ? AND parent_id IS NULL", articleID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("User").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&comments).Error
	return comments, total, err
}

func (r *CommentRepository) FindByID(id uint) (*model.Comment, error) {
	var comment model.Comment
	err := r.DB().Preload("User").First(&comment, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &comment, nil
}

func (r *CommentRepository) FindReplies(parentID uint) ([]model.Comment, error) {
	var replies []model.Comment
	err := r.DB().Where("parent_id = ?", parentID).Preload("User").Order("created_at ASC").Find(&replies).Error
	return replies, err
}

func (r *CommentRepository) Create(comment *model.Comment) error {
	return r.DB().Create(comment).Error
}

func (r *CommentRepository) UpdateStatus(id uint, status string) error {
	return r.DB().Model(&model.Comment{}).Where("id = ?", id).Update("status", status).Error
}

func (r *CommentRepository) Delete(id uint) error {
	return r.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("parent_id = ?", id).Delete(&model.Comment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Comment{}, id).Error
	})
}

func (r *CommentRepository) ToDTO(comment *model.Comment, replies []model.Comment) dto.CommentDTO {
	dto := dto.CommentDTO{
		ID:        comment.ID,
		ArticleID: comment.ArticleID,
		UserID:    comment.UserID,
		Content:   comment.Content,
		ParentID:  comment.ParentID,
		Status:    comment.Status,
		CreatedAt: comment.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	if comment.User != nil {
		dto.Username = comment.User.Username
		dto.Nickname = comment.User.Nickname
		dto.Avatar = comment.User.Avatar
	}

	for _, reply := range replies {
		dto.Replies = append(dto.Replies, dto.CommentDTO{
			ID:        reply.ID,
			ArticleID: reply.ArticleID,
			UserID:    reply.UserID,
			Username:  reply.User.Username,
			Nickname:  reply.User.Nickname,
			Avatar:    reply.User.Avatar,
			Content:   reply.Content,
			ParentID:  reply.ParentID,
			Status:    reply.Status,
			CreatedAt: reply.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return dto
}

type TopicRepository struct {
	*Repository
}

func NewTopicRepository(db *gorm.DB) *TopicRepository {
	return &TopicRepository{NewRepository(db)}
}

func (r *TopicRepository) FindAll(page, pageSize int) ([]model.Topic, int64, error) {
	var topics []model.Topic
	var total int64

	r.DB().Model(&model.Topic{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.DB().Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&topics).Error
	return topics, total, err
}

func (r *TopicRepository) FindByID(id uint) (*model.Topic, error) {
	var topic model.Topic
	err := r.DB().First(&topic, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &topic, nil
}

func (r *TopicRepository) FindBySlug(slug string) (*model.Topic, error) {
	var topic model.Topic
	err := r.DB().Where("slug = ?", slug).First(&topic).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &topic, nil
}

func (r *TopicRepository) Create(topic *model.Topic) error {
	return r.DB().Create(topic).Error
}

func (r *TopicRepository) Update(id uint, updates map[string]interface{}) error {
	return r.DB().Model(&model.Topic{}).Where("id = ?", id).Updates(updates).Error
}

func (r *TopicRepository) Delete(id uint) error {
	return r.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("topic_id = ?", id).Delete(&model.TopicArticle{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Topic{}, id).Error
	})
}

func (r *TopicRepository) AddArticles(topicID uint, articleIDs []uint) error {
	return r.DB().Transaction(func(tx *gorm.DB) error {
		for _, articleID := range articleIDs {
			if err := tx.Create(&model.TopicArticle{TopicID: topicID, ArticleID: articleID}).Error; err != nil {
				return err
			}
		}
		tx.Model(&model.Topic{}).Where("id = ?", topicID).UpdateColumn("article_count", len(articleIDs))
		return nil
	})
}

func (r *TopicRepository) GetArticleIDs(topicID uint) ([]uint, error) {
	var articles []model.TopicArticle
	err := r.DB().Where("topic_id = ?", topicID).Find(&articles).Error
	ids := make([]uint, len(articles))
	for i, a := range articles {
		ids[i] = a.ArticleID
	}
	return ids, err
}
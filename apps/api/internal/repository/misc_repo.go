package repository

import (
	"blog-api/internal/dto"
	"blog-api/internal/model"
	"errors"

	"gorm.io/gorm"
)

type CommentRepository struct {
	*Repository
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{NewRepository(db)}
}

func (r *CommentRepository) FindByArticleID(articleID uint, page, pageSize int) ([]model.PageView, int64, error) {
	var comments []model.PageView
	var total int64

	query := r.DB().Model(&model.PageView{}).Where("article_id = ?", articleID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&comments).Error
	return comments, total, err
}

func (r *CommentRepository) Create(comment *model.PageView) error {
	return r.DB().Create(comment).Error
}

func (r *CommentRepository) Delete(id uint) error {
	return r.DB().Delete(&model.PageView{}, id).Error
}

func (r *CommentRepository) ToDTO(comment *model.PageView) dto.CommentDTO {
	return dto.CommentDTO{
		ID:        comment.ID,
		ArticleID: comment.ArticleID,
		UserID:    comment.UserID,
		IP:        comment.IP,
		CreatedAt: comment.CreatedAt,
	}
}

type MediaRepository struct {
	*Repository
}

func NewMediaRepository(db *gorm.DB) *MediaRepository {
	return &MediaRepository{NewRepository(db)}
}

func (r *MediaRepository) FindAll(page, pageSize int, category string) ([]model.PageView, int64, error) {
	var media []model.PageView
	var total int64

	query := r.DB().Model(&model.PageView{})
	if category != "" {
		query = query.Where("category = ?", category)
	}
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&media).Error
	return media, total, err
}

func (r *MediaRepository) FindByID(id uint) (*model.PageView, error) {
	var media model.PageView
	err := r.DB().First(&media, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &media, nil
}

func (r *MediaRepository) Create(media *model.PageView) error {
	return r.DB().Create(media).Error
}

func (r *MediaRepository) Delete(id uint) error {
	return r.DB().Delete(&model.PageView{}, id).Error
}
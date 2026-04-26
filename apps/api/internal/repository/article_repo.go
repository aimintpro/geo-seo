package repository

import (
	"api/internal/model"
	"gorm.io/gorm"
)

type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

type ArticleFilter struct {
	Status     string
	CategoryID uint
	TagID      uint
	Keyword    string
	Page       int
	PageSize   int
}

func (r *ArticleRepository) FindAll(filter ArticleFilter) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64

	query := r.db.Model(&model.Article{})

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}

	if filter.Keyword != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
	}

	if filter.TagID > 0 {
		query = query.Joins("JOIN article_tags ON articles.id = article_tags.article_id").
			Where("article_tags.tag_id = ?", filter.TagID)
	}

	query.Count(&total)

	offset := (filter.Page - 1) * filter.PageSize
	err := query.Preload("Category").Preload("Tags").
		Order("created_at DESC").
		Offset(offset).Limit(filter.PageSize).
		Find(&articles).Error

	return articles, total, err
}

func (r *ArticleRepository) FindBySlug(slug string) (*model.Article, error) {
	var article model.Article
	err := r.db.Preload("Category").Preload("Tags").
		Where("slug = ?", slug).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *ArticleRepository) FindByID(id uint) (*model.Article, error) {
	var article model.Article
	err := r.db.Preload("Category").Preload("Tags").First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *ArticleRepository) Create(article *model.Article) error {
	return r.db.Create(article).Error
}

func (r *ArticleRepository) Update(id uint, article *model.Article) error {
	return r.db.Save(article).Error
}

func (r *ArticleRepository) Delete(id uint) error {
	return r.db.Delete(&model.Article{}, id).Error
}

func (r *ArticleRepository) IncrementViewCount(id uint) error {
	return r.db.Model(&model.Article{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}

func (r *ArticleRepository) Publish(id uint) error {
	return r.db.Model(&model.Article{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       "published",
			"published_at": gorm.Expr("NOW()"),
		}).Error
}

func (r *ArticleRepository) Unpublish(id uint) error {
	return r.db.Model(&model.Article{}).Where("id = ?", id).
		Update("status", "draft").Error
}

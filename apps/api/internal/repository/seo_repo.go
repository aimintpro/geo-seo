package repository

import (
	"blog-api/internal/model"
	"errors"

	"gorm.io/gorm"
)

type SeoRepository struct {
	*Repository
}

func NewSeoRepository(db *gorm.DB) *SeoRepository {
	return &SeoRepository{NewRepository(db)}
}

func (r *SeoRepository) FindByKey(key string) (*model.SeoSettings, error) {
	var setting model.SeoSettings
	err := r.DB().Where("key = ?", key).First(&setting).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &setting, nil
}

func (r *SeoRepository) FindAll() ([]model.SeoSettings, error) {
	var settings []model.SeoSettings
	err := r.DB().Order("key ASC").Find(&settings).Error
	return settings, err
}

func (r *SeoRepository) Create(setting *model.SeoSettings) error {
	return r.DB().Create(setting).Error
}

func (r *SeoRepository) Update(key, value string) error {
	var setting model.SeoSettings
	err := r.DB().Where("key = ?", key).First(&setting).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			setting = model.SeoSettings{Key: key, Value: value}
			return r.DB().Create(&setting).Error
		}
		return err
	}
	return r.DB().Model(&setting).Update("value", value).Error
}
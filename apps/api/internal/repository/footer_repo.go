package repository

import (
	"api/internal/model"
	"gorm.io/gorm"
)

type FooterRepository struct {
	db *gorm.DB
}

func NewFooterRepository(db *gorm.DB) *FooterRepository {
	return &FooterRepository{db: db}
}

func (r *FooterRepository) Get() (*model.FooterConfig, error) {
	var footer model.FooterConfig
	err := r.db.Preload("Columns", func(db *gorm.DB) *gorm.DB {
		return db.Order("`order` ASC")
	}).First(&footer).Error
	if err != nil {
		return nil, err
	}
	return &footer, nil
}

func (r *FooterRepository) Update(footer *model.FooterConfig) error {
	return r.db.Save(footer).Error
}

func (r *FooterRepository) GetColumns() ([]model.FooterColumn, error) {
	var columns []model.FooterColumn
	err := r.db.Order("`order` ASC").Find(&columns).Error
	return columns, err
}

func (r *FooterRepository) CreateColumn(column *model.FooterColumn) error {
	return r.db.Create(column).Error
}

func (r *FooterRepository) UpdateColumn(id uint, updates map[string]interface{}) error {
	return r.db.Model(&model.FooterColumn{}).Where("id = ?", id).Updates(updates).Error
}

func (r *FooterRepository) DeleteColumn(id uint) error {
	return r.db.Delete(&model.FooterColumn{}, id).Error
}

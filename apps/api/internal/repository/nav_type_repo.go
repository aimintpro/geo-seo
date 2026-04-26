package repository

import (
	"api/internal/model"
	"gorm.io/gorm"
)

type NavTypeRepository struct {
	db *gorm.DB
}

func NewNavTypeRepository(db *gorm.DB) *NavTypeRepository {
	return &NavTypeRepository{db: db}
}

func (r *NavTypeRepository) FindAll() ([]model.NavType, error) {
	var navTypes []model.NavType
	err := r.db.Preload("Links", func(db *gorm.DB) *gorm.DB {
		return db.Where("status = ?", "active").Order("`order` ASC")
	}).Order("`order` ASC, id ASC").Find(&navTypes).Error
	return navTypes, err
}

func (r *NavTypeRepository) FindBySlug(slug string) (*model.NavType, error) {
	var navType model.NavType
	err := r.db.Preload("Links").Where("slug = ?", slug).First(&navType).Error
	if err != nil {
		return nil, err
	}
	return &navType, nil
}

func (r *NavTypeRepository) FindByID(id uint) (*model.NavType, error) {
	var navType model.NavType
	err := r.db.Preload("Links").First(&navType, id).Error
	if err != nil {
		return nil, err
	}
	return &navType, nil
}

func (r *NavTypeRepository) Create(navType *model.NavType) error {
	return r.db.Create(navType).Error
}

func (r *NavTypeRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&model.NavType{}).Where("id = ?", id).Updates(updates).Error
}

func (r *NavTypeRepository) Delete(id uint) error {
	return r.db.Delete(&model.NavType{}, id).Error
}

func (r *NavTypeRepository) CreateLink(link *model.NavLink) error {
	return r.db.Create(link).Error
}

func (r *NavTypeRepository) UpdateLink(id uint, updates map[string]interface{}) error {
	return r.db.Model(&model.NavLink{}).Where("id = ?", id).Updates(updates).Error
}

func (r *NavTypeRepository) DeleteLink(id uint) error {
	return r.db.Delete(&model.NavLink{}, id).Error
}

package repository

import (
	"api/internal/model"
	"gorm.io/gorm"
)

type NavRepository struct {
	db *gorm.DB
}

func NewNavRepository(db *gorm.DB) *NavRepository {
	return &NavRepository{db: db}
}

func (r *NavRepository) FindAll() ([]model.NavItem, error) {
	var navs []model.NavItem
	err := r.db.Where("status = ?", "active").Order("`order` ASC, id ASC").Find(&navs).Error
	return navs, err
}

func (r *NavRepository) FindByID(id uint) (*model.NavItem, error) {
	var nav model.NavItem
	err := r.db.First(&nav, id).Error
	if err != nil {
		return nil, err
	}
	return &nav, nil
}

func (r *NavRepository) Create(nav *model.NavItem) error {
	return r.db.Create(nav).Error
}

func (r *NavRepository) Update(id uint, updates map[string]interface{}) error {
	return r.db.Model(&model.NavItem{}).Where("id = ?", id).Updates(updates).Error
}

func (r *NavRepository) Delete(id uint) error {
	return r.db.Delete(&model.NavItem{}, id).Error
}

func (r *NavRepository) BulkUpdate(navs []model.NavItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, nav := range navs {
			if err := tx.Save(&nav).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

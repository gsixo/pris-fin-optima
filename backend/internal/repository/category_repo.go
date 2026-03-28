package repository

import (
	"context"

	"github.com/gsixo/pris-fin-optima/internal/models"
	"gorm.io/gorm"
)

type categoryRepo struct{}

func NewCategoryRepository() CategoryRepository {
	return &categoryRepo{}
}

func (r *categoryRepo) Create(ctx context.Context, db *gorm.DB, c *models.Category) error {
	return db.WithContext(ctx).Create(c).Error
}

func (r *categoryRepo) FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Category, error) {
	var c models.Category
	if err := db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *categoryRepo) FindByName(ctx context.Context, db *gorm.DB, name string) (*models.Category, error) {
	var c models.Category
	if err := db.WithContext(ctx).Where("name = ?", name).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *categoryRepo) List(ctx context.Context, db *gorm.DB) ([]models.Category, error) {
	var categories []models.Category
	if err := db.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

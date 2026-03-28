package repository

import (
	"context"

	"github.com/gsixo/pris-fin-optima/internal/models"
	"gorm.io/gorm"
)

type personRepo struct{}

func NewPersonRepository() PersonRepository {
	return &personRepo{}
}

func (r *personRepo) Create(ctx context.Context, db *gorm.DB, p *models.Person) error {
	return db.WithContext(ctx).Create(p).Error
}

func (r *personRepo) FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Person, error) {
	var p models.Person
	if err := db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *personRepo) FindByEmail(ctx context.Context, db *gorm.DB, email string) (*models.Person, error) {
	var p models.Person
	if err := db.WithContext(ctx).Where("email = ?", email).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *personRepo) List(ctx context.Context, db *gorm.DB) ([]models.Person, error) {
	var persons []models.Person
	if err := db.WithContext(ctx).Find(&persons).Error; err != nil {
		return nil, err
	}
	return persons, nil
}

package repository

import (
	"context"

	"github.com/gsixo/pris-fin-optima/internal/models"
	"gorm.io/gorm"
)

type accountRepo struct{}

func NewAccountRepository() AccountRepository {
	return &accountRepo{}
}

func (r *accountRepo) Create(ctx context.Context, db *gorm.DB, a *models.Account) error {
	return db.WithContext(ctx).Create(a).Error
}

func (r *accountRepo) FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Account, error) {
	var a models.Account
	if err := db.WithContext(ctx).First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *accountRepo) FindByPerson(ctx context.Context, db *gorm.DB, personID uint) ([]models.Account, error) {
	var accounts []models.Account
	if err := db.WithContext(ctx).Where("person_id = ?", personID).Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

func (r *accountRepo) Update(ctx context.Context, db *gorm.DB, a *models.Account) error {
	return db.WithContext(ctx).Save(a).Error
}

func (r *accountRepo) Delete(ctx context.Context, db *gorm.DB, id uint) error {
	return db.WithContext(ctx).Delete(&models.Account{}, id).Error
}

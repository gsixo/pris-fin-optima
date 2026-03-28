package repository

import (
	"context"

	"github.com/gsixo/pris-fin-optima/internal/models"
	"gorm.io/gorm"
)

type offerRepo struct{}

func NewOfferRepository() OfferRepository {
	return &offerRepo{}
}

func (r *offerRepo) Create(ctx context.Context, db *gorm.DB, o *models.Offer) error {
	return db.WithContext(ctx).Create(o).Error
}

func (r *offerRepo) BulkCreate(ctx context.Context, db *gorm.DB, offers []models.Offer) error {
	return db.WithContext(ctx).CreateInBatches(offers, 50).Error
}

func (r *offerRepo) FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Offer, error) {
	var o models.Offer
	if err := db.WithContext(ctx).Preload("Category").First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *offerRepo) FindByPerson(ctx context.Context, db *gorm.DB, personID uint) ([]models.Offer, error) {
	var offers []models.Offer
	err := db.WithContext(ctx).
		Preload("Category").
		Where("person_id = ?", personID).
		Order("generated_at DESC").
		Find(&offers).Error
	return offers, err
}

func (r *offerRepo) Update(ctx context.Context, db *gorm.DB, o *models.Offer) error {
	return db.WithContext(ctx).Save(o).Error
}

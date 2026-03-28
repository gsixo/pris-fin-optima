package repository

import (
	"context"
	"time"

	"github.com/gsixo/pris-fin-optima/internal/models"
	"gorm.io/gorm"
)

type PersonRepository interface {
	Create(ctx context.Context, db *gorm.DB, p *models.Person) error
	FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Person, error)
	FindByEmail(ctx context.Context, db *gorm.DB, email string) (*models.Person, error)
	List(ctx context.Context, db *gorm.DB) ([]models.Person, error)
}

type AccountRepository interface {
	Create(ctx context.Context, db *gorm.DB, a *models.Account) error
	FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Account, error)
	FindByPerson(ctx context.Context, db *gorm.DB, personID uint) ([]models.Account, error)
	Update(ctx context.Context, db *gorm.DB, a *models.Account) error
	Delete(ctx context.Context, db *gorm.DB, id uint) error
}

type CategoryRepository interface {
	Create(ctx context.Context, db *gorm.DB, c *models.Category) error
	FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Category, error)
	FindByName(ctx context.Context, db *gorm.DB, name string) (*models.Category, error)
	List(ctx context.Context, db *gorm.DB) ([]models.Category, error)
}

type TransactionFilter struct {
	CategoryID *uint
	Month      *int
	Year       *int
	StartDate  *time.Time
	EndDate    *time.Time
	TxType     string
	SortBy     string
	SortOrder  string
	Page       int
	Limit      int
}

type TransactionRepository interface {
	Create(ctx context.Context, db *gorm.DB, tx *models.Transaction) error
	BulkCreate(ctx context.Context, db *gorm.DB, txs []models.Transaction) error
	FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Transaction, error)
	FindByAccount(ctx context.Context, db *gorm.DB, accountID uint, filter TransactionFilter) ([]models.Transaction, int64, error)
	FindByPersonAndPeriod(ctx context.Context, db *gorm.DB, personID uint, start, end time.Time) ([]models.Transaction, error)
	Delete(ctx context.Context, db *gorm.DB, id uint) error
}

type OfferRepository interface {
	Create(ctx context.Context, db *gorm.DB, o *models.Offer) error
	BulkCreate(ctx context.Context, db *gorm.DB, offers []models.Offer) error
	FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Offer, error)
	FindByPerson(ctx context.Context, db *gorm.DB, personID uint) ([]models.Offer, error)
	Update(ctx context.Context, db *gorm.DB, o *models.Offer) error
}

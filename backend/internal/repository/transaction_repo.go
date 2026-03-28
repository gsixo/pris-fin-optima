package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/gsixo/pris-fin-optima/internal/models"
	"gorm.io/gorm"
)

type transactionRepo struct{}

func NewTransactionRepository() TransactionRepository {
	return &transactionRepo{}
}

func (r *transactionRepo) Create(ctx context.Context, db *gorm.DB, tx *models.Transaction) error {
	return db.WithContext(ctx).Create(tx).Error
}

func (r *transactionRepo) BulkCreate(ctx context.Context, db *gorm.DB, txs []models.Transaction) error {
	return db.WithContext(ctx).CreateInBatches(txs, 100).Error
}

func (r *transactionRepo) FindByID(ctx context.Context, db *gorm.DB, id uint) (*models.Transaction, error) {
	var tx models.Transaction
	if err := db.WithContext(ctx).Preload("Category").First(&tx, id).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepo) FindByAccount(ctx context.Context, db *gorm.DB, accountID uint, filter TransactionFilter) ([]models.Transaction, int64, error) {
	q := db.WithContext(ctx).Model(&models.Transaction{}).
		Preload("Category").
		Where("account_id = ?", accountID)

	if filter.CategoryID != nil {
		q = q.Where("category_id = ?", *filter.CategoryID)
	}
	if filter.TxType != "" {
		q = q.Where("type = ?", filter.TxType)
	}
	if filter.Month != nil && filter.Year != nil {
		q = q.Where("MONTH(transaction_date) = ? AND YEAR(transaction_date) = ?", *filter.Month, *filter.Year)
	} else if filter.StartDate != nil && filter.EndDate != nil {
		q = q.Where("transaction_date BETWEEN ? AND ?", filter.StartDate, filter.EndDate)
	} else if filter.Year != nil {
		q = q.Where("YEAR(transaction_date) = ?", *filter.Year)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortBy := "transaction_date"
	if filter.SortBy != "" {
		allowed := map[string]bool{"transaction_date": true, "amount": true, "store": true, "created_at": true}
		if allowed[filter.SortBy] {
			sortBy = filter.SortBy
		}
	}
	sortOrder := "desc"
	if filter.SortOrder == "asc" {
		sortOrder = "asc"
	}
	q = q.Order(fmt.Sprintf("%s %s", sortBy, sortOrder))

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 200 {
		limit = 50
	}
	q = q.Offset((page - 1) * limit).Limit(limit)

	var txs []models.Transaction
	if err := q.Find(&txs).Error; err != nil {
		return nil, 0, err
	}
	return txs, total, nil
}

func (r *transactionRepo) FindByPersonAndPeriod(ctx context.Context, db *gorm.DB, personID uint, start, end time.Time) ([]models.Transaction, error) {
	var txs []models.Transaction
	err := db.WithContext(ctx).
		Preload("Category").
		Joins("JOIN accounts ON accounts.id = transactions.account_id").
		Where("accounts.person_id = ? AND transaction_date BETWEEN ? AND ?", personID, start, end).
		Find(&txs).Error
	return txs, err
}

func (r *transactionRepo) Delete(ctx context.Context, db *gorm.DB, id uint) error {
	return db.WithContext(ctx).Delete(&models.Transaction{}, id).Error
}

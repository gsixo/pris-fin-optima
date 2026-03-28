package models

import "time"

type TransactionType string

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

type Transaction struct {
	ID              uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountID       uint            `gorm:"not null;index" json:"account_id"`
	CategoryID      uint            `gorm:"not null;index" json:"category_id"`
	Store           string          `gorm:"size:255;not null" json:"store"`
	Amount          float64         `gorm:"type:decimal(15,2);not null" json:"amount"`
	Type            TransactionType `gorm:"type:enum('income','expense');not null;default:'expense'" json:"type"`
	TransactionDate time.Time       `gorm:"type:date;not null;index" json:"transaction_date"`
	Description     string          `gorm:"type:text" json:"description"`
	CreatedAt       time.Time       `json:"created_at"`

	Account  Account  `gorm:"foreignKey:AccountID" json:"account,omitempty"`
	Category Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

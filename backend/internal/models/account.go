package models

import "time"

type AccountType string

const (
	AccountTypeChecking AccountType = "checking"
	AccountTypeSavings  AccountType = "savings"
	AccountTypeCredit   AccountType = "credit"
	AccountTypeCash     AccountType = "cash"
)

type Account struct {
	ID        uint        `gorm:"primaryKey;autoIncrement" json:"id"`
	PersonID  uint        `gorm:"not null;index" json:"person_id"`
	Name      string      `gorm:"size:255;not null" json:"name"`
	Type      AccountType `gorm:"type:enum('checking','savings','credit','cash');not null;default:'checking'" json:"type"`
	Currency  string      `gorm:"size:3;not null;default:'RUB'" json:"currency"`
	Balance   float64     `gorm:"type:decimal(15,2);not null;default:0" json:"balance"`
	CreatedAt time.Time   `json:"created_at"`

	Person       Person        `gorm:"foreignKey:PersonID" json:"-"`
	Transactions []Transaction `gorm:"foreignKey:AccountID" json:"transactions,omitempty"`
}

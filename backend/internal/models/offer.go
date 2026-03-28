package models

import "time"

type OfferStatus string

const (
	OfferStatusActive    OfferStatus = "active"
	OfferStatusDismissed OfferStatus = "dismissed"
	OfferStatusApplied   OfferStatus = "applied"
)

type Offer struct {
	ID               uint        `gorm:"primaryKey;autoIncrement" json:"id"`
	PersonID         uint        `gorm:"not null;index" json:"person_id"`
	CategoryID       *uint       `gorm:"index" json:"category_id"`
	Title            string      `gorm:"size:255;not null" json:"title"`
	Description      string      `gorm:"type:text;not null" json:"description"`
	PotentialSavings *float64    `gorm:"type:decimal(15,2)" json:"potential_savings"`
	Status           OfferStatus `gorm:"type:enum('active','dismissed','applied');not null;default:'active'" json:"status"`
	PeriodStart      time.Time   `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd        time.Time   `gorm:"type:date;not null" json:"period_end"`
	GeneratedAt      time.Time   `gorm:"not null;default:CURRENT_TIMESTAMP" json:"generated_at"`

	Person   Person    `gorm:"foreignKey:PersonID" json:"-"`
	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

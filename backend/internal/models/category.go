package models

type Category struct {
	ID       uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name     string `gorm:"size:100;not null" json:"name"`
	Icon     string `gorm:"size:50" json:"icon"`
	Color    string `gorm:"size:7" json:"color"`
	IsSystem bool   `gorm:"not null;default:0" json:"is_system"`
}

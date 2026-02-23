package entity

import (
	"gorm.io/gorm"
)

type Profile struct {
	gorm.Model
	UserID    uint   `gorm:"uniqueIndex"`
	FirstName string `gorm:"type:varchar(100);not null"`
	LastName  string `gorm:"type:varchar(100);not null"`
	Address   string `gorm:"type:varchar(255)"`
	Active    bool   `gorm:"default:false"`
}

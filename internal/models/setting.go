package models

import (
	"time"

	"gorm.io/gorm"
)

// Setting represents a global application setting
type Setting struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Key       string         `gorm:"uniqueIndex;not null" json:"key"`
	Value     string         `json:"value"`
}

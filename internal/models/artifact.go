package models

import (
	"time"

	"gorm.io/gorm"
)

// Artifact represents a persistent key-value store item
type Artifact struct {
	ID        string         `gorm:"primarykey;type:uuid" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserID    uint           `gorm:"index;not null" json:"user_id"`
	Key       string         `gorm:"index;not null" json:"key"`
	Value     string         `gorm:"type:text" json:"value"`
	Scope     string         `gorm:"default:'personal'" json:"scope"` // personal, shared
}

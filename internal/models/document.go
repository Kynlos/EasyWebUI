package models

import (
	"time"

	"gorm.io/gorm"
)

// Document represents an uploaded file for RAG
type Document struct {
	ID        string         `gorm:"primarykey;type:uuid" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserID    uint           `gorm:"index;not null" json:"user_id"`
	Filename  string         `json:"filename"`
	MimeType  string         `json:"mime_type"`
	Size      int64          `json:"size"`
	Status    string         `gorm:"default:'pending'" json:"status"` // pending, processing, ready, error
	Content   string         `gorm:"type:text" json:"-"`              // Extracted text content
}

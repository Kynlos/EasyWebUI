package models

import (
	"time"

	"gorm.io/gorm"
)

// Chat represents a conversation session
type Chat struct {
	ID        string         `gorm:"primarykey;type:uuid" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserID    uint           `gorm:"index;not null" json:"user_id"`
	Title     string         `json:"title"`
	Messages  []ChatMessage  `gorm:"foreignKey:ChatID" json:"messages"`
}

// ChatMessage represents a single message within a chat
type ChatMessage struct {
	ID        string         `gorm:"primarykey;type:uuid" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	ChatID    string         `gorm:"index;not null" json:"chat_id"`
	ParentID  *string        `gorm:"index" json:"parent_id"` // For branching
	Role      string         `gorm:"not null" json:"role"`   // system, user, assistant
	Content   string         `gorm:"type:text;not null" json:"content"`
	Model     string         `json:"model"` // The model used to generate this message (if assistant)
}

package database

import (
	"log"
	"os"
	"path/filepath"

	"github.com/Kynlos/EasyWebUI/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB initializes the database connection and runs migrations
func InitDB(dbPath string) {
	var err error

	// Check if PostgreSQL DSN is provided via environment variable
	dsn := os.Getenv("DATABASE_URL")

	// Configure GORM logger to only show errors (hides migration SQL)
	gormLogger := logger.Default.LogMode(logger.Error)

	if dsn != "" {
		// Use PostgreSQL
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: gormLogger,
		})
	} else {
		// Fallback to SQLite
		// Ensure directory exists
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}

		DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
			Logger: gormLogger,
		})
	}

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	err = DB.AutoMigrate(
		&models.User{},
		&models.Setting{},
		&models.Chat{},
		&models.ChatMessage{},
		&models.Artifact{},
		&models.Document{},
		// Add other models here as they are created
	)
	if err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}
}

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

	if dsn != "" {
		// Use PostgreSQL
		log.Println("Connecting to PostgreSQL database...")
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
	} else {
		// Fallback to SQLite
		log.Println("Connecting to SQLite database...")
		// Ensure directory exists
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}

		DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
	}

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connection established")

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

	log.Println("Database migrations completed")
}

package database

import (
	"log"
	"os"
	"vue-golang-backend/internal/model"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "scrap.db"
	}

	db, err := gorm.Open(sqlite.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connection established")

	// Migrate the schema
	err = db.AutoMigrate(&model.Item{}, &model.Transaction{}, &model.User{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database migration completed")

	DB = db
}

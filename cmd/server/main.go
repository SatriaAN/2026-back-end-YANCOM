package main

import (
	"log"

	"vue-golang-backend/config"
	"vue-golang-backend/internal/database"
	"vue-golang-backend/internal/router"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup database
	database.Connect()

	// Setup router
	r := router.Setup()

	// Start server
	log.Printf("🚀 Server running on http://localhost:%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

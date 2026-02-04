// Package main is the entry point for the project-webhook server.
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/sakran/project-webhook/internal/api"
	"github.com/sakran/project-webhook/internal/config"
	"github.com/sakran/project-webhook/internal/database"
	"github.com/sakran/project-webhook/internal/line"
	"github.com/sakran/project-webhook/internal/models"
)

func main() {
	// Load .env file (ignore error if file doesn't exist)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database connection (if enabled)
	var db = database.DB
	if cfg.Database.Enabled {
		dbConfig := &database.Config{
			Host:     cfg.Database.Host,
			Port:     cfg.Database.Port,
			User:     cfg.Database.User,
			Password: cfg.Database.Password,
			DBName:   cfg.Database.DBName,
		}

		db, err = database.Connect(dbConfig)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		defer database.Close()

		// Auto migrate models
		if err := database.AutoMigrate(
			&models.User{},
		); err != nil {
			log.Fatalf("Failed to migrate database: %v", err)
		}
		log.Println("Database migration completed")
	} else {
		log.Println("Database connection disabled")
	}

	// Initialize LINE client
	lineClient, err := line.NewClient(cfg.LINE.ChannelToken, cfg.LINE.ChannelSecret)
	if err != nil {
		log.Fatalf("Failed to create LINE client: %v", err)
	}

	// Setup router
	router := api.NewRouter(lineClient, db)
	app := router.App()

	// Start server in goroutine
	go func() {
		log.Printf("Starting server on %s", cfg.Server.Address())
		log.Printf("Webhook endpoint: http://%s/webhook", cfg.Server.Address())
		log.Printf("Health check: http://%s/health", cfg.Server.Address())
		if cfg.Database.Enabled {
			log.Printf("Users API: http://%s/api/users", cfg.Server.Address())
		}

		if err := app.Listen(cfg.Server.Address()); err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	if err := app.Shutdown(); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

// Package api provides HTTP routing and server setup.
package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/sakran/project-webhook/internal/handler"
	"github.com/sakran/project-webhook/internal/line"
	"github.com/sakran/project-webhook/internal/middleware"
	"github.com/sakran/project-webhook/internal/repository"
	"github.com/sakran/project-webhook/internal/service"
	"gorm.io/gorm"
)

// Router holds the Fiber app and handlers.
type Router struct {
	app            *fiber.App
	webhookHandler *handler.WebhookHandler
	userHandler    *handler.UserHandler
}

// NewRouter creates a new Fiber router with all routes configured.
func NewRouter(lineClient *line.Client, db *gorm.DB) *Router {
	app := fiber.New(fiber.Config{
		AppName: "Food Project Webhook",
	})

	r := &Router{
		app:            app,
		webhookHandler: handler.NewWebhookHandler(lineClient),
	}

	// Initialize handlers if database is available
	if db != nil {
		userRepo := repository.NewUserRepository(db)
		userService := service.NewUserService(userRepo)
		r.userHandler = handler.NewUserHandler(userService)
	}

	r.setupMiddleware()
	r.setupRoutes()
	return r
}

// setupMiddleware configures middleware.
func (r *Router) setupMiddleware() {
	// Logger middleware
	r.app.Use(logger.New(logger.Config{
		Format: "${time} ${method} ${path} ${status} ${latency}\n",
	}))

	// Recover middleware
	r.app.Use(recover.New())

	// CORS middleware
	r.app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Content-Type,X-Line-Signature,X-API-Key,Authorization",
	}))
}

// setupRoutes configures all HTTP routes.
func (r *Router) setupRoutes() {
	// Health check endpoint
	r.app.Get("/health", handler.HealthCheck)
	r.app.Get("/", handler.HealthCheck)

	// LINE webhook endpoint (no API key required)
	r.app.Post("/webhook", r.webhookHandler.HandleWebhook)
	r.app.Post("/webhook/line", r.webhookHandler.HandleWebhook)
	r.app.Post("/callback", r.webhookHandler.HandleWebhook)

	// API routes (with API key middleware)
	api := r.app.Group("/api", middleware.APIKeyAuth())

	// User API endpoints
	if r.userHandler != nil {
		users := api.Group("/users")
		users.Post("/", r.userHandler.Create)
		users.Get("/", r.userHandler.List)
		users.Get("/:id", r.userHandler.GetByID)
		users.Put("/:id", r.userHandler.Update)
		users.Delete("/:id", r.userHandler.Delete)
	}
}

// App returns the Fiber app instance.
func (r *Router) App() *fiber.App {
	return r.app
}

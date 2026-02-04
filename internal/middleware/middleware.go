// Package middleware provides Fiber middleware functions.
package middleware

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
)

// APIKeyAuth validates X-API-Key header for protected routes.
func APIKeyAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get API key from environment
		apiKey := os.Getenv("API_KEY")
		if apiKey == "" {
			// If no API key is configured, allow all requests (development mode)
			log.Println("Warning: API_KEY not configured, skipping authentication")
			return c.Next()
		}

		// Get API key from request header
		requestAPIKey := c.Get("X-API-Key")
		if requestAPIKey == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Missing X-API-Key header",
			})
		}

		// Validate API key
		if requestAPIKey != apiKey {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid API key",
			})
		}

		return c.Next()
	}
}

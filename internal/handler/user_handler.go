// Package handler provides HTTP handlers.
package handler

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/sakran/project-webhook/internal/service"
)

// UserHandler handles user-related HTTP requests.
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new user handler.
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// Create handles user creation.
func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req service.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	resp, err := h.userService.Create(c.Context(), &req)
	if err != nil {
		log.Printf("Create user error: %v", err)

		switch {
		case errors.Is(err, service.ErrLineUserIDExists):
			return h.respondError(c, fiber.StatusConflict, "LINE user ID already exists")
		case errors.Is(err, service.ErrInvalidLineUserID):
			return h.respondError(c, fiber.StatusBadRequest, "LINE user ID is required")
		default:
			return h.respondError(c, fiber.StatusInternalServerError, "Failed to create user")
		}
	}

	return h.respondSuccess(c, fiber.StatusCreated, "User created successfully", resp)
}

// GetByID handles getting a user by ID.
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	resp, err := h.userService.GetByID(c.Context(), uint(id))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.respondError(c, fiber.StatusNotFound, "User not found")
		}
		log.Printf("Get user error: %v", err)
		return h.respondError(c, fiber.StatusInternalServerError, "Failed to get user")
	}

	return h.respondSuccess(c, fiber.StatusOK, "User retrieved successfully", resp)
}

// List handles listing users.
func (h *UserHandler) List(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 10)

	users, total, err := h.userService.List(c.Context(), page, pageSize)
	if err != nil {
		log.Printf("List users error: %v", err)
		return h.respondError(c, fiber.StatusInternalServerError, "Failed to list users")
	}

	return h.respondSuccess(c, fiber.StatusOK, "Users retrieved successfully", fiber.Map{
		"users":     users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// Update handles user update.
func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	var req service.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	resp, err := h.userService.Update(c.Context(), uint(id), &req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.respondError(c, fiber.StatusNotFound, "User not found")
		}
		log.Printf("Update user error: %v", err)
		return h.respondError(c, fiber.StatusInternalServerError, "Failed to update user")
	}

	return h.respondSuccess(c, fiber.StatusOK, "User updated successfully", resp)
}

// Delete handles user deletion.
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "Invalid user ID")
	}

	if err := h.userService.Delete(c.Context(), uint(id)); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return h.respondError(c, fiber.StatusNotFound, "User not found")
		}
		log.Printf("Delete user error: %v", err)
		return h.respondError(c, fiber.StatusInternalServerError, "Failed to delete user")
	}

	return h.respondSuccess(c, fiber.StatusOK, "User deleted successfully", nil)
}

// respondSuccess sends a success response.
func (h *UserHandler) respondSuccess(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"success": true,
		"message": message,
		"data":    data,
	})
}

// respondError sends an error response.
func (h *UserHandler) respondError(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"success": false,
		"error":   message,
	})
}

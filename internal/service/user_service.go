// Package service provides business logic.
package service

import (
	"context"
	"errors"

	"github.com/sakran/project-webhook/internal/models"
	"github.com/sakran/project-webhook/internal/repository"
	"gorm.io/gorm"
)

// User errors
var (
	ErrUserNotFound      = errors.New("user not found")
	ErrLineUserIDExists  = errors.New("LINE user ID already exists")
	ErrInvalidLineUserID = errors.New("invalid LINE user ID")
)

// UserService handles user business logic.
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService creates a new user service.
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUserRequest represents a create user request.
type CreateUserRequest struct {
	LineUserID  string `json:"line_user_id"`
	DisplayName string `json:"display_name"`
	PictureURL  string `json:"picture_url"`
	StatusMsg   string `json:"status_message"`
}

// UserResponse represents a user response.
type UserResponse struct {
	ID          uint   `json:"id"`
	LineUserID  string `json:"line_user_id"`
	DisplayName string `json:"display_name"`
	PictureURL  string `json:"picture_url"`
	StatusMsg   string `json:"status_message"`
	IsFollowing bool   `json:"is_following"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// toResponse converts a user model to response.
func toResponse(user *models.User) *UserResponse {
	return &UserResponse{
		ID:          user.ID,
		LineUserID:  user.LineUserID,
		DisplayName: user.DisplayName,
		PictureURL:  user.PictureURL,
		StatusMsg:   user.StatusMsg,
		IsFollowing: user.IsFollowing,
		CreatedAt:   user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// Create creates a new user.
func (s *UserService) Create(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	if req.LineUserID == "" {
		return nil, ErrInvalidLineUserID
	}

	// Check if user already exists
	existing, err := s.repo.GetByLineUserID(ctx, req.LineUserID)
	if err == nil && existing != nil {
		return nil, ErrLineUserIDExists
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user := &models.User{
		LineUserID:  req.LineUserID,
		DisplayName: req.DisplayName,
		PictureURL:  req.PictureURL,
		StatusMsg:   req.StatusMsg,
		IsFollowing: true,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return toResponse(user), nil
}

// GetByID gets a user by ID.
func (s *UserService) GetByID(ctx context.Context, id uint) (*UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return toResponse(user), nil
}

// GetByLineUserID gets a user by LINE user ID.
func (s *UserService) GetByLineUserID(ctx context.Context, lineUserID string) (*UserResponse, error) {
	user, err := s.repo.GetByLineUserID(ctx, lineUserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return toResponse(user), nil
}

// FindOrCreate finds or creates a user by LINE user ID.
func (s *UserService) FindOrCreate(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	if req.LineUserID == "" {
		return nil, ErrInvalidLineUserID
	}

	user, err := s.repo.FindOrCreate(ctx, req.LineUserID)
	if err != nil {
		return nil, err
	}

	// Update user info if provided
	if req.DisplayName != "" || req.PictureURL != "" || req.StatusMsg != "" {
		if req.DisplayName != "" {
			user.DisplayName = req.DisplayName
		}
		if req.PictureURL != "" {
			user.PictureURL = req.PictureURL
		}
		if req.StatusMsg != "" {
			user.StatusMsg = req.StatusMsg
		}
		if err := s.repo.Update(ctx, user); err != nil {
			return nil, err
		}
	}

	return toResponse(user), nil
}

// UpdateUserRequest represents an update user request.
type UpdateUserRequest struct {
	DisplayName string `json:"display_name"`
	PictureURL  string `json:"picture_url"`
	StatusMsg   string `json:"status_message"`
	IsFollowing *bool  `json:"is_following,omitempty"`
}

// Update updates a user.
func (s *UserService) Update(ctx context.Context, id uint, req *UpdateUserRequest) (*UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if req.DisplayName != "" {
		user.DisplayName = req.DisplayName
	}
	if req.PictureURL != "" {
		user.PictureURL = req.PictureURL
	}
	if req.StatusMsg != "" {
		user.StatusMsg = req.StatusMsg
	}
	if req.IsFollowing != nil {
		user.IsFollowing = *req.IsFollowing
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return toResponse(user), nil
}

// List gets all users with pagination.
func (s *UserService) List(ctx context.Context, page, pageSize int) ([]UserResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize
	users, total, err := s.repo.List(ctx, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]UserResponse, len(users))
	for i, user := range users {
		responses[i] = *toResponse(&user)
	}

	return responses, total, nil
}

// Delete deletes a user.
func (s *UserService) Delete(ctx context.Context, id uint) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}

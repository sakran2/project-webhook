// Package repository provides data access layer.
package repository

import (
	"context"

	"github.com/sakran/project-webhook/internal/models"
	"gorm.io/gorm"
)

// UserRepository handles user data operations.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user.
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetByID gets a user by ID.
func (r *UserRepository) GetByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByLineUserID gets a user by LINE user ID.
func (r *UserRepository) GetByLineUserID(ctx context.Context, lineUserID string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("line_user_id = ?", lineUserID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update updates a user.
func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete soft deletes a user.
func (r *UserRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.User{}, id).Error
}

// FindOrCreate finds or creates a user by LINE user ID.
func (r *UserRepository) FindOrCreate(ctx context.Context, lineUserID string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("line_user_id = ?", lineUserID).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		user = models.User{
			LineUserID:  lineUserID,
			IsFollowing: true,
		}
		if err := r.db.WithContext(ctx).Create(&user).Error; err != nil {
			return nil, err
		}
		return &user, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateFollowStatus updates the follow status of a user.
func (r *UserRepository) UpdateFollowStatus(ctx context.Context, lineUserID string, isFollowing bool) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("line_user_id = ?", lineUserID).
		Update("is_following", isFollowing).Error
}

// List gets all users with pagination.
func (r *UserRepository) List(ctx context.Context, offset, limit int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	r.db.WithContext(ctx).Model(&models.User{}).Count(&total)

	err := r.db.WithContext(ctx).
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&users).Error

	return users, total, err
}

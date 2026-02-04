// Package models provides database models.
package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a LINE user.
type User struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	LineUserID  string         `gorm:"uniqueIndex;size:50;not null" json:"line_user_id"`
	DisplayName string         `gorm:"size:255" json:"display_name"`
	PictureURL  string         `gorm:"size:500" json:"picture_url"`
	StatusMsg   string         `gorm:"size:500" json:"status_message"`
	IsFollowing bool           `gorm:"default:true" json:"is_following"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName returns the table name for User model.
func (User) TableName() string {
	return "users"
}

package data

import (
	"context"
	"time"

	"typemaster/internal/biz"

	"gorm.io/gorm"
)

// User is a GORM model for users table.
type User struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	Username     string    `gorm:"uniqueIndex;size:50;not null"`
	Email        string    `gorm:"uniqueIndex;size:100"`
	PasswordHash string    `gorm:"size:255;not null"`
	Role         string    `gorm:"size:20;default:user"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// userRepo implements biz.UserRepo.
type userRepo struct {
	data *Data
}

// NewUserRepo creates a new userRepo.
func NewUserRepo(data *Data) biz.UserRepo {
	return &userRepo{data: data}
}

// Create creates a new user.
func (r *userRepo) Create(ctx context.Context, user *biz.User) (*biz.User, error) {
	model := User{
		Username:     user.Username,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         user.Role,
	}
	if err := r.data.db.WithContext(ctx).Create(&model).Error; err != nil {
		return nil, err
	}
	user.ID = model.ID
	user.CreatedAt = model.CreatedAt
	user.UpdatedAt = model.UpdatedAt
	return user, nil
}

// GetByUsername returns a user by username.
func (r *userRepo) GetByUsername(ctx context.Context, username string) (*biz.User, error) {
	var model User
	if err := r.data.db.WithContext(ctx).Where("username = ?", username).First(&model).Error; err != nil {
		return nil, err
	}
	return modelToBizUser(&model), nil
}

// GetByID returns a user by ID.
func (r *userRepo) GetByID(ctx context.Context, id int64) (*biz.User, error) {
	var model User
	if err := r.data.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, err
	}
	return modelToBizUser(&model), nil
}

// UpdatePasswordHash updates the password hash of a user.
func (r *userRepo) UpdatePasswordHash(ctx context.Context, userID int64, hash string) error {
	return r.data.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("password_hash", hash).Error
}

func modelToBizUser(m *User) *biz.User {
	return &biz.User{
		ID:           m.ID,
		Username:     m.Username,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		Role:         m.Role,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

// Ensure userRepo implements biz.UserRepo.
var _ biz.UserRepo = (*userRepo)(nil)

// Ensure gorm is imported (used in type definition).
var _ = gorm.ErrRecordNotFound

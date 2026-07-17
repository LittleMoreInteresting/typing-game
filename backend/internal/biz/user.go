package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"golang.org/x/crypto/bcrypt"
)

// User is a user entity.
type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// UserRepo is a user repo interface.
type UserRepo interface {
	Create(ctx context.Context, user *User) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	UpdatePasswordHash(ctx context.Context, userID int64, hash string) error
}

// JWTConfig holds JWT configuration.
type JWTConfig struct {
	Secret      string
	ExpireHours int
}

// UserUsecase is a user usecase.
type UserUsecase struct {
	repo   UserRepo
	jwtCfg *JWTConfig
	log    *log.Helper
}

// NewUserUsecase creates a new UserUsecase.
func NewUserUsecase(repo UserRepo, jwtCfg *JWTConfig, logger log.Logger) *UserUsecase {
	return &UserUsecase{
		repo:   repo,
		jwtCfg: jwtCfg,
		log:    log.NewHelper(logger),
	}
}

// Register registers a new user.
func (uc *UserUsecase) Register(ctx context.Context, username, email, password string) (*User, string, error) {
	// Check if username already exists
	existing, err := uc.repo.GetByUsername(ctx, username)
	if err == nil && existing != nil {
		return nil, "", ErrUserAlreadyExists
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user := &User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user",
	}

	created, err := uc.repo.Create(ctx, user)
	if err != nil {
		return nil, "", err
	}

	// Generate JWT token
	token, err := GenerateToken(created.ID, created.Username, created.Role, uc.jwtCfg.Secret, uc.jwtCfg.ExpireHours)
	if err != nil {
		return nil, "", err
	}

	return created, token, nil
}

// Login authenticates a user and returns a token.
func (uc *UserUsecase) Login(ctx context.Context, username, password string) (*User, string, error) {
	user, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidPassword
	}

	token, err := GenerateToken(user.ID, user.Username, user.Role, uc.jwtCfg.Secret, uc.jwtCfg.ExpireHours)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// GetProfile returns user info by ID.
func (uc *UserUsecase) GetProfile(ctx context.Context, userID int64) (*User, error) {
	return uc.repo.GetByID(ctx, userID)
}

// ResetPassword sets a new password for the given username. Used at startup
// to rotate the seeded admin password via the ADMIN_PASSWORD env var.
func (uc *UserUsecase) ResetPassword(ctx context.Context, username, newPassword string) error {
	user, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return uc.repo.UpdatePasswordHash(ctx, user.ID, string(hash))
}

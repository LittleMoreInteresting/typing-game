package biz

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// --- Mock UserRepo ---

type mockUserRepo struct {
	users map[int64]*User
	next  int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[int64]*User), next: 1}
}

func (r *mockUserRepo) Create(ctx context.Context, user *User) (*User, error) {
	user.ID = r.next
	r.next++
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	r.users[user.ID] = user
	return user, nil
}

func (r *mockUserRepo) GetByUsername(ctx context.Context, username string) (*User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *mockUserRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (r *mockUserRepo) UpdatePasswordHash(ctx context.Context, userID int64, hash string) error {
	u, ok := r.users[userID]
	if !ok {
		return ErrUserNotFound
	}
	u.PasswordHash = hash
	return nil
}

// --- Tests ---

func TestRegister(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &JWTConfig{Secret: "test-secret", ExpireHours: 1}, newTestLogger())

	user, token, err := uc.Register(context.Background(), "testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", user.Username)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
	if user.PasswordHash == "password123" {
		t.Error("password should be hashed")
	}
}

func TestRegisterDuplicate(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &JWTConfig{Secret: "test-secret", ExpireHours: 1}, newTestLogger())

	_, _, err := uc.Register(context.Background(), "testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("first register should succeed, got %v", err)
	}

	_, _, err = uc.Register(context.Background(), "testuser", "another@example.com", "password456")
	if err != ErrUserAlreadyExists {
		t.Errorf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestLoginSuccess(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &JWTConfig{Secret: "test-secret", ExpireHours: 1}, newTestLogger())

	_, _, _ = uc.Register(context.Background(), "testuser", "test@example.com", "password123")

	user, token, err := uc.Login(context.Background(), "testuser", "password123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", user.Username)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &JWTConfig{Secret: "test-secret", ExpireHours: 1}, newTestLogger())

	_, _, _ = uc.Register(context.Background(), "testuser", "test@example.com", "password123")

	_, _, err := uc.Login(context.Background(), "testuser", "wrongpassword")
	if err != ErrInvalidPassword {
		t.Errorf("expected ErrInvalidPassword, got %v", err)
	}
}

func TestLoginUserNotFound(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &JWTConfig{Secret: "test-secret", ExpireHours: 1}, newTestLogger())

	_, _, err := uc.Login(context.Background(), "nonexistent", "password")
	if err != ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestGetProfile(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &JWTConfig{Secret: "test-secret", ExpireHours: 1}, newTestLogger())

	created, _, _ := uc.Register(context.Background(), "testuser", "test@example.com", "password123")

	user, err := uc.GetProfile(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", user.Username)
	}
	if user.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", user.Email)
	}
}

func TestGenerateAndParseToken(t *testing.T) {
	secret := "my-secret-key"
	token, err := GenerateToken(42, "alice", "admin", secret, 24)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	claims, err := ParseToken(token, secret)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if claims.UserID != 42 {
		t.Errorf("expected UserID 42, got %d", claims.UserID)
	}
	if claims.Username != "alice" {
		t.Errorf("expected Username 'alice', got '%s'", claims.Username)
	}
	if claims.Role != "admin" {
		t.Errorf("expected Role 'admin', got '%s'", claims.Role)
	}
}

func TestParseInvalidToken(t *testing.T) {
	_, err := ParseToken("invalid-token", "secret")
	if err != ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

func TestParseWrongSecret(t *testing.T) {
	token, _ := GenerateToken(1, "user", "user", "secret1", 24)
	_, err := ParseToken(token, "secret2")
	if err != ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

// newTestLogger creates a no-op logger for tests.
func newTestLogger() log.Logger {
	return log.NewStdLogger(io.Discard)
}

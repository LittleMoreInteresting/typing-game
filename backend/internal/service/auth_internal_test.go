package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	mw "typemaster/internal/pkg/middleware"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ctxWithUser(userID int64, role string) context.Context {
	ctx := context.Background()
	ctx = context.WithValue(ctx, mw.UserInfoKey{}, userID)
	ctx = context.WithValue(ctx, mw.RoleInfoKey{}, role)
	return ctx
}

func TestRequireAdmin(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
		want codes.Code
	}{
		{"no values in context", context.Background(), codes.PermissionDenied},
		{"empty role", ctxWithUser(1, ""), codes.PermissionDenied},
		{"regular user", ctxWithUser(1, "user"), codes.PermissionDenied},
		{"admin", ctxWithUser(1, "admin"), codes.OK},
		{"admin case-insensitive", ctxWithUser(1, "Admin"), codes.OK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := requireAdmin(tc.ctx)
			if tc.want == codes.OK {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if status.Code(err) != tc.want {
				t.Fatalf("expected code %v, got %v", tc.want, status.Code(err))
			}
		})
	}
}

func TestGetUserIDFromContext(t *testing.T) {
	t.Run("missing value", func(t *testing.T) {
		if _, err := GetUserIDFromContext(context.Background()); err == nil {
			t.Fatal("expected error")
		} else if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("expected Unauthenticated, got %v", status.Code(err))
		}
	})

	t.Run("int64 value", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), mw.UserInfoKey{}, int64(42))
		id, err := GetUserIDFromContext(ctx)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if id != 42 {
			t.Fatalf("expected 42, got %d", id)
		}
	})

	t.Run("unexpected type", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), mw.UserInfoKey{}, struct{}{})
		if _, err := GetUserIDFromContext(ctx); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestErrInternalDoesNotLeakDetails(t *testing.T) {
	sensitive := errors.New("pq: duplicate key value violates unique constraint \"users_username_key\"")
	err := ErrInternal(sensitive)
	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected a status error")
	}
	if st.Code() != codes.Internal {
		t.Fatalf("expected Internal, got %v", st.Code())
	}
	if strings.Contains(st.Message(), "pq:") || strings.Contains(st.Message(), "constraint") {
		t.Fatalf("internal details leaked to client: %q", st.Message())
	}
}

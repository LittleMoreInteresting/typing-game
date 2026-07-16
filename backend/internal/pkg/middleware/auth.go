package middleware

import (
	"context"
	"strings"

	"typemaster/internal/biz"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
)

// UserInfoKey is the context key for user ID.
type UserInfoKey struct{}

// RoleInfoKey is the context key for user role.
type RoleInfoKey struct{}

// JWTAuth returns a JWT auth middleware.
func JWTAuth(secret string) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			if tr, ok := transport.FromServerContext(ctx); ok {
				if ht, ok := tr.(kratoshttp.Transporter); ok {
					authHeader := ht.Request().Header.Get("Authorization")
					if authHeader != "" {
						token := strings.TrimPrefix(authHeader, "Bearer ")
						if token != authHeader {
							claims, err := biz.ParseToken(token, secret)
							if err == nil && claims != nil {
								ctx = context.WithValue(ctx, UserInfoKey{}, claims.UserID)
								ctx = context.WithValue(ctx, RoleInfoKey{}, claims.Role)
							}
						}
					}
				}
			}
			return handler(ctx, req)
		}
	}
}

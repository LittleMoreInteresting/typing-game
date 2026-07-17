package service

import (
	stdlog "log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Error helpers for consistent error responses.

func ErrBadRequest(msg string) error {
	return status.Error(codes.InvalidArgument, msg)
}

func ErrUnauthorized() error {
	return status.Error(codes.Unauthenticated, "unauthorized")
}

func ErrForbidden(msg string) error {
	return status.Error(codes.PermissionDenied, msg)
}

func ErrNotFound(msg string) error {
	return status.Error(codes.NotFound, msg)
}

// ErrInternal logs the original error server-side and returns a generic
// message so internal details (SQL errors, constraint names, etc.) are
// never leaked to clients.
func ErrInternal(err error) error {
	stdlog.Printf("internal error: %v", err)
	return status.Error(codes.Internal, "internal server error")
}

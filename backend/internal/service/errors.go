package service

import (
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

func ErrInternal(err error) error {
	return status.Error(codes.Internal, err.Error())
}

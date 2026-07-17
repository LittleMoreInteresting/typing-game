package service

import (
	"context"
	"strconv"

	pb "typemaster/api/typemaster/v1"
	"typemaster/internal/biz"
	mw "typemaster/internal/pkg/middleware"

	"github.com/go-kratos/kratos/v2/log"
)

// AuthService implements the auth service.
type AuthService struct {
	pb.UnimplementedAuthServiceServer
	uc  *biz.UserUsecase
	log *log.Helper
}

// NewAuthService creates a new AuthService.
func NewAuthService(uc *biz.UserUsecase, logger log.Logger) *AuthService {
	return &AuthService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

// Register handles user registration.
func (s *AuthService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterReply, error) {
	user, token, err := s.uc.Register(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		if err == biz.ErrUserAlreadyExists {
			return nil, ErrBadRequest("user already exists")
		}
		return nil, ErrInternal(err)
	}
	return &pb.RegisterReply{
		Id:       user.ID,
		Username: user.Username,
		Token:    token,
	}, nil
}

// Login handles user login.
func (s *AuthService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginReply, error) {
	user, token, err := s.uc.Login(ctx, req.Username, req.Password)
	if err != nil {
		if err == biz.ErrUserNotFound || err == biz.ErrInvalidPassword {
			return nil, ErrBadRequest("invalid username or password")
		}
		return nil, ErrInternal(err)
	}
	return &pb.LoginReply{
		Token:    token,
		Id:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

// GetProfile returns the current user's profile.
func (s *AuthService) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.GetProfileReply, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, ErrUnauthorized()
	}

	user, err := s.uc.GetProfile(ctx, userID)
	if err != nil {
		return nil, ErrInternal(err)
	}
	return &pb.GetProfileReply{
		Id:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}, nil
}

// GetUserIDFromContext extracts the user ID from context.
func GetUserIDFromContext(ctx context.Context) (int64, error) {
	v := ctx.Value(mw.UserInfoKey{})
	if v == nil {
		return 0, ErrUnauthorized()
	}
	switch val := v.(type) {
	case int64:
		return val, nil
	case string:
		return strconv.ParseInt(val, 10, 64)
	}
	return 0, ErrUnauthorized()
}

package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// Score is a score entity.
type Score struct {
	ID           int64
	UserID       int64
	TextID       int64
	WPM          int32
	Accuracy     float64
	DurationMs   int32
	ErrorCount   int32
	CharCount    int32
	CorrectCount int32
	Difficulty   string
	CreatedAt    time.Time
	Username     string
}

// ScoreRepo is a score repo interface.
type ScoreRepo interface {
	Submit(ctx context.Context, score *Score) (*Score, error)
	GetHistory(ctx context.Context, userID int64, page, pageSize int) ([]*Score, int64, error)
	GetLeaderboard(ctx context.Context, difficulty string, limit int) ([]*Score, error)
}

// ScoreUsecase is a score usecase.
type ScoreUsecase struct {
	repo ScoreRepo
	log  *log.Helper
}

// NewScoreUsecase creates a new ScoreUsecase.
func NewScoreUsecase(repo ScoreRepo, logger log.Logger) *ScoreUsecase {
	return &ScoreUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// Submit submits a score.
func (uc *ScoreUsecase) Submit(ctx context.Context, score *Score) (*Score, error) {
	return uc.repo.Submit(ctx, score)
}

// GetHistory returns score history for a user.
func (uc *ScoreUsecase) GetHistory(ctx context.Context, userID int64, page, pageSize int) ([]*Score, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.GetHistory(ctx, userID, page, pageSize)
}

// GetLeaderboard returns the leaderboard.
func (uc *ScoreUsecase) GetLeaderboard(ctx context.Context, difficulty string, limit int) ([]*Score, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return uc.repo.GetLeaderboard(ctx, difficulty, limit)
}

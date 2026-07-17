package biz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// ErrInvalidScore is returned when submitted score data fails validation.
var ErrInvalidScore = errors.New("invalid score data")

const (
	// maxWPM is far above the sustained world record (~216 wpm); anything
	// higher is necessarily fabricated.
	maxWPM = 400
	// minDurationMs rejects degenerate submissions (e.g. duration_ms=1).
	minDurationMs = 1000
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
	repo     ScoreRepo
	textRepo TextRepo
	log      *log.Helper
}

// NewScoreUsecase creates a new ScoreUsecase.
func NewScoreUsecase(repo ScoreRepo, textRepo TextRepo, logger log.Logger) *ScoreUsecase {
	return &ScoreUsecase{
		repo:     repo,
		textRepo: textRepo,
		log:      log.NewHelper(logger),
	}
}

// Submit validates and submits a score.
func (uc *ScoreUsecase) Submit(ctx context.Context, score *Score) (*Score, error) {
	if err := uc.validateScore(ctx, score); err != nil {
		return nil, err
	}
	return uc.repo.Submit(ctx, score)
}

// validateScore sanity-checks client-reported stats and derives the fields
// the client cannot be trusted with (difficulty comes from the text itself).
func (uc *ScoreUsecase) validateScore(ctx context.Context, s *Score) error {
	if s.WPM <= 0 || s.WPM > maxWPM {
		return fmt.Errorf("%w: wpm %d out of range (0, %d]", ErrInvalidScore, s.WPM, maxWPM)
	}
	if s.Accuracy < 0 || s.Accuracy > 100 {
		return fmt.Errorf("%w: accuracy %.2f out of range [0, 100]", ErrInvalidScore, s.Accuracy)
	}
	if s.CharCount <= 0 {
		return fmt.Errorf("%w: char_count must be positive", ErrInvalidScore)
	}
	if s.CorrectCount < 0 || s.CorrectCount > s.CharCount {
		return fmt.Errorf("%w: correct_count %d inconsistent with char_count %d", ErrInvalidScore, s.CorrectCount, s.CharCount)
	}
	if s.ErrorCount < 0 {
		return fmt.Errorf("%w: error_count must not be negative", ErrInvalidScore)
	}
	if s.DurationMs < minDurationMs {
		return fmt.Errorf("%w: duration_ms must be >= %d", ErrInvalidScore, minDurationMs)
	}
	// Cross-check reported WPM against the value implied by correct chars and
	// duration. Tolerance absorbs client-side rounding and timing differences.
	impliedWPM := (float64(s.CorrectCount) / 5.0) / (float64(s.DurationMs) / 60000.0)
	if impliedWPM > maxWPM || float64(s.WPM) > impliedWPM*1.2+5 {
		return fmt.Errorf("%w: wpm %d inconsistent with correct_count %d over %d ms",
			ErrInvalidScore, s.WPM, s.CorrectCount, s.DurationMs)
	}
	// The text must exist; difficulty is taken from the text, not the client.
	text, err := uc.textRepo.GetByID(ctx, s.TextID)
	if err != nil {
		return ErrTextNotFound
	}
	s.Difficulty = text.Difficulty
	return nil
}

// GetHistory returns score history for a user.
func (uc *ScoreUsecase) GetHistory(ctx context.Context, userID int64, page, pageSize int) ([]*Score, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100 // clamp, don't reset to the default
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

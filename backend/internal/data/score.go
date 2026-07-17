package data

import (
	"context"
	"time"

	"typemaster/internal/biz"

	"gorm.io/gorm"
)

// Score is a GORM model for scores table.
type Score struct {
	ID           int64   `gorm:"primaryKey;autoIncrement"`
	UserID       int64   `gorm:"index;not null"`
	TextID       int64   `gorm:"index;not null"`
	WPM          int32   `gorm:"not null"`
	Accuracy     float64 `gorm:"type:numeric(5,2);not null"`
	DurationMs   int32   `gorm:"not null"`
	ErrorCount   int32   `gorm:"not null"`
	CharCount    int32   `gorm:"not null"`
	CorrectCount int32   `gorm:"not null"`
	Difficulty   string  `gorm:"size:20;not null;index"`
	CreatedAt    time.Time
}

// ScoreWithUsername is used for leaderboard queries.
type ScoreWithUsername struct {
	Score
	Username string `gorm:"column:username"`
}

// scoreRepo implements biz.ScoreRepo.
type scoreRepo struct {
	data *Data
}

// NewScoreRepo creates a new scoreRepo.
func NewScoreRepo(data *Data) biz.ScoreRepo {
	return &scoreRepo{data: data}
}

// Submit creates a new score record.
func (r *scoreRepo) Submit(ctx context.Context, score *biz.Score) (*biz.Score, error) {
	model := Score{
		UserID:       score.UserID,
		TextID:       score.TextID,
		WPM:          score.WPM,
		Accuracy:     score.Accuracy,
		DurationMs:   score.DurationMs,
		ErrorCount:   score.ErrorCount,
		CharCount:    score.CharCount,
		CorrectCount: score.CorrectCount,
		Difficulty:   score.Difficulty,
	}
	if err := r.data.db.WithContext(ctx).Create(&model).Error; err != nil {
		return nil, err
	}
	score.ID = model.ID
	score.CreatedAt = model.CreatedAt
	return score, nil
}

// GetHistory returns paginated score history for a user.
func (r *scoreRepo) GetHistory(ctx context.Context, userID int64, page, pageSize int) ([]*biz.Score, int64, error) {
	var models []Score
	var total int64

	query := r.data.db.WithContext(ctx).Model(&Score{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	scores := make([]*biz.Score, 0, len(models))
	for _, m := range models {
		scores = append(scores, modelToBizScore(&m, ""))
	}
	return scores, total, nil
}

// GetLeaderboard returns top scores by WPM.
func (r *scoreRepo) GetLeaderboard(ctx context.Context, difficulty string, limit int) ([]*biz.Score, error) {
	var results []ScoreWithUsername

	// Best score per user within the given difficulty, then ranked globally.
	// DISTINCT ON keeps exactly one row per user (no duplicates on tied WPM),
	// and the difficulty filter applies to the rows actually returned.
	if err := r.data.db.WithContext(ctx).
		Raw(`
			SELECT * FROM (
				SELECT DISTINCT ON (s.user_id) s.*, u.username AS username
				FROM scores s
				INNER JOIN users u ON u.id = s.user_id
				WHERE s.difficulty = ?
				ORDER BY s.user_id, s.wpm DESC, s.id ASC
			) best
			ORDER BY wpm DESC
			LIMIT ?
		`, difficulty, limit).
		Scan(&results).Error; err != nil {
		return nil, err
	}

	scores := make([]*biz.Score, 0, len(results))
	for _, r := range results {
		scores = append(scores, modelToBizScore(&r.Score, r.Username))
	}
	return scores, nil
}

func modelToBizScore(m *Score, username string) *biz.Score {
	return &biz.Score{
		ID:           m.ID,
		UserID:       m.UserID,
		TextID:       m.TextID,
		WPM:          m.WPM,
		Accuracy:     m.Accuracy,
		DurationMs:   m.DurationMs,
		ErrorCount:   m.ErrorCount,
		CharCount:    m.CharCount,
		CorrectCount: m.CorrectCount,
		Difficulty:   m.Difficulty,
		CreatedAt:    m.CreatedAt,
		Username:     username,
	}
}

// Ensure scoreRepo implements biz.ScoreRepo.
var _ biz.ScoreRepo = (*scoreRepo)(nil)

// Ensure gorm is imported.
var _ = gorm.ErrRecordNotFound

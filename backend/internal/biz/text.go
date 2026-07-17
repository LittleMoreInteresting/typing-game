package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// Text is a text entity.
type Text struct {
	ID         int64
	Content    string
	Difficulty string
	Tags       []string
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TextRepo is a text repo interface.
type TextRepo interface {
	List(ctx context.Context, difficulty, tag string, page, pageSize int) ([]*Text, int64, error)
	GetByID(ctx context.Context, id int64) (*Text, error)
	Create(ctx context.Context, text *Text) (*Text, error)
	Update(ctx context.Context, text *Text) (*Text, error)
	Delete(ctx context.Context, id int64) error
	GetDaily(ctx context.Context, difficulty string, date time.Time) (*Text, error)
	GetRandom(ctx context.Context, difficulty string) (*Text, error)
}

// TextUsecase is a text usecase.
type TextUsecase struct {
	repo TextRepo
	log  *log.Helper
}

// NewTextUsecase creates a new TextUsecase.
func NewTextUsecase(repo TextRepo, logger log.Logger) *TextUsecase {
	return &TextUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

// List returns a list of texts.
func (uc *TextUsecase) List(ctx context.Context, difficulty, tag string, page, pageSize int) ([]*Text, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100 // clamp, don't reset to the default
	}
	return uc.repo.List(ctx, difficulty, tag, page, pageSize)
}

// Get returns a text by ID.
func (uc *TextUsecase) Get(ctx context.Context, id int64) (*Text, error) {
	return uc.repo.GetByID(ctx, id)
}

// Create creates a new text.
func (uc *TextUsecase) Create(ctx context.Context, content, difficulty string, tags []string) (*Text, error) {
	text := &Text{
		Content:    content,
		Difficulty: difficulty,
		Tags:       tags,
		IsActive:   true,
	}
	return uc.repo.Create(ctx, text)
}

// Update updates a text.
func (uc *TextUsecase) Update(ctx context.Context, text *Text) (*Text, error) {
	return uc.repo.Update(ctx, text)
}

// Delete deletes a text.
func (uc *TextUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}

// GetDaily returns the daily recommended text.
func (uc *TextUsecase) GetDaily(ctx context.Context, difficulty string) (*Text, error) {
	return uc.repo.GetDaily(ctx, difficulty, time.Now())
}

// GetRandom returns a random text.
func (uc *TextUsecase) GetRandom(ctx context.Context, difficulty string) (*Text, error) {
	return uc.repo.GetRandom(ctx, difficulty)
}

package data

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"typemaster/internal/biz"

	"gorm.io/gorm"
)

// Text is a GORM model for texts table.
type Text struct {
	ID         int64     `gorm:"primaryKey;autoIncrement"`
	Content    string    `gorm:"type:text;not null"`
	Difficulty string    `gorm:"size:20;not null;index"`
	Tags       StringArray `gorm:"type:text[]"`
	IsActive   bool      `gorm:"default:true;index"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// StringArray is a custom type for PostgreSQL text[].
type StringArray []string

// Scan implements sql.Scanner for StringArray.
func (a *StringArray) Scan(value any) error {
	if value == nil {
		*a = nil
		return nil
	}
	var s string
	switch v := value.(type) {
	case []byte:
		s = string(v)
	case string:
		s = v
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}
	parsed, err := parsePGArray(s)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

// Value implements driver.Valuer for StringArray.
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, s := range a {
		if i > 0 {
			b.WriteByte(',')
		}
		// Quote and escape each element per PostgreSQL array literal rules.
		b.WriteByte('"')
		for j := 0; j < len(s); j++ {
			if s[j] == '"' || s[j] == '\\' {
				b.WriteByte('\\')
			}
			b.WriteByte(s[j])
		}
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String(), nil
}

// parsePGArray parses a PostgreSQL array literal such as {a,"b,c","d\"e"}.
func parsePGArray(s string) ([]string, error) {
	if len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return nil, fmt.Errorf("invalid array literal: %q", s)
	}
	s = s[1 : len(s)-1]
	if s == "" {
		return []string{}, nil
	}
	var result []string
	var current strings.Builder
	inQuotes := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && inQuotes && i+1 < len(s):
			// Escaped character inside a quoted element.
			current.WriteByte(s[i+1])
			i++
		case c == '"':
			inQuotes = !inQuotes
		case c == ',' && !inQuotes:
			result = append(result, current.String())
			current.Reset()
		default:
			current.WriteByte(c)
		}
	}
	if inQuotes {
		return nil, fmt.Errorf("unterminated quoted value in array literal: %q", s)
	}
	result = append(result, current.String())
	return result, nil
}

// textRepo implements biz.TextRepo.
type textRepo struct {
	data *Data
}

// NewTextRepo creates a new textRepo.
func NewTextRepo(data *Data) biz.TextRepo {
	return &textRepo{data: data}
}

// List returns a list of texts with optional filters.
func (r *textRepo) List(ctx context.Context, difficulty, tag string, page, pageSize int) ([]*biz.Text, int64, error) {
	var models []Text
	var total int64

	query := r.data.db.WithContext(ctx).Model(&Text{}).Where("is_active = ?", true)

	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}
	if tag != "" {
		// Column is `tags`; use ANY() with a parameter instead of building an
		// array literal, which breaks on tags containing quotes or commas.
		query = query.Where("? = ANY(tags)", tag)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	texts := make([]*biz.Text, 0, len(models))
	for _, m := range models {
		texts = append(texts, modelToBizText(&m))
	}
	return texts, total, nil
}

// GetByID returns a text by ID.
func (r *textRepo) GetByID(ctx context.Context, id int64) (*biz.Text, error) {
	var model Text
	if err := r.data.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, err
	}
	return modelToBizText(&model), nil
}

// Create creates a new text.
func (r *textRepo) Create(ctx context.Context, text *biz.Text) (*biz.Text, error) {
	model := Text{
		Content:    text.Content,
		Difficulty: text.Difficulty,
		Tags:       StringArray(text.Tags),
		IsActive:   true,
	}
	if err := r.data.db.WithContext(ctx).Create(&model).Error; err != nil {
		return nil, err
	}
	return modelToBizText(&model), nil
}

// Update updates a text. Returns biz.ErrTextNotFound when the ID does not
// exist (never upserts), and preserves the original CreatedAt.
func (r *textRepo) Update(ctx context.Context, text *biz.Text) (*biz.Text, error) {
	var model Text
	if err := r.data.db.WithContext(ctx).First(&model, text.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, biz.ErrTextNotFound
		}
		return nil, err
	}
	model.Content = text.Content
	model.Difficulty = text.Difficulty
	model.Tags = StringArray(text.Tags)
	model.IsActive = text.IsActive
	if err := r.data.db.WithContext(ctx).Save(&model).Error; err != nil {
		return nil, err
	}
	return modelToBizText(&model), nil
}

// Delete soft-deletes a text by setting is_active to false.
func (r *textRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.WithContext(ctx).Model(&Text{}).Where("id = ?", id).Update("is_active", false).Error
}

// GetDaily returns the daily recommended text based on a deterministic algorithm.
func (r *textRepo) GetDaily(ctx context.Context, difficulty string, date time.Time) (*biz.Text, error) {
	query := r.data.db.WithContext(ctx).Model(&Text{}).Where("is_active = ?", true)
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	// Deterministic pick by calendar day. Days-since-epoch includes the year,
	// so recommendations do not repeat annually like a day-of-year index would.
	days := date.UTC().Truncate(24*time.Hour).Unix() / 86400
	offset := int(days % count)

	var model Text
	if err := query.Order("id").Offset(offset).Limit(1).Find(&model).Error; err != nil {
		return nil, err
	}
	return modelToBizText(&model), nil
}

// GetRandom returns a random active text, optionally filtered by difficulty.
// Uses COUNT + random OFFSET instead of ORDER BY RANDOM() (which sorts the
// whole table on every call).
func (r *textRepo) GetRandom(ctx context.Context, difficulty string) (*biz.Text, error) {
	query := r.data.db.WithContext(ctx).Model(&Text{}).Where("is_active = ?", true)
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var model Text
	if err := query.Order("id").Offset(rand.IntN(int(count))).Limit(1).Find(&model).Error; err != nil {
		return nil, err
	}
	return modelToBizText(&model), nil
}

func modelToBizText(m *Text) *biz.Text {
	tags := []string(m.Tags)
	if tags == nil {
		tags = []string{}
	}
	return &biz.Text{
		ID:         m.ID,
		Content:    m.Content,
		Difficulty: m.Difficulty,
		Tags:       tags,
		IsActive:   m.IsActive,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

// Ensure textRepo implements biz.TextRepo.
var _ biz.TextRepo = (*textRepo)(nil)

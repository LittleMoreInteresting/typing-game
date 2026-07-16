package data

import (
	"context"
	"fmt"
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
	switch v := value.(type) {
	case []byte:
		// PostgreSQL array format: {tag1,tag2}
		s := string(v)
		if len(s) >= 2 && s[0] == '{' && s[len(s)-1] == '}' {
			s = s[1 : len(s)-1]
			if s == "" {
				*a = []string{}
			} else {
				// Simple split by comma - doesn't handle commas in values
				var result []string
				current := ""
				for i := 0; i < len(s); i++ {
					if s[i] == ',' {
						result = append(result, current)
						current = ""
					} else {
						current += string(s[i])
					}
				}
				result = append(result, current)
				*a = result
			}
		}
		return nil
	case string:
		s := v
		if len(s) >= 2 && s[0] == '{' && s[len(s)-1] == '}' {
			s = s[1 : len(s)-1]
			if s == "" {
				*a = []string{}
			} else {
				var result []string
				current := ""
				for i := 0; i < len(s); i++ {
					if s[i] == ',' {
						result = append(result, current)
						current = ""
					} else {
						current += string(s[i])
					}
				}
				result = append(result, current)
				*a = result
			}
		}
		return nil
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}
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
		query = query.Where("tag @> ?", fmt.Sprintf("{%s}", tag))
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

// Update updates a text.
func (r *textRepo) Update(ctx context.Context, text *biz.Text) (*biz.Text, error) {
	model := Text{
		ID:         text.ID,
		Content:    text.Content,
		Difficulty: text.Difficulty,
		Tags:       StringArray(text.Tags),
		IsActive:   text.IsActive,
	}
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
	var models []Text
	query := r.data.db.WithContext(ctx).Where("is_active = ?", true)
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	// Deterministic selection based on date
	dayOfYear := date.YearDay()
	selected := models[dayOfYear%len(models)]
	return modelToBizText(&selected), nil
}

// GetRandom returns a random active text, optionally filtered by difficulty.
func (r *textRepo) GetRandom(ctx context.Context, difficulty string) (*biz.Text, error) {
	var model Text
	query := r.data.db.WithContext(ctx).Where("is_active = ?", true)
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}
	if err := query.Order("RANDOM()").First(&model).Error; err != nil {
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

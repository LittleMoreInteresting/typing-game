package biz

import (
	"context"
	"testing"
	"time"
)

// --- Mock TextRepo ---

type mockTextRepo struct {
	texts map[int64]*Text
	next  int64
}

func newMockTextRepo() *mockTextRepo {
	return &mockTextRepo{texts: make(map[int64]*Text), next: 1}
}

func (r *mockTextRepo) List(ctx context.Context, difficulty, tag string, page, pageSize int) ([]*Text, int64, error) {
	var result []*Text
	for _, t := range r.texts {
		if !t.IsActive {
			continue
		}
		if difficulty != "" && t.Difficulty != difficulty {
			continue
		}
		result = append(result, t)
	}
	total := int64(len(result))
	offset := (page - 1) * pageSize
	if offset >= len(result) {
		return []*Text{}, total, nil
	}
	end := offset + pageSize
	if end > len(result) {
		end = len(result)
	}
	return result[offset:end], total, nil
}

func (r *mockTextRepo) GetByID(ctx context.Context, id int64) (*Text, error) {
	t, ok := r.texts[id]
	if !ok {
		return nil, ErrTextNotFound
	}
	return t, nil
}

func (r *mockTextRepo) Create(ctx context.Context, text *Text) (*Text, error) {
	text.ID = r.next
	r.next++
	text.CreatedAt = time.Now()
	text.UpdatedAt = time.Now()
	r.texts[text.ID] = text
	return text, nil
}

func (r *mockTextRepo) Update(ctx context.Context, text *Text) (*Text, error) {
	if _, ok := r.texts[text.ID]; !ok {
		return nil, ErrTextNotFound
	}
	r.texts[text.ID] = text
	text.UpdatedAt = time.Now()
	return text, nil
}

func (r *mockTextRepo) Delete(ctx context.Context, id int64) error {
	if t, ok := r.texts[id]; ok {
		t.IsActive = false
	}
	return nil
}

func (r *mockTextRepo) GetDaily(ctx context.Context, difficulty string, date time.Time) (*Text, error) {
	for _, t := range r.texts {
		if t.IsActive && (difficulty == "" || t.Difficulty == difficulty) {
			return t, nil
		}
	}
	return nil, ErrTextNotFound
}

func (r *mockTextRepo) GetRandom(ctx context.Context, difficulty string) (*Text, error) {
	for _, t := range r.texts {
		if t.IsActive && (difficulty == "" || t.Difficulty == difficulty) {
			return t, nil
		}
	}
	return nil, ErrTextNotFound
}

// --- Tests ---

func TestTextCreate(t *testing.T) {
	repo := newMockTextRepo()
	uc := NewTextUsecase(repo, newTestLogger())

	text, err := uc.Create(context.Background(), "Hello world", "easy", []string{"greeting"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if text.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if text.Content != "Hello world" {
		t.Errorf("expected 'Hello world', got '%s'", text.Content)
	}
	if text.Difficulty != "easy" {
		t.Errorf("expected 'easy', got '%s'", text.Difficulty)
	}
	if !text.IsActive {
		t.Error("expected IsActive to be true")
	}
}

func TestTextGet(t *testing.T) {
	repo := newMockTextRepo()
	uc := NewTextUsecase(repo, newTestLogger())

	created, _ := uc.Create(context.Background(), "Test content", "medium", []string{"test"})

	text, err := uc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if text.Content != "Test content" {
		t.Errorf("expected 'Test content', got '%s'", text.Content)
	}
}

func TestTextList(t *testing.T) {
	repo := newMockTextRepo()
	uc := NewTextUsecase(repo, newTestLogger())

	_ = mustCreateText(uc, "Easy 1", "easy")
	_ = mustCreateText(uc, "Easy 2", "easy")
	_ = mustCreateText(uc, "Medium 1", "medium")

	texts, total, err := uc.List(context.Background(), "easy", "", 1, 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if total != 2 {
		t.Errorf("expected total 2, got %d", total)
	}
	if len(texts) != 2 {
		t.Errorf("expected 2 texts, got %d", len(texts))
	}

	texts2, total2, _ := uc.List(context.Background(), "", "", 1, 10)
	if total2 != 3 {
		t.Errorf("expected total 3, got %d", total2)
	}
	if len(texts2) != 3 {
		t.Errorf("expected 3 texts, got %d", len(texts2))
	}
}

func TestTextUpdate(t *testing.T) {
	repo := newMockTextRepo()
	uc := NewTextUsecase(repo, newTestLogger())

	created, _ := uc.Create(context.Background(), "Original", "easy", []string{})

	created.Content = "Updated"
	updated, err := uc.Update(context.Background(), created)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Content != "Updated" {
		t.Errorf("expected 'Updated', got '%s'", updated.Content)
	}
}

func TestTextDelete(t *testing.T) {
	repo := newMockTextRepo()
	uc := NewTextUsecase(repo, newTestLogger())

	created, _ := uc.Create(context.Background(), "To delete", "easy", []string{})

	err := uc.Delete(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	text, _ := uc.Get(context.Background(), created.ID)
	if text.IsActive {
		t.Error("expected IsActive to be false after delete")
	}
}

func TestTextGetDaily(t *testing.T) {
	repo := newMockTextRepo()
	uc := NewTextUsecase(repo, newTestLogger())

	_ = mustCreateText(uc, "Daily easy", "easy")
	_ = mustCreateText(uc, "Daily medium", "medium")

	text, err := uc.GetDaily(context.Background(), "easy")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if text.Difficulty != "easy" {
		t.Errorf("expected difficulty 'easy', got '%s'", text.Difficulty)
	}
}

func mustCreateText(uc *TextUsecase, content, difficulty string) *Text {
	t, _ := uc.Create(context.Background(), content, difficulty, []string{})
	return t
}

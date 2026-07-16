package biz

import (
	"context"
	"testing"
	"time"
)

// --- Mock ScoreRepo ---

type mockScoreRepo struct {
	scores map[int64]*Score
	next   int64
}

func newMockScoreRepo() *mockScoreRepo {
	return &mockScoreRepo{scores: make(map[int64]*Score), next: 1}
}

func (r *mockScoreRepo) Submit(ctx context.Context, score *Score) (*Score, error) {
	score.ID = r.next
	r.next++
	score.CreatedAt = time.Now()
	r.scores[score.ID] = score
	return score, nil
}

func (r *mockScoreRepo) GetHistory(ctx context.Context, userID int64, page, pageSize int) ([]*Score, int64, error) {
	var result []*Score
	for _, s := range r.scores {
		if s.UserID == userID {
			result = append(result, s)
		}
	}
	total := int64(len(result))
	offset := (page - 1) * pageSize
	if offset >= len(result) {
		return []*Score{}, total, nil
	}
	end := offset + pageSize
	if end > len(result) {
		end = len(result)
	}
	return result[offset:end], total, nil
}

func (r *mockScoreRepo) GetLeaderboard(ctx context.Context, difficulty string, limit int) ([]*Score, error) {
	var result []*Score
	for _, s := range r.scores {
		if difficulty != "" && s.Difficulty != difficulty {
			continue
		}
		result = append(result, s)
	}
	// Sort by WPM descending (simple sort)
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].WPM > result[i].WPM {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	if limit > len(result) {
		limit = len(result)
	}
	return result[:limit], nil
}

// --- Tests ---

func TestScoreSubmit(t *testing.T) {
	repo := newMockScoreRepo()
	uc := NewScoreUsecase(repo, newTestLogger())

	score := &Score{
		UserID:       1,
		TextID:       1,
		WPM:          65,
		Accuracy:     95.5,
		DurationMs:   30000,
		ErrorCount:   3,
		CharCount:    150,
		CorrectCount: 147,
		Difficulty:   "medium",
	}

	created, err := uc.Submit(context.Background(), score)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if created.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if created.WPM != 65 {
		t.Errorf("expected WPM 65, got %d", created.WPM)
	}
}

func TestScoreGetHistory(t *testing.T) {
	repo := newMockScoreRepo()
	uc := NewScoreUsecase(repo, newTestLogger())

	for i := 0; i < 5; i++ {
		_, _ = uc.Submit(context.Background(), &Score{
			UserID:     1,
			WPM:        50 + int32(i*10),
			Difficulty: "easy",
		})
	}
	// Other user
	_, _ = uc.Submit(context.Background(), &Score{
		UserID:     2,
		WPM:        100,
		Difficulty: "easy",
	})

	scores, total, err := uc.GetHistory(context.Background(), 1, 1, 20)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if total != 5 {
		t.Errorf("expected total 5, got %d", total)
	}
	if len(scores) != 5 {
		t.Errorf("expected 5 scores, got %d", len(scores))
	}
}

func TestScoreGetHistoryPagination(t *testing.T) {
	repo := newMockScoreRepo()
	uc := NewScoreUsecase(repo, newTestLogger())

	for i := 0; i < 10; i++ {
		_, _ = uc.Submit(context.Background(), &Score{
			UserID:     1,
			WPM:        50 + int32(i*5),
			Difficulty: "easy",
		})
	}

	scores, total, _ := uc.GetHistory(context.Background(), 1, 1, 3)
	if total != 10 {
		t.Errorf("expected total 10, got %d", total)
	}
	if len(scores) != 3 {
		t.Errorf("expected 3 scores on page 1, got %d", len(scores))
	}

	scores2, _, _ := uc.GetHistory(context.Background(), 1, 2, 3)
	if len(scores2) != 3 {
		t.Errorf("expected 3 scores on page 2, got %d", len(scores2))
	}

	scores3, _, _ := uc.GetHistory(context.Background(), 1, 4, 3)
	if len(scores3) != 1 {
		t.Errorf("expected 1 score on page 4, got %d", len(scores3))
	}
}

func TestScoreGetLeaderboard(t *testing.T) {
	repo := newMockScoreRepo()
	uc := NewScoreUsecase(repo, newTestLogger())

	_, _ = uc.Submit(context.Background(), &Score{UserID: 1, WPM: 50, Accuracy: 90, Difficulty: "easy"})
	_, _ = uc.Submit(context.Background(), &Score{UserID: 2, WPM: 80, Accuracy: 95, Difficulty: "easy"})
	_, _ = uc.Submit(context.Background(), &Score{UserID: 3, WPM: 60, Accuracy: 88, Difficulty: "easy"})

	// User 2 has highest WPM (80), should be rank 1
	scores, err := uc.GetLeaderboard(context.Background(), "easy", 50)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(scores) != 3 {
		t.Fatalf("expected 3 scores, got %d", len(scores))
	}
	if scores[0].WPM != 80 {
		t.Errorf("expected top WPM 80, got %d", scores[0].WPM)
	}
}

func TestScoreGetLeaderboardFilterByDifficulty(t *testing.T) {
	repo := newMockScoreRepo()
	uc := NewScoreUsecase(repo, newTestLogger())

	_, _ = uc.Submit(context.Background(), &Score{UserID: 1, WPM: 50, Difficulty: "easy"})
	_, _ = uc.Submit(context.Background(), &Score{UserID: 2, WPM: 80, Difficulty: "hard"})
	_, _ = uc.Submit(context.Background(), &Score{UserID: 3, WPM: 60, Difficulty: "easy"})

	scores, err := uc.GetLeaderboard(context.Background(), "easy", 50)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(scores) != 2 {
		t.Fatalf("expected 2 easy scores, got %d", len(scores))
	}
	for _, s := range scores {
		if s.Difficulty != "easy" {
			t.Errorf("expected all easy, got %s", s.Difficulty)
		}
	}
}

func TestScoreDefaults(t *testing.T) {
	repo := newMockScoreRepo()
	uc := NewScoreUsecase(repo, newTestLogger())

	// Test default page/pageSize
	scores, _, err := uc.GetHistory(context.Background(), 1, 0, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if scores != nil && len(scores) > 0 {
		t.Error("expected empty result for non-existent user")
	}

	// Test default limit
	scores2, err := uc.GetLeaderboard(context.Background(), "", 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// Empty leaderboard should work
	_ = scores2
}

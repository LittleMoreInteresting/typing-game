package biz

import (
	"context"
	"errors"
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

// --- Test helpers ---

// newScoreTestUsecase seeds an "easy" text (ID 1) and a "hard" text (ID 2)
// and returns a ScoreUsecase backed by mock repos.
func newScoreTestUsecase(repo *mockScoreRepo) *ScoreUsecase {
	textRepo := newMockTextRepo()
	_, _ = textRepo.Create(context.Background(), &Text{Content: "easy text", Difficulty: "easy"})
	_, _ = textRepo.Create(context.Background(), &Text{Content: "hard text", Difficulty: "hard"})
	return NewScoreUsecase(repo, textRepo, newTestLogger())
}

// validScore builds a score whose fields are internally consistent:
// over a 60s session, wpm == (correctCount/5) per minute.
func validScore(userID, textID int64, wpm int32) *Score {
	correct := wpm * 5
	return &Score{
		UserID:       userID,
		TextID:       textID,
		WPM:          wpm,
		Accuracy:     95,
		DurationMs:   60000,
		ErrorCount:   5,
		CharCount:    correct + 50,
		CorrectCount: correct,
	}
}

// --- Tests ---

func TestScoreSubmit(t *testing.T) {
	repo := newMockScoreRepo()
	uc := newScoreTestUsecase(repo)

	score := validScore(1, 1, 65)
	score.Difficulty = "medium" // client-reported; must be overridden by the text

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
	if created.Difficulty != "easy" {
		t.Errorf("expected difficulty derived from text (easy), got %s", created.Difficulty)
	}
}

func TestScoreSubmitValidation(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(s *Score)
		wantErr error
	}{
		{"zero wpm", func(s *Score) { s.WPM = 0 }, ErrInvalidScore},
		{"inhuman wpm", func(s *Score) { s.WPM = 10000; s.CorrectCount = 50000; s.CharCount = 50050 }, ErrInvalidScore},
		{"accuracy over 100", func(s *Score) { s.Accuracy = 100.5 }, ErrInvalidScore},
		{"negative accuracy", func(s *Score) { s.Accuracy = -1 }, ErrInvalidScore},
		{"correct exceeds char count", func(s *Score) { s.CharCount = s.CorrectCount - 1 }, ErrInvalidScore},
		{"zero char count", func(s *Score) { s.CharCount = 0 }, ErrInvalidScore},
		{"negative error count", func(s *Score) { s.ErrorCount = -1 }, ErrInvalidScore},
		{"degenerate duration", func(s *Score) { s.DurationMs = 1 }, ErrInvalidScore},
		{"wpm inconsistent with duration", func(s *Score) { s.WPM = s.WPM * 3 }, ErrInvalidScore},
		{"text does not exist", func(s *Score) { s.TextID = 999 }, ErrTextNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newMockScoreRepo()
			uc := newScoreTestUsecase(repo)
			score := validScore(1, 1, 60)
			tc.mutate(score)
			_, err := uc.Submit(context.Background(), score)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected error %v, got %v", tc.wantErr, err)
			}
			if len(repo.scores) != 0 {
				t.Error("invalid score must not be persisted")
			}
		})
	}
}

func TestScoreGetHistory(t *testing.T) {
	repo := newMockScoreRepo()
	uc := newScoreTestUsecase(repo)

	for i := 0; i < 5; i++ {
		_, _ = uc.Submit(context.Background(), validScore(1, 1, 50+int32(i*10)))
	}
	// Other user
	_, _ = uc.Submit(context.Background(), validScore(2, 1, 100))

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
	uc := newScoreTestUsecase(repo)

	for i := 0; i < 10; i++ {
		_, _ = uc.Submit(context.Background(), validScore(1, 1, 50+int32(i*5)))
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
	uc := newScoreTestUsecase(repo)

	_, _ = uc.Submit(context.Background(), validScore(1, 1, 50))
	_, _ = uc.Submit(context.Background(), validScore(2, 1, 80))
	_, _ = uc.Submit(context.Background(), validScore(3, 1, 60))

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
	uc := newScoreTestUsecase(repo)

	_, _ = uc.Submit(context.Background(), validScore(1, 1, 50)) // easy text
	_, _ = uc.Submit(context.Background(), validScore(2, 2, 80)) // hard text
	_, _ = uc.Submit(context.Background(), validScore(3, 1, 60)) // easy text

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
	uc := newScoreTestUsecase(repo)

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

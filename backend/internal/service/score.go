package service

import (
	"context"
	"errors"

	pb "typemaster/api/typemaster/v1"
	"typemaster/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

// ScoreService implements the score service.
type ScoreService struct {
	pb.UnimplementedScoreServiceServer
	uc  *biz.ScoreUsecase
	log *log.Helper
}

// NewScoreService creates a new ScoreService.
func NewScoreService(uc *biz.ScoreUsecase, logger log.Logger) *ScoreService {
	return &ScoreService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

// SubmitScore creates a new score record (requires auth).
func (s *ScoreService) SubmitScore(ctx context.Context, req *pb.SubmitScoreRequest) (*pb.SubmitScoreReply, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, ErrUnauthorized()
	}

	score := &biz.Score{
		UserID:       userID,
		TextID:       req.TextId,
		WPM:          req.Wpm,
		Accuracy:     req.Accuracy,
		DurationMs:   req.DurationMs,
		ErrorCount:   req.ErrorCount,
		CharCount:    req.CharCount,
		CorrectCount: req.CorrectCount,
		Difficulty:   req.Difficulty,
	}

	created, err := s.uc.Submit(ctx, score)
	if err != nil {
		if errors.Is(err, biz.ErrInvalidScore) {
			return nil, ErrBadRequest(err.Error())
		}
		if errors.Is(err, biz.ErrTextNotFound) {
			return nil, ErrBadRequest("text not found")
		}
		return nil, ErrInternal(err)
	}
	return &pb.SubmitScoreReply{Score: bizScoreToProto(created)}, nil
}

// GetScoreHistory returns the user's score history (requires auth).
func (s *ScoreService) GetScoreHistory(ctx context.Context, req *pb.GetScoreHistoryRequest) (*pb.GetScoreHistoryReply, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, ErrUnauthorized()
	}

	scores, total, err := s.uc.GetHistory(ctx, userID, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, ErrInternal(err)
	}

	reply := &pb.GetScoreHistoryReply{
		Total:  total,
		Scores: make([]*pb.Score, 0, len(scores)),
	}
	for _, sc := range scores {
		reply.Scores = append(reply.Scores, bizScoreToProto(sc))
	}
	return reply, nil
}

// GetLeaderboard returns the global leaderboard.
func (s *ScoreService) GetLeaderboard(ctx context.Context, req *pb.GetLeaderboardRequest) (*pb.GetLeaderboardReply, error) {
	diff := req.Difficulty
	if diff == "" {
		diff = "easy"
	}
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 50
	}

	scores, err := s.uc.GetLeaderboard(ctx, diff, limit)
	if err != nil {
		return nil, ErrInternal(err)
	}

	entries := make([]*pb.LeaderboardEntry, 0, len(scores))
	for i, sc := range scores {
		entries = append(entries, &pb.LeaderboardEntry{
			Rank:       int32(i + 1),
			UserId:     sc.UserID,
			Username:   sc.Username,
			Wpm:        sc.WPM,
			Accuracy:   sc.Accuracy,
			ScoreCount: 0, // Not tracked in this version
		})
	}
	return &pb.GetLeaderboardReply{Entries: entries}, nil
}

func bizScoreToProto(s *biz.Score) *pb.Score {
	return &pb.Score{
		Id:           s.ID,
		UserId:       s.UserID,
		TextId:       s.TextID,
		Wpm:          s.WPM,
		Accuracy:     s.Accuracy,
		DurationMs:   s.DurationMs,
		ErrorCount:   s.ErrorCount,
		CharCount:    s.CharCount,
		CorrectCount: s.CorrectCount,
		Difficulty:   s.Difficulty,
		CreatedAt:    s.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		Username:     s.Username,
	}
}

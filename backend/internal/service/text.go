package service

import (
	"context"
	"errors"
	"strings"

	pb "typemaster/api/typemaster/v1"
	"typemaster/internal/biz"
	mw "typemaster/internal/pkg/middleware"

	"github.com/go-kratos/kratos/v2/log"
)

// TextService implements the text service.
type TextService struct {
	pb.UnimplementedTextServiceServer
	uc  *biz.TextUsecase
	log *log.Helper
}

// NewTextService creates a new TextService.
func NewTextService(uc *biz.TextUsecase, logger log.Logger) *TextService {
	return &TextService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

// ListTexts returns a paginated list of texts.
func (s *TextService) ListTexts(ctx context.Context, req *pb.ListTextsRequest) (*pb.ListTextsReply, error) {
	texts, total, err := s.uc.List(ctx, req.Difficulty, req.Tag, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, ErrInternal(err)
	}
	reply := &pb.ListTextsReply{
		Total: total,
		Texts: make([]*pb.Text, 0, len(texts)),
	}
	for _, t := range texts {
		reply.Texts = append(reply.Texts, bizTextToProto(t))
	}
	return reply, nil
}

// GetText returns a single text by ID.
func (s *TextService) GetText(ctx context.Context, req *pb.GetTextRequest) (*pb.GetTextReply, error) {
	text, err := s.uc.Get(ctx, req.Id)
	// Soft-deleted texts are not served through the public API.
	if err != nil || !text.IsActive {
		return nil, ErrNotFound("text not found")
	}
	return &pb.GetTextReply{Text: bizTextToProto(text)}, nil
}

// CreateText creates a new text (admin only).
func (s *TextService) CreateText(ctx context.Context, req *pb.CreateTextRequest) (*pb.CreateTextReply, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	text, err := s.uc.Create(ctx, req.Content, req.Difficulty, req.Tags)
	if err != nil {
		return nil, ErrInternal(err)
	}
	return &pb.CreateTextReply{Text: bizTextToProto(text)}, nil
}

// UpdateText updates an existing text (admin only).
func (s *TextService) UpdateText(ctx context.Context, req *pb.UpdateTextRequest) (*pb.UpdateTextReply, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	text := &biz.Text{
		ID:         req.Id,
		Content:    req.Content,
		Difficulty: req.Difficulty,
		Tags:       req.Tags,
		IsActive:   req.IsActive,
	}
	updated, err := s.uc.Update(ctx, text)
	if err != nil {
		if errors.Is(err, biz.ErrTextNotFound) {
			return nil, ErrNotFound("text not found")
		}
		return nil, ErrInternal(err)
	}
	return &pb.UpdateTextReply{Text: bizTextToProto(updated)}, nil
}

// DeleteText deletes a text (admin only).
func (s *TextService) DeleteText(ctx context.Context, req *pb.DeleteTextRequest) (*pb.DeleteTextReply, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	if err := s.uc.Delete(ctx, req.Id); err != nil {
		return nil, ErrInternal(err)
	}
	return &pb.DeleteTextReply{}, nil
}

// GetDailyText returns the daily recommended text.
func (s *TextService) GetDailyText(ctx context.Context, req *pb.GetDailyTextRequest) (*pb.GetDailyTextReply, error) {
	diff := req.Difficulty
	if diff == "" {
		diff = "easy"
	}
	text, err := s.uc.GetDaily(ctx, diff)
	if err != nil {
		return nil, ErrNotFound("no texts available")
	}
	return &pb.GetDailyTextReply{Text: bizTextToProto(text)}, nil
}

// GetRandomText returns a random text.
func (s *TextService) GetRandomText(ctx context.Context, req *pb.GetRandomTextRequest) (*pb.GetRandomTextReply, error) {
	diff := req.Difficulty
	if diff == "" {
		diff = "easy"
	}
	text, err := s.uc.GetRandom(ctx, diff)
	if err != nil {
		return nil, ErrNotFound("no texts available")
	}
	return &pb.GetRandomTextReply{Text: bizTextToProto(text)}, nil
}

// requireAdmin checks if the current user is an admin.
func requireAdmin(ctx context.Context) error {
	role, ok := ctx.Value(mw.RoleInfoKey{}).(string)
	if !ok || role == "" {
		return ErrForbidden("admin access required")
	}
	if !strings.EqualFold(role, "admin") {
		return ErrForbidden("admin access required")
	}
	return nil
}

func bizTextToProto(t *biz.Text) *pb.Text {
	tags := t.Tags
	if tags == nil {
		tags = []string{}
	}
	return &pb.Text{
		Id:         t.ID,
		Content:    t.Content,
		Difficulty: t.Difficulty,
		Tags:       tags,
		IsActive:   t.IsActive,
		CreatedAt:  t.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:  t.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

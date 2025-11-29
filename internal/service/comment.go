package service

import (
	"context"
	"errors"
	"socialcontact/internal/data"
)

type CommentService struct {
    comments data.CommentRepo
}

func NewCommentService(comments data.CommentRepo) *CommentService { return &CommentService{comments: comments} }

func (s *CommentService) CreateRoot(ctx context.Context, postID, userID uint, content string) (uint, error) {
    if len(content) == 0 { return 0, errors.New("invalid content") }
    c := &data.Comment{PostID: postID, UserID: userID, Content: content, Level: 1}
    if err := s.comments.Create(ctx, c); err != nil { return 0, err }
    _ = s.comments.UpdateRootID(ctx, c.ID, c.ID)
    return c.ID, nil
}

func (s *CommentService) CreateReply(ctx context.Context, parentID, userID uint, content string) (uint, error) {
    if len(content) == 0 { return 0, errors.New("invalid content") }
    parent, err := s.comments.GetByID(ctx, parentID)
    if err != nil { return 0, err }
    if parent == nil { return 0, errors.New("not found") }
    level := parent.Level + 1
    if level > 3 { return 0, errors.New("forbidden") }
    root := parent.RootID
    if root == 0 { root = parent.ID }
    c := &data.Comment{PostID: parent.PostID, UserID: userID, Content: content, ParentID: parent.ID, RootID: root, Level: level}
    if err := s.comments.Create(ctx, c); err != nil { return 0, err }
    return c.ID, nil
}

func (s *CommentService) ListRoot(ctx context.Context, postID uint, pageNum, pageSize int) ([]data.Comment, error) {
    return s.comments.ListByPost(ctx, postID, pageNum, pageSize)
}

func (s *CommentService) ListReplies(ctx context.Context, parentID uint, pageNum, pageSize int) ([]data.Comment, error) {
    return s.comments.ListReplies(ctx, parentID, pageNum, pageSize)
}

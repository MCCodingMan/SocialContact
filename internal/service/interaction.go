package service

import (
    "context"
    "socialcontact/internal/data"
)

type InteractionService struct {
    inter data.InteractionRepo
}

func NewInteractionService(inter data.InteractionRepo) *InteractionService { return &InteractionService{inter: inter} }

func (s *InteractionService) Like(ctx context.Context, postID, userID uint) error { return s.inter.Like(ctx, postID, userID) }
func (s *InteractionService) Unlike(ctx context.Context, postID, userID uint) error { return s.inter.Unlike(ctx, postID, userID) }
func (s *InteractionService) Favorite(ctx context.Context, postID, userID uint) error { return s.inter.Favorite(ctx, postID, userID) }
func (s *InteractionService) Unfavorite(ctx context.Context, postID, userID uint) error { return s.inter.Unfavorite(ctx, postID, userID) }

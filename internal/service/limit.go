package service

import (
	"context"
	"socialcontact/internal/data"
	"time"
)

type LimitService struct { data *data.Data }

func NewLimitService(d *data.Data) *LimitService { return &LimitService{data: d} }

func (s *LimitService) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int64) {
    if s.data.RDB() == nil { return true, 0 }
    c, err := s.data.RDB().Incr(ctx, key).Result()
    if err != nil { return true, 0 }
    if c == 1 { _ = s.data.RDB().Expire(ctx, key, window).Err() }
    if c > int64(limit) { return false, c }
    return true, c
}

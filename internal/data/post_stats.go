package data

import (
    "context"
)

type PostStats struct {
    PostID    uint `gorm:"primaryKey"`
    Views     int64
    Likes     int64
    Favorites int64
    Comments  int64
}

type StatsRepo interface {
    Get(ctx context.Context, postID uint) (*PostStats, error)
    Upsert(ctx context.Context, s *PostStats) error
}

type statsRepo struct { data *Data }

func NewStatsRepo(data *Data) StatsRepo { return &statsRepo{data: data} }

func (r *statsRepo) Get(ctx context.Context, postID uint) (*PostStats, error) {
    var s PostStats
    tx := r.data.db.WithContext(ctx).First(&s, "post_id = ?", postID)
    if tx.Error != nil {
        return nil, tx.Error
    }
    return &s, nil
}

func (r *statsRepo) Upsert(ctx context.Context, s *PostStats) error {
    return r.data.db.WithContext(ctx).Clauses().Save(s).Error
}

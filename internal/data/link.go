package data

import (
    "context"
)

type PostLink struct {
    ID      uint   `gorm:"primaryKey"`
    PostID  uint   `gorm:"index;not null"`
    Type    string `gorm:"type:varchar(16);not null"`
    Url     string `gorm:"type:text;not null"`
    Title   string `gorm:"type:varchar(255)"`
    MetaJson string `gorm:"type:text"`
    IsValid bool
}

type LinkRepo interface {
    CreateBatch(ctx context.Context, items []PostLink) error
    ListByPostID(ctx context.Context, postID uint) ([]PostLink, error)
}

type linkRepo struct { data *Data }

func NewLinkRepo(data *Data) LinkRepo { return &linkRepo{data: data} }

func (r *linkRepo) CreateBatch(ctx context.Context, items []PostLink) error {
    if len(items) == 0 { return nil }
    return r.data.db.WithContext(ctx).Create(&items).Error
}

func (r *linkRepo) ListByPostID(ctx context.Context, postID uint) ([]PostLink, error) {
    var list []PostLink
    err := r.data.db.WithContext(ctx).Where("post_id = ?", postID).Find(&list).Error
    return list, err
}

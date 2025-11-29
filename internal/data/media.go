package data

import (
    "context"
)

type MediaType string

const (
    MediaImage MediaType = "image"
    MediaVideo MediaType = "video"
)

type Media struct {
    ID       uint   `gorm:"primaryKey"`
    PostID   uint   `gorm:"index;not null"`
    Type     string `gorm:"type:varchar(16);not null"`
    Url      string `gorm:"type:text;not null"`
    CoverUrl string `gorm:"type:text"`
    Width    int
    Height   int
    Duration float64
    Order    int
    Size     int
    Mime     string
    Hash     string
}

type MediaRepo interface {
    CreateBatch(ctx context.Context, items []Media) error
    ListByPostID(ctx context.Context, postID uint) ([]Media, error)
}

type mediaRepo struct {
    data *Data
}

func NewMediaRepo(data *Data) MediaRepo {
    return &mediaRepo{data: data}
}

func (r *mediaRepo) CreateBatch(ctx context.Context, items []Media) error {
    if len(items) == 0 { return nil }
    return r.data.db.WithContext(ctx).Create(&items).Error
}

func (r *mediaRepo) ListByPostID(ctx context.Context, postID uint) ([]Media, error) {
    var list []Media
    err := r.data.db.WithContext(ctx).Where("post_id = ?", postID).Order("`order` ASC, id ASC").Find(&list).Error
    return list, err
}

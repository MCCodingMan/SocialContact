package data

import (
    "context"
    "errors"
    "gorm.io/gorm"
)

type PostStatus string

const (
    PostPending  PostStatus = "pending"
    PostApproved PostStatus = "approved"
    PostRejected PostStatus = "rejected"
)

type Post struct {
    gorm.Model
    UserID  uint   `gorm:"index;not null"`
    Content string `gorm:"type:text;not null"`
    Status  string `gorm:"type:varchar(16);index;not null"`
}

type PostRepo interface {
    Create(ctx context.Context, p *Post) error
    UpdateStatus(ctx context.Context, id uint, status PostStatus) error
    GetByID(ctx context.Context, id uint) (*Post, error)
    ListApproved(ctx context.Context, pageNum, pageSize int) ([]Post, error)
}

type postRepo struct {
    data *Data
}

func NewPostRepo(data *Data) PostRepo {
    return &postRepo{data: data}
}

func (r *postRepo) Create(ctx context.Context, p *Post) error {
    return r.data.db.WithContext(ctx).Create(p).Error
}

func (r *postRepo) UpdateStatus(ctx context.Context, id uint, status PostStatus) error {
    return r.data.db.WithContext(ctx).Model(&Post{}).Where("id = ?", id).Update("status", string(status)).Error
}

func (r *postRepo) GetByID(ctx context.Context, id uint) (*Post, error) {
    var p Post
    if err := r.data.db.WithContext(ctx).First(&p, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, nil
        }
        return nil, err
    }
    return &p, nil
}

func (r *postRepo) ListApproved(ctx context.Context, pageNum, pageSize int) ([]Post, error) {
    var list []Post
    off := (pageNum - 1) * pageSize
    if off < 0 { off = 0 }
    err := r.data.db.WithContext(ctx).
        Where("status = ?", string(PostApproved)).
        Order("created_at DESC, id DESC").
        Offset(off).
        Limit(pageSize).
        Find(&list).Error
    return list, err
}

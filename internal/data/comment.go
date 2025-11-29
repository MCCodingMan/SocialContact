package data

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type Comment struct {
    gorm.Model
    PostID   uint   `gorm:"index;not null"`
    UserID   uint   `gorm:"index;not null"`
    Content  string `gorm:"type:text;not null"`
    ParentID uint   `gorm:"index"`
    RootID   uint   `gorm:"index"`
    Level    int    `gorm:"index"`
    Status   string `gorm:"type:varchar(16);default:'normal'"`
}

type CommentRepo interface {
    Create(ctx context.Context, c *Comment) error
    ListByPost(ctx context.Context, postID uint, pageNum, pageSize int) ([]Comment, error)
    ListReplies(ctx context.Context, parentID uint, pageNum, pageSize int) ([]Comment, error)
    GetByID(ctx context.Context, id uint) (*Comment, error)
    UpdateRootID(ctx context.Context, id, rootID uint) error
}

type commentRepo struct { data *Data }

func NewCommentRepo(data *Data) CommentRepo { return &commentRepo{data: data} }

func (r *commentRepo) Create(ctx context.Context, c *Comment) error {
    return r.data.db.WithContext(ctx).Create(c).Error
}

func (r *commentRepo) ListByPost(ctx context.Context, postID uint, pageNum, pageSize int) ([]Comment, error) {
    var list []Comment
    off := (pageNum - 1) * pageSize
    if off < 0 { off = 0 }
    err := r.data.db.WithContext(ctx).
        Where("post_id = ? AND level = ? AND status = ?", postID, 1, "normal").
        Order("created_at DESC, id DESC").
        Offset(off).Limit(pageSize).
        Find(&list).Error
    return list, err
}

func (r *commentRepo) ListReplies(ctx context.Context, parentID uint, pageNum, pageSize int) ([]Comment, error) {
    var list []Comment
    off := (pageNum - 1) * pageSize
    if off < 0 { off = 0 }
    err := r.data.db.WithContext(ctx).
        Where("parent_id = ? AND status = ?", parentID, "normal").
        Order("created_at ASC, id ASC").
        Offset(off).Limit(pageSize).
        Find(&list).Error
    return list, err
}

func (r *commentRepo) GetByID(ctx context.Context, id uint) (*Comment, error) {
    var c Comment
    if err := r.data.db.WithContext(ctx).First(&c, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { return nil, nil }
        return nil, err
    }
    return &c, nil
}

func (r *commentRepo) UpdateRootID(ctx context.Context, id, rootID uint) error {
    return r.data.db.WithContext(ctx).Model(&Comment{}).Where("id = ?", id).Update("root_id", rootID).Error
}

package data

import (
	"context"
)

type Like struct {
    ID      uint `gorm:"primaryKey"`
    PostID  uint `gorm:"index:idx_like_post_user,unique;not null"`
    UserID  uint `gorm:"index:idx_like_post_user,unique;not null"`
}

type Favorite struct {
    ID      uint `gorm:"primaryKey"`
    PostID  uint `gorm:"index:idx_fav_post_user,unique;not null"`
    UserID  uint `gorm:"index:idx_fav_post_user,unique;not null"`
}

type InteractionRepo interface {
    Like(ctx context.Context, postID, userID uint) error
    Unlike(ctx context.Context, postID, userID uint) error
    Favorite(ctx context.Context, postID, userID uint) error
    Unfavorite(ctx context.Context, postID, userID uint) error
    CountStats(ctx context.Context, postID uint) (likes int64, favorites int64, comments int64, err error)
}

type interactionRepo struct { data *Data }

func NewInteractionRepo(data *Data) InteractionRepo { return &interactionRepo{data: data} }

func (r *interactionRepo) Like(ctx context.Context, postID, userID uint) error {
    return r.data.db.WithContext(ctx).Where(Like{PostID: postID, UserID: userID}).FirstOrCreate(&Like{PostID: postID, UserID: userID}).Error
}

func (r *interactionRepo) Unlike(ctx context.Context, postID, userID uint) error {
    return r.data.db.WithContext(ctx).Where("post_id = ? AND user_id = ?", postID, userID).Delete(&Like{}).Error
}

func (r *interactionRepo) Favorite(ctx context.Context, postID, userID uint) error {
    return r.data.db.WithContext(ctx).Where(Favorite{PostID: postID, UserID: userID}).FirstOrCreate(&Favorite{PostID: postID, UserID: userID}).Error
}

func (r *interactionRepo) Unfavorite(ctx context.Context, postID, userID uint) error {
    return r.data.db.WithContext(ctx).Where("post_id = ? AND user_id = ?", postID, userID).Delete(&Favorite{}).Error
}

func (r *interactionRepo) CountStats(ctx context.Context, postID uint) (int64, int64, int64, error) {
    var lc, fc, cc int64
    if err := r.data.db.WithContext(ctx).Model(&Like{}).Where("post_id = ?", postID).Count(&lc).Error; err != nil { return 0,0,0, err }
    if err := r.data.db.WithContext(ctx).Model(&Favorite{}).Where("post_id = ?", postID).Count(&fc).Error; err != nil { return 0,0,0, err }
    if err := r.data.db.WithContext(ctx).Model(&Comment{}).Where("post_id = ?", postID).Count(&cc).Error; err != nil { return 0,0,0, err }
    return lc, fc, cc, nil
}

// Package data 提供用户数据模型与用户仓库接口实现。
package data

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// User 表示用户实体，包含唯一用户名与加密密码。
type User struct {
    gorm.Model
    Username string `gorm:"type:varchar(191);uniqueIndex;not null"`
    Password string `gorm:"type:varchar(255);not null"`
}

// UserRepo 定义用户数据访问接口。
type UserRepo interface {
    Create(ctx context.Context, user *User) error
    GetByUsername(ctx context.Context, username string) (*User, error)
    GetByID(ctx context.Context, id uint) (*User, error)
    UpdatePassword(ctx context.Context, id uint, hashed string) error
}

// userRepo 为 UserRepo 的 GORM 实现。
type userRepo struct {
    data *Data
}

// NewUserRepo 创建用户仓库实现。
func NewUserRepo(data *Data) UserRepo {
    return &userRepo{
        data: data,
    }
}

// Create 新增用户记录。
func (r *userRepo) Create(ctx context.Context, user *User) error {
    return r.data.db.WithContext(ctx).Create(user).Error
}

// GetByUsername 通过用户名查询用户。
func (r *userRepo) GetByUsername(ctx context.Context, username string) (*User, error) {
    var user User
    if err := r.data.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, nil
        }
        return nil, err
    }
    return &user, nil
}

// GetByID 通过主键查询用户。
func (r *userRepo) GetByID(ctx context.Context, id uint) (*User, error) {
    var user User
    if err := r.data.db.WithContext(ctx).First(&user, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, nil
        }
        return nil, err
    }
    return &user, nil
}

// UpdatePassword 更新用户密码（已加密）。
func (r *userRepo) UpdatePassword(ctx context.Context, id uint, hashed string) error {
    return r.data.db.WithContext(ctx).Model(&User{}).Where("id = ?", id).Update("password", hashed).Error
}

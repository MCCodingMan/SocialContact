// Package data 提供令牌黑名单的数据访问接口实现。
package data

import (
	"context"
	"time"
)

// TokenRepo 定义令牌黑名单存取接口。
type TokenRepo interface {
    Blacklist(ctx context.Context, token string, ttl time.Duration) error
    IsBlacklisted(ctx context.Context, token string) (bool, error)
}

// tokenRepo 为 TokenRepo 的 Redis 实现。
type tokenRepo struct {
    data *Data
}

// NewTokenRepo 创建令牌仓库实现。
func NewTokenRepo(data *Data) TokenRepo {
    return &tokenRepo{data: data}
}

// Blacklist 将令牌加入黑名单并设置 TTL。
func (r *tokenRepo) Blacklist(ctx context.Context, token string, ttl time.Duration) error {
    if r.data.RDB() == nil { return nil }
    return r.data.RDB().Set(ctx, "bl:"+token, "1", ttl).Err()
}

// IsBlacklisted 检查令牌是否在黑名单中。
func (r *tokenRepo) IsBlacklisted(ctx context.Context, token string) (bool, error) {
    if r.data.RDB() == nil { return false, nil }
    n, err := r.data.RDB().Exists(ctx, "bl:"+token).Result()
    if err != nil {
        return false, err
    }
    return n > 0, nil
}

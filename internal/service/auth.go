// Package service 提供鉴权服务与业务服务实现。
package service

import (
    "context"
    "errors"
    "socialcontact/internal/conf"
    "socialcontact/internal/data"

    "github.com/golang-jwt/jwt/v5"
)

// AuthService 提供令牌校验与黑名单检查能力。
type AuthService struct {
    tokenRepo data.TokenRepo
    conf      *conf.Auth
}

// NewAuthService 创建鉴权服务。
func NewAuthService(tokenRepo data.TokenRepo, c *conf.Auth) *AuthService {
    return &AuthService{tokenRepo: tokenRepo, conf: c}
}

// VerifyToken 校验 JWT 并返回用户 ID。
func (s *AuthService) VerifyToken(ctx context.Context, tokenString string) (uint, error) {
    bl, _ := s.tokenRepo.IsBlacklisted(ctx, tokenString)
    if bl {
        return 0, errors.New("invalid token")
    }
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("unexpected signing method")
        }
        return []byte(s.conf.JWTSecret), nil
    })
    if err != nil {
        return 0, err
    }
    if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
        if userID, ok := claims["user_id"].(float64); ok {
            return uint(userID), nil
        }
    }
    return 0, errors.New("invalid token")
}

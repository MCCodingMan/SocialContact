// Package service 提供用户业务服务实现。
package service

import (
    "context"
    "errors"
    "time"

    "socialcontact/internal/conf"
    "socialcontact/internal/data"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

// UserService 封装用户相关业务逻辑。
type UserService struct {
    repo      data.UserRepo
    tokenRepo data.TokenRepo
    conf      *conf.Auth
}

// NewUserService 创建用户服务。
func NewUserService(repo data.UserRepo, c *conf.Auth, tokenRepo data.TokenRepo) *UserService {
    return &UserService{
        repo:      repo,
        tokenRepo: tokenRepo,
        conf:      c,
    }
}

// Register 注册新用户。
func (s *UserService) Register(ctx context.Context, username, password string) error {
	existing, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("user already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &data.User{
		Username: username,
		Password: string(hashedPassword),
	}

	return s.repo.Create(ctx, user)
}

// Login 登录并返回 JWT。
func (s *UserService) Login(ctx context.Context, username, password string) (string, error) {
    user, err := s.repo.GetByUsername(ctx, username)
    if err != nil {
        return "", err
    }
    if user == nil {
        return "", errors.New("invalid credentials")
    }

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

    return s.generateToken(user.ID, user.Username)
}

// GetProfile 获取用户信息。
func (s *UserService) GetProfile(ctx context.Context, userID uint) (*data.User, error) {
    return s.repo.GetByID(ctx, userID)
}

// Logout 将令牌加入黑名单以实现注销。
func (s *UserService) Logout(ctx context.Context, tokenString string) error {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("unexpected signing method")
        }
        return []byte(s.conf.JWTSecret), nil
    })
    if err != nil {
        return err
    }
    var ttl time.Duration
    if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
        if exp, ok := claims["exp"].(float64); ok {
            until := time.Until(time.Unix(int64(exp), 0))
            if until > 0 {
                ttl = until
            }
        }
    }
    if ttl <= 0 {
        d, err := time.ParseDuration(s.conf.ExpireDuration)
        if err != nil {
            d = 24 * time.Hour
        }
        ttl = d
    }
    _ = s.tokenRepo.Blacklist(ctx, tokenString, ttl)
    return nil
}

// generateToken 生成用于鉴权的 JWT。
func (s *UserService) generateToken(userID uint, username string) (string, error) {
    duration, err := time.ParseDuration(s.conf.ExpireDuration)
    if err != nil {
        duration = 24 * time.Hour
    }

	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(duration).Unix(),
	}

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(s.conf.JWTSecret))
}

// ChangePassword 修改用户密码。
func (s *UserService) ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword string) error {
    user, err := s.repo.GetByID(ctx, userID)
    if err != nil {
        return err
    }
    if user == nil {
        return errors.New("user not found")
    }
    if change_err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); change_err != nil {
        return errors.New("invalid credentials")
    }
    hashed, gen_err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
    if gen_err != nil {
        return gen_err
    }
    return s.repo.UpdatePassword(ctx, userID, string(hashed))
}

// Package service 定义业务服务及其依赖注入集合。
package service

import (
	"socialcontact/internal/data"

	"github.com/google/wire"
)

// ProviderSet 是服务层依赖提供者集合。
var ProviderSet = wire.NewSet(
    NewGreeterService,
    NewUserService, 
    NewAuthService,
    NewPostService,
    NewCommentService,
    NewInteractionService,
    NewSimpleReview,
    NewLimitService,
    wire.Bind(new(ReviewService), new(*SimpleReview)),
)

// GreeterService 示例服务，演示基本业务逻辑。
type GreeterService struct {
    repo *data.GreeterRepo
}

// NewGreeterService 创建 GreeterService。
func NewGreeterService(repo *data.GreeterRepo) *GreeterService {
    return &GreeterService{repo: repo}
}

// SayHello 返回问候语。
func (s *GreeterService) SayHello(name string) string {
    return s.repo.SayHello(name)
}

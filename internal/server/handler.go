// Package server 聚合各模块 Handler 并提供注入集合。
package server

import (
	"socialcontact/internal/router"
	"socialcontact/internal/service"

	"github.com/google/wire"
)

// UserHandler 别名，指向用户模块路由。
type UserHandler = router.UserRouter
type PostHandler = router.PostRouter
type CommentHandler = router.CommentRouter
type InteractionHandler = router.InteractionRouter

// ProviderSet 提供 Handler 构造与 Options 聚合，供 Wire 注入。
var ProviderSet = wire.NewSet(
    wire.Struct(new(Options), "*"),
    NewUserHandler,
    NewPostHandler,
    NewCommentHandler,
    NewInteractionHandler,
    NewHTTPServer,
)

// Options 聚合各模块的 Handler，便于统一装配与传递。
type Options struct {
    UserHandler  *UserHandler
    PostHandler  *PostHandler
    CommentHandler *CommentHandler
    InteractionHandler *InteractionHandler
}

// NewUserHandler 创建用户模块 Handler。
func NewUserHandler(userSvc *service.UserService, verifier router.TokenVerifier) *UserHandler {
    return router.NewUserRouter(userSvc, verifier)
}

func NewPostHandler(postSvc *service.PostService, verifier router.TokenVerifier, limiter *service.LimitService) *PostHandler {
    return router.NewPostRouter(postSvc, verifier, limiter)
}

func NewCommentHandler(c *service.CommentService, verifier router.TokenVerifier) *CommentHandler {
    return router.NewCommentRouter(c, verifier)
}

func NewInteractionHandler(i *service.InteractionService, verifier router.TokenVerifier) *InteractionHandler {
    return router.NewInteractionRouter(i, verifier)
}

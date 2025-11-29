// Package router 提供用户模块路由定义与处理器。
package router

import (
    resp "socialcontact/internal/common/response"
    "socialcontact/internal/service"

    "github.com/gin-gonic/gin"
)

// UserRouter 负责用户相关接口的路由与处理。
type UserRouter struct {
    userSvc *service.UserService
    verifier TokenVerifier
}

// NewUserRouter 创建用户模块路由。
func NewUserRouter(userSvc *service.UserService, verifier TokenVerifier) *UserRouter {
    return &UserRouter{userSvc: userSvc, verifier: verifier}
}

// Mount 将用户模块路由挂载至 /api/v1。
func (r *UserRouter) Mount(api *gin.RouterGroup) {
    v1 := api.Group("/v1")
    v1.POST("/register", r.Register)
    v1.POST("/login", r.Login)

    auth := v1.Group("/")
    auth.Use(AuthMiddleware(r.verifier))
    auth.GET("/profile", r.GetProfile)
    auth.POST("/logout", r.Logout)
    auth.POST("/password", r.ChangePassword)
}

// RegisterUser 处理用户注册。
func (r *UserRouter) RegisterUser(ctx *gin.Context) {
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := ctx.ShouldBindJSON(&req); err != nil {
        resp.WriteAppError(ctx, resp.InvalidParam(err.Error()))
        return
    }
    if err := r.userSvc.Register(ctx, req.Username, req.Password); err != nil {
        msg := err.Error()
        if msg == "user already exists" {
            resp.WriteAppError(ctx, resp.Conflict(msg))
        } else {
            resp.WriteAppError(ctx, resp.Business("register failed"))
        }
        return
    }
    resp.OKMsg(ctx, "registered", nil)
}

// Register 为路由绑定的注册入口。
func (r *UserRouter) Register(ctx *gin.Context) { r.RegisterUser(ctx) }

// Login 处理用户登录并返回 JWT。
func (h *UserRouter) Login(ctx *gin.Context) {
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := ctx.ShouldBindJSON(&req); err != nil {
        resp.WriteAppError(ctx, resp.InvalidParam(err.Error()))
        return
    }
    token, err := h.userSvc.Login(ctx, req.Username, req.Password)
    if err != nil {
        msg := err.Error()
        if msg == "invalid credentials" {
            resp.WriteAppError(ctx, resp.Unauthorized(msg))
        } else {
            resp.WriteAppError(ctx, resp.Business("login failed"))
        }
        return
    }
    resp.OK(ctx, gin.H{"token": token})
}

// GetProfile 返回当前登录用户信息。
func (r *UserRouter) GetProfile(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    user, err := r.userSvc.GetProfile(ctx, userID)
    if err != nil {
        resp.WriteAppError(ctx, resp.Business("get profile failed"))
        return
    }
    if user == nil {
        resp.WriteAppError(ctx, resp.NotFound("user not found"))
        return
    }
    resp.OK(ctx, gin.H{"id": user.ID, "username": user.Username})
}

// Logout 注销当前令牌（加入黑名单）。
func (h *UserRouter) Logout(ctx *gin.Context) {
    token := ctx.MustGet("token").(string)
    if err := h.userSvc.Logout(ctx, token); err != nil {
        resp.WriteAppError(ctx, resp.Business("logout failed"))
        return
    }
    resp.OKMsg(ctx, "logged out", nil)
}

// ChangePassword 修改当前用户密码。
func (r *UserRouter) ChangePassword(ctx *gin.Context) {
    var req struct {
        OldPassword string `json:"old_password"`
        NewPassword string `json:"new_password"`
    }
    if err := ctx.ShouldBindJSON(&req); err != nil {
        resp.WriteAppError(ctx, resp.InvalidParam(err.Error()))
        return
    }
    userID := ctx.MustGet("userID").(uint)
    if err := r.userSvc.ChangePassword(ctx, userID, req.OldPassword, req.NewPassword); err != nil {
        msg := err.Error()
        if msg == "invalid credentials" {
            resp.WriteAppError(ctx, resp.Unauthorized(msg))
        } else if msg == "user not found" {
            resp.WriteAppError(ctx, resp.NotFound(msg))
        } else {
            resp.WriteAppError(ctx, resp.Business("change password failed"))
        }
        return
    }
    resp.OKMsg(ctx, "password updated", nil)
}

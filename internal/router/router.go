// Package router 定义路由模块协议与通用中间件。
package router

import (
    "context"
    resp "socialcontact/internal/common/response"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
)

type Module interface {
    Mount(api *gin.RouterGroup)
}

// NewEngine 创建基础 Gin 引擎并开启默认 CORS。
func NewEngine() (*gin.Engine, error) {
    r := gin.New()
    r.Use(cors.Default())
    return r, nil
}

// MountModules 将所有模块统一挂载到 /api 前缀下。
func MountModules(eng *gin.Engine, modules ...Module) {
    api := eng.Group("/api")
    for _, m := range modules {
        m.Mount(api)
    }
}

// TokenVerifier 抽象 token 校验能力，供中间件使用。
type TokenVerifier interface {
    VerifyToken(ctx context.Context, token string) (uint, error)
}

// AuthMiddleware 通用鉴权中间件，解析并校验 Authorization: Bearer token。
func AuthMiddleware(verifier TokenVerifier) gin.HandlerFunc {
    return func(ctx *gin.Context) {
        tokenString := ctx.GetHeader("Authorization")
        if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
            tokenString = tokenString[7:]
        } else {
            resp.WriteAppError(ctx, resp.Unauthorized("missing token"))
            return
        }
        userID, err := verifier.VerifyToken(ctx.Request.Context(), tokenString)
        if err != nil {
            resp.WriteAppError(ctx, resp.Unauthorized("invalid token"))
            return
        }
        ctx.Set("userID", userID)
        ctx.Set("token", tokenString)
        ctx.Next()
    }
}

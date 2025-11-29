// Package server 提供 HTTP 服务构建与路由装配。
package server

import (
	"net/http"
	"time"

	"socialcontact/internal/conf"
	"socialcontact/internal/router"

	adapterHttp "github.com/MCCodingMan/TraceBuddy/pkg/adapters/http"
	tbLogger "github.com/MCCodingMan/TraceBuddy/pkg/adapters/logger"
	tbStorage "github.com/MCCodingMan/TraceBuddy/pkg/adapters/storage"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// NewHTTPServer 根据配置创建 HTTP 服务器，并挂载所有模块路由。
func NewHTTPServer(c *conf.Server, tb *conf.TraceBuddy, log *zap.Logger, opt *Options) *http.Server {
    eng, _ := router.NewEngine()

    eng.Use(gin.Recovery())
    eng.Use(func(ctx *gin.Context) {
        log.Info("Incoming request", zap.String("path", ctx.Request.URL.Path), zap.String("method", ctx.Request.Method))
        ctx.Next()
    })

    var asyncLoggerClose func()
    if tb != nil && tb.Enable {
        if tb.BufferSize <= 0 { tb.BufferSize = 1000 }
        if repo, err := tbStorage.NewPostgresRepository(tb.PostgresDSN); err == nil {
            asyncLogger := tbLogger.NewAsyncLogger(repo, tb.BufferSize)
            mw := adapterHttp.NewLogMiddleware(asyncLogger)
            eng.Use(mw.Handler())
            asyncLoggerClose = asyncLogger.Close
        }
        // always attach minimal postgres logger
        eng.Use(NewPgLogMiddleware(tb.PostgresDSN))
    }

    router.MountModules(eng, opt.UserHandler, opt.PostHandler, opt.CommentHandler, opt.InteractionHandler)

    t, err := time.ParseDuration(c.Http.Timeout)
    if err != nil {
        t = 1 * time.Second
    }
    srv := &http.Server{
        Addr:         c.Http.Addr,
        Handler:      eng,
        ReadTimeout:  t,
        WriteTimeout: t,
    }
    if asyncLoggerClose != nil {
        srv.RegisterOnShutdown(asyncLoggerClose)
    }
    return srv
}

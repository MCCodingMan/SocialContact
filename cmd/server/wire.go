//go:build wireinject
// +build wireinject

// Package main 定义 Wire 注入入口。
package main

import (
    "net/http"
    "socialcontact/internal/conf"
    "socialcontact/internal/data"
    "socialcontact/internal/logger"
    "socialcontact/internal/server"
    "socialcontact/internal/service"
    "socialcontact/internal/router"

    "github.com/google/wire"
)

// initApp 使用 Wire 组装依赖，构建 HTTP 服务。
func initApp(*conf.Server, *conf.Data, *conf.Log, *conf.Auth, *conf.TraceBuddy) (*http.Server, error) {
    panic(wire.Build(
        data.ProviderSet, service.ProviderSet, server.ProviderSet, logger.ProviderSet,
        wire.Bind(new(router.TokenVerifier), new(*service.AuthService)),
    ))
}

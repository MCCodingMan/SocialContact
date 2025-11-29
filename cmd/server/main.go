// Package main 为应用入口，负责配置加载与服务启动/优雅关闭。
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"socialcontact/internal/conf"
	"syscall"
	"time"
)

// main 启动 HTTP 服务并监听退出信号，进行优雅关闭。
func main() {
    c, err := conf.Load("configs/config.yaml")
    if err != nil {
        panic(err)
    }

    app, err := initApp(c.Server, c.Data, c.Log, c.Auth, c.TraceBuddy)
	if err != nil {
		panic(err)
	}

    go func() {
        if err := app.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("listen: %s\n", err)
        }
    }()

    // 等待中断信号并在 5 秒超时内优雅关闭服务
	quit := make(chan os.Signal, 1)
    // kill（无参数）默认发送 syscall.SIGTERM
    // kill -2 发送 syscall.SIGINT
    // kill -9 发送 syscall.SIGKILL（无法捕获，无需添加）
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := app.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}
	log.Println("Server exiting")
}

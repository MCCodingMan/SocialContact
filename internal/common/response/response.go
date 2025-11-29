// Package common 提供通用的响应封装等工具。
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Resp struct {
    Code int         `json:"code"`
    Msg  string      `json:"msg"`
    Data interface{} `json:"data"`
}

// OK 返回标准成功响应，状态码为 200。
func OK(ctx *gin.Context, data interface{}) {
    ctx.JSON(http.StatusOK, Resp{Code: http.StatusOK, Msg: "success", Data: data})
}

// OKMsg 返回带自定义消息的成功响应。
func OKMsg(ctx *gin.Context, msg string, data interface{}) {
    ctx.JSON(http.StatusOK, Resp{Code: http.StatusOK, Msg: msg, Data: data})
}

// Err 返回错误响应，状态码与消息由调用方指定。
func Err(ctx *gin.Context, status int, msg string) {
    ctx.JSON(status, Resp{Code: status, Msg: msg, Data: nil})
}

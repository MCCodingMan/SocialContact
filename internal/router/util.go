package router

import (
    "strconv"
    "github.com/gin-gonic/gin"
)

func parsePageParams(ctx *gin.Context, defNum, defSize, maxSize int) (int, int) {
    pn := defNum
    ps := defSize
    if v := ctx.Query("pageNum"); v != "" {
        if n, err := strconv.Atoi(v); err == nil && n > 0 { pn = n }
    }
    if v := ctx.Query("pageSize"); v != "" {
        if n, err := strconv.Atoi(v); err == nil && n > 0 { ps = n }
    }
    if maxSize > 0 && ps > maxSize { ps = maxSize }
    return pn, ps
}

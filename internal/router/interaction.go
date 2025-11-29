package router

import (
    "strconv"
    resp "socialcontact/internal/common/response"
    "socialcontact/internal/service"
    "github.com/gin-gonic/gin"
)

type InteractionRouter struct {
    svc *service.InteractionService
    verifier TokenVerifier
}

func NewInteractionRouter(svc *service.InteractionService, verifier TokenVerifier) *InteractionRouter { return &InteractionRouter{svc: svc, verifier: verifier} }

func (r *InteractionRouter) Mount(api *gin.RouterGroup) {
    v1 := api.Group("/v1")
    auth := v1.Group("/")
    auth.Use(AuthMiddleware(r.verifier))
    auth.POST("/posts/:id/like", r.Like)
    auth.DELETE("/posts/:id/like", r.Unlike)
    auth.POST("/posts/:id/favorite", r.Favorite)
    auth.DELETE("/posts/:id/favorite", r.Unfavorite)
}

func (r *InteractionRouter) Like(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    if err := r.svc.Like(ctx, uint(id), userID); err != nil { resp.WriteAppError(ctx, resp.Business("like failed")); return }
    resp.OKMsg(ctx, "success", nil)
}

func (r *InteractionRouter) Unlike(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    if err := r.svc.Unlike(ctx, uint(id), userID); err != nil { resp.WriteAppError(ctx, resp.Business("unlike failed")); return }
    resp.OKMsg(ctx, "success", nil)
}

func (r *InteractionRouter) Favorite(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    if err := r.svc.Favorite(ctx, uint(id), userID); err != nil { resp.WriteAppError(ctx, resp.Business("favorite failed")); return }
    resp.OKMsg(ctx, "success", nil)
}

func (r *InteractionRouter) Unfavorite(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    if err := r.svc.Unfavorite(ctx, uint(id), userID); err != nil { resp.WriteAppError(ctx, resp.Business("unfavorite failed")); return }
    resp.OKMsg(ctx, "success", nil)
}

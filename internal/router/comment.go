package router

import (
	resp "socialcontact/internal/common/response"
	"socialcontact/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentRouter struct {
    commentSvc *service.CommentService
    verifier TokenVerifier
}

func NewCommentRouter(commentSvc *service.CommentService, verifier TokenVerifier) *CommentRouter {
    return &CommentRouter{commentSvc: commentSvc, verifier: verifier}
}

func (r *CommentRouter) Mount(api *gin.RouterGroup) {
    v1 := api.Group("/v1")
    v1.GET("/posts/:id/comments", r.ListRoot)
    v1.GET("/comments/:id/replies", r.ListReplies)
    auth := v1.Group("/")
    auth.Use(AuthMiddleware(r.verifier))
    auth.POST("/posts/:id/comments", r.CreateRoot)
    auth.POST("/comments/:id/replies", r.CreateReply)
}

func (r *CommentRouter) ListRoot(ctx *gin.Context) {
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    pn, ps := parsePageParams(ctx, 1, 10, 100)
    list, err := r.commentSvc.ListRoot(ctx, uint(id), pn, ps)
    if err != nil { resp.WriteAppError(ctx, resp.Business("list failed")); return }
    resp.OK(ctx, list)
}

func (r *CommentRouter) ListReplies(ctx *gin.Context) {
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    pn, ps := parsePageParams(ctx, 1, 10, 100)
    list, err := r.commentSvc.ListReplies(ctx, uint(id), pn, ps)
    if err != nil { resp.WriteAppError(ctx, resp.Business("list failed")); return }
    resp.OK(ctx, list)
}

func (r *CommentRouter) CreateRoot(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    var req struct { Content string `json:"content"` }
    if err := ctx.ShouldBindJSON(&req); err != nil { resp.WriteAppError(ctx, resp.InvalidParam(err.Error())); return }
    cid, err := r.commentSvc.CreateRoot(ctx, uint(id), userID, req.Content)
    if err != nil { resp.WriteAppError(ctx, resp.Business("create failed")); return }
    resp.OK(ctx, gin.H{"id": cid})
}

func (r *CommentRouter) CreateReply(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
    var req struct { Content string `json:"content"` }
    if err := ctx.ShouldBindJSON(&req); err != nil { resp.WriteAppError(ctx, resp.InvalidParam(err.Error())); return }
    cid, err := r.commentSvc.CreateReply(ctx, uint(id), userID, req.Content)
    if err != nil {
        msg := err.Error()
        if msg == "forbidden" { resp.WriteAppError(ctx, resp.Business("forbidden")); return }
        if msg == "not found" { resp.WriteAppError(ctx, resp.NotFound("not_found")); return }
        resp.WriteAppError(ctx, resp.Business("create failed")); return
    }
    resp.OK(ctx, gin.H{"id": cid})
}

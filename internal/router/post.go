package router

import (
	resp "socialcontact/internal/common/response"
	"socialcontact/internal/service"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type PostRouter struct {
    postSvc *service.PostService
    verifier TokenVerifier
    limiter *service.LimitService
}

func NewPostRouter(postSvc *service.PostService, verifier TokenVerifier, limiter *service.LimitService) *PostRouter {
    return &PostRouter{postSvc: postSvc, verifier: verifier, limiter: limiter}
}

func (r *PostRouter) Mount(api *gin.RouterGroup) {
    v1 := api.Group("/v1")
    v1.GET("/posts", r.List)
    v1.GET("/posts/:id", r.Detail)

    auth := v1.Group("/")
    auth.Use(AuthMiddleware(r.verifier))
    auth.POST("/posts", r.Create)
}

func (r *PostRouter) Create(ctx *gin.Context) {
    userID := ctx.MustGet("userID").(uint)
    allow, _ := r.limiter.Allow(ctx, "rl:post:"+ctx.ClientIP(), 10, 1*time.Minute)
    if !allow { resp.WriteAppError(ctx, resp.RateLimited("rate_limited")); return }
    var req service.CreatePostReq
    if err := ctx.ShouldBindJSON(&req); err != nil { resp.WriteAppError(ctx, resp.InvalidParam(err.Error())); return }
    req.UserID = userID
    id, status, err := r.postSvc.CreatePost(ctx, &req)
    if err != nil { resp.WriteAppError(ctx, resp.Business("create failed")); return }
    resp.OK(ctx, gin.H{"id": id, "status": status})
}

func (r *PostRouter) List(ctx *gin.Context) {
    pageNum, pageSize := parsePageParams(ctx, 1, 10, 100)
    items, err := r.postSvc.ListApproved(ctx, pageNum, pageSize)
    if err != nil { resp.WriteAppError(ctx, resp.Business("list failed")); return }
    resp.OK(ctx, items)
}

func (r *PostRouter) Detail(ctx *gin.Context) {
    idStr := ctx.Param("id")
    id, _ := strconv.ParseUint(idStr, 10, 64)
    _ = r.postSvc.IncrementView(ctx, uint(id))
    d, err := r.postSvc.GetDetail(ctx, uint(id))
    if err != nil { resp.WriteAppError(ctx, resp.Business("detail failed")); return }
    if d == nil { resp.WriteAppError(ctx, resp.NotFound("not_found")); return }
    resp.OK(ctx, gin.H{
        "id": d.Post.ID,
        "user": gin.H{"id": d.Post.UserID},
        "created_at": d.Post.CreatedAt,
        "content": d.Post.Content,
        "media": d.Media,
        "links": d.Links,
        "stats": gin.H{"views": d.Stats.Views, "likes": d.Stats.Likes, "favorites": d.Stats.Favorites, "comments": d.Stats.Comments},
    })
}

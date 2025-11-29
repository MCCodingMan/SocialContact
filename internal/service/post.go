package service

import (
	"context"
	"errors"
	"socialcontact/internal/data"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type PostService struct {
    posts  data.PostRepo
    media  data.MediaRepo
    links  data.LinkRepo
    inter  data.InteractionRepo
    stats  data.StatsRepo
    data   *data.Data
    reviewer ReviewService
}

func NewPostService(posts data.PostRepo, media data.MediaRepo, links data.LinkRepo, inter data.InteractionRepo, stats data.StatsRepo, d *data.Data, reviewer ReviewService) *PostService {
    return &PostService{posts: posts, media: media, links: links, inter: inter, stats: stats, data: d, reviewer: reviewer}
}

type CreatePostReq struct {
    UserID  uint   `json:"-"`
    Content string `json:"content"`
    Media   []struct {
        Type     string  `json:"type"`
        Url      string  `json:"url"`
        CoverUrl string  `json:"cover_url"`
        Width    int     `json:"width"`
        Height   int     `json:"height"`
        Duration float64 `json:"duration"`
        Order    int     `json:"order"`
        Size     int     `json:"size"`
        Mime     string  `json:"mime"`
        Hash     string  `json:"hash"`
    } `json:"media"`
    Links []struct {
        Type string `json:"type"`
        Url  string `json:"url"`
    } `json:"links"`
}

type PostListItem struct {
    ID        uint
    UserID    uint
    CreatedAt time.Time
    Excerpt   string
    CoverType string
    CoverUrl  string
    Views     int64
    Likes     int64
    Favorites int64
    Comments  int64
}

type PostDetail struct {
    Post   *data.Post
    Media  []data.Media
    Links  []data.PostLink
    Stats  struct { Views, Likes, Favorites, Comments int64 }
}

func (s *PostService) CreatePost(ctx context.Context, req *CreatePostReq) (uint, string, error) {
    if strings.TrimSpace(req.Content) == "" {
        return 0, "", errors.New("invalid content")
    }
    p := &data.Post{UserID: req.UserID, Content: req.Content, Status: string(data.PostPending)}
    if err := s.posts.Create(ctx, p); err != nil { return 0, "", err }
    _ = s.media.CreateBatch(ctx, s.buildMediaItems(p.ID, req))
    _ = s.links.CreateBatch(ctx, s.buildLinkItems(p.ID, req))
    if s.reviewer != nil {
        go func(id uint) {
            st := s.reviewer.Review(id, p.Content)
            _ = s.posts.UpdateStatus(context.Background(), id, st)
        }(p.ID)
    } else {
        _ = s.posts.UpdateStatus(ctx, p.ID, data.PostApproved)
    }
    return p.ID, string(data.PostPending), nil
}

func (s *PostService) ListApproved(ctx context.Context, pageNum, pageSize int) ([]PostListItem, error) {
    posts, err := s.posts.ListApproved(ctx, pageNum, pageSize)
    if err != nil { return nil, err }
    res := make([]PostListItem, 0, len(posts))
    for _, p := range posts {
        lc, fc, cc, _ := s.inter.CountStats(ctx, p.ID)
        var v int64
        if s.data.RDB() != nil {
            v, _ = s.data.RDB().Get(ctx, s.viewKey(p.ID)).Int64()
        }
        ms, _ := s.media.ListByPostID(ctx, p.ID)
        ct, cu := s.coverFromMedia(ms)
        res = append(res, PostListItem{ID: p.ID, UserID: p.UserID, CreatedAt: p.CreatedAt, Excerpt: s.excerpt(p.Content, 60), CoverType: ct, CoverUrl: cu, Views: v, Likes: lc, Favorites: fc, Comments: cc})
    }
    return res, nil
}

func (s *PostService) GetDetail(ctx context.Context, id uint) (*PostDetail, error) {
    p, err := s.posts.GetByID(ctx, id)
    if err != nil { return nil, err }
    if p == nil { return nil, nil }
    ms, _ := s.media.ListByPostID(ctx, id)
    ls, _ := s.links.ListByPostID(ctx, id)
    lc, fc, cc, _ := s.inter.CountStats(ctx, id)
    var v int64
    if s.data.RDB() != nil { v, _ = s.data.RDB().Get(ctx, s.viewKey(id)).Int64() }
    d := &PostDetail{Post: p, Media: ms, Links: ls}
    d.Stats.Views = v
    d.Stats.Likes = lc
    d.Stats.Favorites = fc
    d.Stats.Comments = cc
    return d, nil
}

func (s *PostService) IncrementView(ctx context.Context, id uint) error {
    if s.data.RDB() == nil { return nil }
    return s.data.RDB().Incr(ctx, s.viewKey(id)).Err()
}

func (s *PostService) viewKey(id uint) string { return "post:" + strconv.FormatUint(uint64(id), 10) + ":views" }

func (s *PostService) excerpt(sx string, max int) string {
    if utf8.RuneCountInString(sx) <= max { return sx }
    r := []rune(sx)
    return string(r[:max]) + "..."
}

func (s *PostService) isHTTP(u string) bool {
    return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}

func (s *PostService) buildMediaItems(postID uint, req *CreatePostReq) []data.Media {
    if len(req.Media) == 0 { return nil }
    items := make([]data.Media, 0, len(req.Media))
    for _, m := range req.Media {
        if !s.isHTTP(m.Url) { continue }
        items = append(items, data.Media{PostID: postID, Type: m.Type, Url: m.Url, CoverUrl: m.CoverUrl, Width: m.Width, Height: m.Height, Duration: m.Duration, Order: m.Order, Size: m.Size, Mime: m.Mime, Hash: m.Hash})
    }
    return items
}

func (s *PostService) buildLinkItems(postID uint, req *CreatePostReq) []data.PostLink {
    if len(req.Links) == 0 { return nil }
    allowed := map[string]struct{}{"product": {}, "article": {}, "other": {}}
    items := make([]data.PostLink, 0, len(req.Links))
    for _, l := range req.Links {
        if !s.isHTTP(l.Url) { continue }
        if _, ok := allowed[l.Type]; !ok { continue }
        items = append(items, data.PostLink{PostID: postID, Type: l.Type, Url: l.Url, IsValid: true})
    }
    return items
}

func (s *PostService) coverFromMedia(ms []data.Media) (string, string) {
    if len(ms) == 0 { return "", "" }
    t := ms[0].Type
    if t == string(data.MediaImage) { return t, ms[0].Url }
    return t, ms[0].CoverUrl
}
 

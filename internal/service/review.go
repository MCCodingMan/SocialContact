package service

import (
	"socialcontact/internal/data"
	"strings"
)

type ReviewService interface {
    Review(postID uint, content string) data.PostStatus
}

type SimpleReview struct { Banned []string }

func NewSimpleReview() *SimpleReview { 
    return &SimpleReview{Banned: []string{"违禁", "不当", "涉黄", "涉政"}}
}

func (r *SimpleReview) Review(postID uint, content string) data.PostStatus {
    c := strings.ToLower(content)
    for _, w := range r.Banned {
        if w == "" { continue }
        if strings.Contains(c, strings.ToLower(w)) { return data.PostRejected }
    }
    return data.PostApproved
}

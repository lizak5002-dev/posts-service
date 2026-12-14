package postsinfoprocessor

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
)

type postService interface {
	UpsertPostInfo(ctx context.Context, postsInfos []*models.PostInfo) error
}

type PostsInfoProcessor struct {
	postService postService
}

func NewPostsInfoProcessor(postService postService) *PostsInfoProcessor {
	return &PostsInfoProcessor{
		postService: postService,
	}
}

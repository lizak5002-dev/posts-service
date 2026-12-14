package postsserviceapi

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
)

type postService interface {
	GetPostInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PostInfo, error)
	UpsertPostInfo(ctx context.Context, postInfos []*models.PostInfo) error
	GetCommentInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.CommentInfo, error)
	UpsertCommentInfo(ctx context.Context, commentInfos []*models.CommentInfo) error
}

// PostServiceAPI реализует grpc PostsServiceServer
type PostServiceAPI struct {
	posts_api.UnimplementedPostsServiceServer
	postService postService
}

func NewPostServiceAPI(postService postService) *PostServiceAPI {
	return &PostServiceAPI{
		postService: postService,
	}
}

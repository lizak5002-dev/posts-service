package postsserviceapi

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
)

func (api *PostServiceAPI) UpsertCommentInfos(ctx context.Context, req *posts_api.GetCommentInfoUpsertRequest) (*posts_api.GetCommentInfoUpsertResponse, error) {
	comments := make([]*models.CommentInfo, 0, len(req.Comments))
	for _, c := range req.Comments {
		comments = append(comments, &models.CommentInfo{
			PostID:   c.PostId,
			AuthorID: c.AuthorId,
			Content:  c.Content,
		})
	}

	if err := api.postService.UpsertCommentInfo(ctx, comments); err != nil {
		return nil, err
	}

	return &posts_api.GetCommentInfoUpsertResponse{}, nil
}

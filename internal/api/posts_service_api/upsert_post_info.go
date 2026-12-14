package postsserviceapi

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
	proto_models "github.com/lizak5002-dev/posts-service/internal/pb/models"
	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
	"github.com/samber/lo"
)

func (p *PostServiceAPI) UpsertPostInfos(ctx context.Context, req *posts_api.GetPostInfoUpsertRequest) (*posts_api.GetPostInfoUpsertResponse, error) {
	err := p.postService.UpsertPostInfo(ctx, mapPostInfo(req.Posts))
	if err != nil {
		return &posts_api.GetPostInfoUpsertResponse{}, err
	}
	return &posts_api.GetPostInfoUpsertResponse{}, nil
}

func mapPostInfo(postInfo []*proto_models.PostsUpsertModel) []*models.PostInfo {
	return lo.Map(postInfo, func(p *proto_models.PostsUpsertModel, _ int) *models.PostInfo {
		return &models.PostInfo{
			Title:    p.Title,
			Content:  p.Content,
			AuthorID: p.AuthorId,
		}
	})
}

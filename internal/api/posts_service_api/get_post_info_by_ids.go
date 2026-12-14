package postsserviceapi

import (
	"context"
	"log"
	"time"

	"github.com/lizak5002-dev/posts-service/internal/models"
	proto_models "github.com/lizak5002-dev/posts-service/internal/pb/models"
	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
	"github.com/samber/lo"
)

func (p *PostServiceAPI) GetPostInfoByIDs(ctx context.Context, req *posts_api.GetPostInfoByIDsRequest) (*posts_api.GetPostInfoByIDsResponse, error) {
	log.Printf("Received request with IDs: %v", req.Ids)

	response, err := p.postService.GetPostInfoByIDs(ctx, req.Ids)
	if err != nil {
		return &posts_api.GetPostInfoByIDsResponse{}, err
	}
	return &posts_api.GetPostInfoByIDsResponse{PostInfos: mapPostInfoByResponse(response)}, nil
}

func mapPostInfoByResponse(postInfo []*models.PostInfo) []*proto_models.PostsInfoModel {
	return lo.Map(postInfo, func(p *models.PostInfo, _ int) *proto_models.PostsInfoModel {
		return &proto_models.PostsInfoModel{
			Id:        p.ID,
			AuthorId:  p.AuthorID,
			Title:     p.Title,
			Content:   p.Content,
			CreatedAt: p.CreatedAt.Format(time.RFC3339),
		}
	})
}

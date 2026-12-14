package postsserviceapi

import (
	"context"
	"time"

	pbmodels "github.com/lizak5002-dev/posts-service/internal/pb/models"
	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
)

func (api *PostServiceAPI) GetCommentInfoByIDs(ctx context.Context, req *posts_api.GetCommentInfoByIDsRequest) (*posts_api.GetCommentInfoByIDsResponse, error) {
	ids := make([]uint64, 0, len(req.Ids))
	for _, id := range req.Ids {
		ids = append(ids, id)
	}

	comments, err := api.postService.GetCommentInfoByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	pbComments := make([]*pbmodels.CommentsInfoModel, 0, len(comments))
	for _, c := range comments {
		pbComments = append(pbComments, &pbmodels.CommentsInfoModel{
			Id:        c.ID,
			PostId:    c.PostID,
			AuthorId:  c.AuthorID,
			Content:   c.Content,
			CreatedAt: c.CreatedAt.Format(time.RFC3339),
		})
	}

	return &posts_api.GetCommentInfoByIDsResponse{
		CommentInfos: pbComments,
	}, nil
}

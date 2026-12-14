package postsService

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
)

func (s *PostService) GetCommentInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.CommentInfo, error) {
	return s.postStorage.GetCommentInfoByIDs(ctx, IDs)
}

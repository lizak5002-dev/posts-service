package postsService

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
)

func (s *PostService) GetPostInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PostInfo, error) {
	return s.postStorage.GetPostInfoByIDs(ctx, IDs)
}

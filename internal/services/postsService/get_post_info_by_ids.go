package postsService

import (
	"context"
	"fmt"

	"github.com/lizak5002-dev/posts-service/internal/models"
)

func (s *PostService) GetPostInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PostInfo, error) {
	key := fmt.Sprintf("posts:%v", IDs)
	var cached []*models.PostInfo
	if ok, _ := s.redisStorage.Get(ctx, key, &cached); ok {
		return cached, nil
	}

	posts, err := s.postStorage.GetPostInfoByIDs(ctx, IDs)
	if err != nil {
		return nil, err
	}

	_ = s.redisStorage.Set(ctx, key, posts)
	return posts, nil
}

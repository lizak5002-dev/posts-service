package bootstrap

import (
	"context"

	"github.com/lizak5002-dev/posts-service/config"
	"github.com/lizak5002-dev/posts-service/internal/producer"
	"github.com/lizak5002-dev/posts-service/internal/services/postsService"
	"github.com/lizak5002-dev/posts-service/internal/storage/pgstorage"
)

func InitPostService(storage *pgstorage.PGstorage, commentProducer *producer.CommentCreatedProducer, cfg *config.Config) *postsService.PostService {

	return postsService.NewPostService(context.Background(), storage, commentProducer, cfg.PostServiceSettings.MinTitleLen, cfg.PostServiceSettings.MaxTitleLen,
		cfg.PostServiceSettings.MinCommentLen, cfg.PostServiceSettings.MaxCommentLen)
}

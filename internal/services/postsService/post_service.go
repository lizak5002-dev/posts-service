package postsService

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/lizak5002-dev/posts-service/internal/producer"
)

type PostStorage interface {
	GetPostInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PostInfo, error)
	UpsertPostInfo(ctx context.Context, postInfos []*models.PostInfo) error
	GetCommentInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.CommentInfo, error)
	UpsertCommentInfo(ctx context.Context, commentInfos []*models.CommentInfo) error
}

type CommentProducer interface {
	Publish(ctx context.Context, event producer.CommentCreatedEvent) error
}

type RedisStorage interface {
	Get(ctx context.Context, key string, dest interface{}) (bool, error)
	Set(ctx context.Context, key string, value interface{}) error
	Delete(ctx context.Context, key string) error
}

type PostService struct {
	postStorage     PostStorage
	commentProducer CommentProducer
	redisStorage    RedisStorage
	minTitleLen     int
	maxTitleLen     int
	minCommentLen   int
	maxCommentLen   int
}

func NewPostService(ctx context.Context, postStorage PostStorage, commentProducer CommentProducer, redisStorage RedisStorage, minTitleLen, maxTitleLen, minCommentLen, maxCommentLen int) *PostService {
	return &PostService{
		postStorage:     postStorage,
		commentProducer: commentProducer,
		redisStorage:    redisStorage,
		minTitleLen:     minTitleLen,
		maxTitleLen:     maxTitleLen,
		minCommentLen:   minCommentLen,
		maxCommentLen:   maxCommentLen,
	}
}

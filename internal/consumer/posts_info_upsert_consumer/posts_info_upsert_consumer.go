package postsinfoupsertconsumer

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
)

type postsInfoProcessor interface {
	Handle(ctx context.Context, postsInfo *models.PostInfo) error
}

type PostInfoUpsertConsumer struct {
	postsInfoProcessor postsInfoProcessor
	kafkaBroker        []string
	topicName          string
}

func NewPostInfoUpsertConsumer(postsInfoProcessor postsInfoProcessor, kafkaBroker []string, topicName string) *PostInfoUpsertConsumer {
	return &PostInfoUpsertConsumer{
		postsInfoProcessor: postsInfoProcessor,
		kafkaBroker:        kafkaBroker,
		topicName:          topicName,
	}
}

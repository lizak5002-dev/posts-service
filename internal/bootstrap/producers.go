package bootstrap

import (
	"fmt"

	"github.com/lizak5002-dev/posts-service/config"
	"github.com/lizak5002-dev/posts-service/internal/producer"
)

func InitCommentCreatedProducer(cfg *config.Config) *producer.CommentCreatedProducer {
	brokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return producer.NewCommentCreatedProducer(brokers, cfg.Kafka.CommentCreatedTopicName)
}

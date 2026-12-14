package producer

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/segmentio/kafka-go"
)

type CommentCreatedEvent struct {
	CommentID uint64 `json:"comment_id"`
	PostID    uint64 `json:"post_id"`
	AuthorID  uint64 `json:"author_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type CommentCreatedProducer struct {
	writer *kafka.Writer
}

func NewCommentCreatedProducer(brokers []string, topic string) *CommentCreatedProducer {
	return &CommentCreatedProducer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *CommentCreatedProducer) Publish(ctx context.Context, event CommentCreatedEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatUint(event.PostID, 10)), // ключ = post_id
		Value: data,
	})
}

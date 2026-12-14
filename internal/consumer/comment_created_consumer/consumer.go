package commentcreatedconsumer

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/lizak5002-dev/posts-service/internal/producer"
	"github.com/lizak5002-dev/posts-service/internal/services/notificationService"
	"github.com/segmentio/kafka-go"
)

type CommentCreatedConsumer struct {
	reader  *kafka.Reader
	service *notificationService.NotificationService
}

func NewCommentCreatedConsumer(brokers []string, topic, groupID string, service *notificationService.NotificationService) *CommentCreatedConsumer {
	return &CommentCreatedConsumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		service: service,
	}
}

func (c *CommentCreatedConsumer) Consume(ctx context.Context) {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			slog.Error("failed to read message", "err", err)
			continue
		}

		var event producer.CommentCreatedEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			slog.Error("failed to unmarshal event", "err", err)
			continue
		}

		if err := c.service.HandleCommentCreated(ctx, event); err != nil {
			slog.Error("failed to handle comment.created", "err", err)
		}
	}
}

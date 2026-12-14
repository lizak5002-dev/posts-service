package postsinfoupsertconsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *PostInfoUpsertConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "PostService_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("PostInfoUpsertConsumer.consume error", "error", err.Error())
		}
		var postInfo *models.PostInfo
		err = json.Unmarshal(msg.Value, &postInfo)
		if err != nil {
			slog.Error("parce", "error", err)
			continue
		}
		err = c.postsInfoProcessor.Handle(ctx, postInfo)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}

}

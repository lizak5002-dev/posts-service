package producer

import "context"

type CommentProducer interface {
	Publish(ctx context.Context, event CommentCreatedEvent) error
}

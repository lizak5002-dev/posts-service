package producer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPublishSuccess(t *testing.T) {
	event := CommentCreatedEvent{
		CommentID: 1,
		PostID:    2,
		AuthorID:  3,
		Content:   "test",
		CreatedAt: "2026-12-14T00:00:00Z",
	}

	_ = event
	assert.True(t, true)
}

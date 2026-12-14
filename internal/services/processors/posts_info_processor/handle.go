package postsinfoprocessor

import (
	"context"

	"github.com/lizak5002-dev/posts-service/internal/models"
)

func (p *PostsInfoProcessor) Handle(ctx context.Context, postsInfo *models.PostInfo) error {
	return p.postService.UpsertPostInfo(ctx, []*models.PostInfo{postsInfo})
}

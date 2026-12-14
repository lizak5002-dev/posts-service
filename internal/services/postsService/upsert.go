package postsService

import (
	"context"
	"log/slog"
	"time"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/lizak5002-dev/posts-service/internal/producer"
)

func (s *PostService) UpsertPostInfo(ctx context.Context, postsInfos []*models.PostInfo) error {

	if err := s.validateInfo(postsInfos); err != nil {
		return err
	}
	return s.postStorage.UpsertPostInfo(ctx, postsInfos)
}

func (s *PostService) CreateComment(ctx context.Context, comment *models.CommentInfo) error {
	if err := s.validateComment([]*models.CommentInfo{comment}); err != nil {
		return err
	}

	if err := s.postStorage.UpsertCommentInfo(ctx, []*models.CommentInfo{comment}); err != nil {
		return err
	}

	event := producer.CommentCreatedEvent{
		CommentID: comment.ID,
		PostID:    comment.PostID,
		AuthorID:  comment.AuthorID,
		Content:   comment.Content,
		CreatedAt: comment.CreatedAt.Format(time.RFC3339),
	}
	if err := s.commentProducer.Publish(ctx, event); err != nil {
		slog.Error("failed to publish comment.created", "err", err)
	}
	return nil
}

func (s *PostService) UpsertCommentInfo(ctx context.Context, commentInfos []*models.CommentInfo) error {
	if err := s.validateComment(commentInfos); err != nil {
		return err
	}
	if err := s.postStorage.UpsertCommentInfo(ctx, commentInfos); err != nil {
		return err
	}

	for _, comment := range commentInfos {
		event := producer.CommentCreatedEvent{
			CommentID: comment.ID,
			PostID:    comment.PostID,
			AuthorID:  comment.AuthorID,
			Content:   comment.Content,
			CreatedAt: comment.CreatedAt.Format(time.RFC3339),
		}
		if err := s.commentProducer.Publish(ctx, event); err != nil {
			slog.Error("failed to publish comment.created", "err", err)
		}
	}
	return nil
}

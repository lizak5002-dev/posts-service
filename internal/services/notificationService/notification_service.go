package notificationService

import (
	"context"
	"fmt"

	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
	"github.com/lizak5002-dev/posts-service/internal/producer"
	"google.golang.org/grpc"
)

type NotificationStorage interface {
	CreateNotification(ctx context.Context, userID, postID, commentID uint64, message string) error
}

type PostsClient interface {
	GetPostInfoByIDs(ctx context.Context, req *posts_api.GetPostInfoByIDsRequest, opts ...grpc.CallOption) (*posts_api.GetPostInfoByIDsResponse, error)
}

type NotificationService struct {
	storage     NotificationStorage
	postsClient PostsClient
}

func NewNotificationService(storage NotificationStorage, postsClient PostsClient) *NotificationService {
	return &NotificationService{
		storage:     storage,
		postsClient: postsClient,
	}
}

func (s *NotificationService) HandleCommentCreated(ctx context.Context, event producer.CommentCreatedEvent) error {
	resp, err := s.postsClient.GetPostInfoByIDs(ctx, &posts_api.GetPostInfoByIDsRequest{
		Ids: []uint64{event.PostID},
	})
	if err != nil {
		return fmt.Errorf("failed to get post meta: %w", err)
	}
	if len(resp.PostInfos) == 0 {
		return nil
	}

	post := resp.PostInfos[0]
	message := fmt.Sprintf("Новый комментарий к посту «%s»", post.Title)

	return s.storage.CreateNotification(ctx, post.AuthorId, event.PostID, event.CommentID, message)
}

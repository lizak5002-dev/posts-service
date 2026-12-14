package bootstrap

import (
	"fmt"

	"github.com/lizak5002-dev/posts-service/config"
	commentcreatedconsumer "github.com/lizak5002-dev/posts-service/internal/consumer/comment_created_consumer"
	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
	"github.com/lizak5002-dev/posts-service/internal/services/notificationService"
	"github.com/lizak5002-dev/posts-service/internal/storage/notificationstorage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitNotificationStorage(cfg *config.Config) *notificationstorage.NotificationStorage {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	storage, err := notificationstorage.NewNotificationStorage(connString)
	if err != nil {
		panic(fmt.Sprintf("ошибка инициализации notification storage: %v", err))
	}
	return storage
}

func InitPostsGRPCClient(cfg *config.Config) posts_api.PostsServiceClient {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(fmt.Sprintf("ошибка подключения к posts-service: %v", err))
	}
	return posts_api.NewPostsServiceClient(conn)
}

func InitNotificationService(storage *notificationstorage.NotificationStorage, client posts_api.PostsServiceClient) *notificationService.NotificationService {
	return notificationService.NewNotificationService(storage, client)
}

func InitCommentCreatedConsumer(cfg *config.Config, service *notificationService.NotificationService) *commentcreatedconsumer.CommentCreatedConsumer {
	brokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return commentcreatedconsumer.NewCommentCreatedConsumer(brokers, cfg.Kafka.CommentCreatedTopicName, "notification-service-group", service)
}

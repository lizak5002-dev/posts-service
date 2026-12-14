package main

import (
	"context"
	"fmt"
	"os"

	"github.com/lizak5002-dev/posts-service/config"
	"github.com/lizak5002-dev/posts-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	notificationStorage := bootstrap.InitNotificationStorage(cfg)
	postsClient := bootstrap.InitPostsGRPCClient(cfg)
	notificationService := bootstrap.InitNotificationService(notificationStorage, postsClient)
	consumer := bootstrap.InitCommentCreatedConsumer(cfg, notificationService)

	consumer.Consume(context.Background())
}

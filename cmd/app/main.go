package main

import (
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
	redisStorage := bootstrap.InitRedisStorage(cfg)
	postsStorage := bootstrap.InitPGStorage(cfg)
	commentProducer := bootstrap.InitCommentCreatedProducer(cfg)
	postService := bootstrap.InitPostService(postsStorage, commentProducer, redisStorage, cfg)
	postsApi := bootstrap.InitPostServiceAPI(postService)

	bootstrap.AppRun(*postsApi)
}

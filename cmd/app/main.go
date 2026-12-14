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

	postsStorage := bootstrap.InitPGStorage(cfg)
	commentProducer := bootstrap.InitCommentCreatedProducer(cfg)
	postService := bootstrap.InitPostService(postsStorage, commentProducer, cfg)
	// postsInfoProcessor := bootstrap.InitPostsInfoProcessor(postService)
	// postsinfoupsertconsumer := bootstrap.InitPostInfoUpsertConsumer(cfg, postsInfoProcessor)
	postsApi := bootstrap.InitPostServiceAPI(postService)

	bootstrap.AppRun(*postsApi)
}

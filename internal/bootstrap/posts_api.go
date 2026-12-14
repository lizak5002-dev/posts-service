package bootstrap

import (
	server "github.com/lizak5002-dev/posts-service/internal/api/posts_service_api"
	"github.com/lizak5002-dev/posts-service/internal/services/postsService"
)

func InitPostServiceAPI(postService *postsService.PostService) *server.PostServiceAPI {
	return server.NewPostServiceAPI(postService)
}

package bootstrap

import (
	"fmt"
	"time"

	"github.com/lizak5002-dev/posts-service/config"
	"github.com/lizak5002-dev/posts-service/internal/storage/redisstorage"
)

func InitRedisStorage(cfg *config.Config) *redisstorage.RedisStorage {
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	return redisstorage.NewRedisStorage(addr, 60*time.Second)
}

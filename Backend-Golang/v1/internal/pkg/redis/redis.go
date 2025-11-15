package redis

import (
	"fmt"

	"github.com/PPunyapatt/Queue-System/v1/internal/pkg/config"
	"github.com/redis/go-redis/v9"
)

func InitRedis(cfg *config.AppConfig) *redis.Client {
	addr := fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.RedisPassword,
		DB:       0,
	})

	return rdb
}

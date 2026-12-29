package database

import (
	"context"
	"fmt"
	"starter/backend/internal/config"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	redis *redis.Client
}

func NewRedis(ctx context.Context, cfg *config.RedisConfig) (*Redis, error) {
	redisCfg, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis from connection string: %w", err)
	}
	redisCfg.ReadTimeout = cfg.RedisReadTimeout
	redisCfg.WriteTimeout = cfg.RedisWriteTimeout
	client := redis.NewClient(redisCfg)

	pingErr := client.Ping(ctx)
	if pingErr.Err() != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis ping error:%w", pingErr.Err())
	}
	return &Redis{
		redis: client,
	}, nil
}

func (r *Redis) Close() {
	if r != nil && r.redis != nil {
		_ = r.redis.Close()
	}
}

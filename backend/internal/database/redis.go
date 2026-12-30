package database

import (
	"context"
	"fmt"

	"github.com/Shivraj1712/Lattice.git/internal/config"

	"github.com/redis/go-redis/v9"
)

func NewRedis(ctx context.Context, cfg *config.RedisConfig) (*redis.Client, error) {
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
	return client, nil
}

func CloseRedis(r *redis.Client) {
	if r != nil {
		_ = r.Close()
	}
}

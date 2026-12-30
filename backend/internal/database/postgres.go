package database

import (
	"context"
	"fmt"

	"github.com/Shivraj1712/Lattice.git/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgres(ctx context.Context, cfg *config.PostgresConfig) (*pgxpool.Pool, error) {
	postgresCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse connection string: %w", err)
	}
	postgresCfg.MaxConns = cfg.PostgresMaxConns
	postgresCfg.MinConns = cfg.PostgresMinConns
	postgresCfg.MaxConnLifetime = cfg.PostgresMaxLifeTime
	postgresCfg.MaxConnIdleTime = cfg.PostgresMaxIdleTime
	pool, err := pgxpool.NewWithConfig(ctx, postgresCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool with the config: %w", err)
	}
	pingErr := pool.Ping(ctx)
	if pingErr != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres ping error:%w", pingErr)
	}
	return pool, nil
}

func Close(p *pgxpool.Pool) {
	if p != nil {
		p.Close()
	}
}

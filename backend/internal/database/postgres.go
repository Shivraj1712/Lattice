package database

import (
	"context"
	"fmt"
	"starter/backend/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	db *pgxpool.Pool
}

func NewPostgres(ctx context.Context, cfg *config.PostgresConfig) (*Postgres, error) {
	postgresCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return &Postgres{}, fmt.Errorf("failed to parse connection string: %w", err)
	}
	postgresCfg.MaxConns = cfg.PostgresMaxConns
	postgresCfg.MinConns = cfg.PostgresMinConns
	postgresCfg.MaxConnLifetime = cfg.PostgresMaxLifeTime
	postgresCfg.MaxConnIdleTime = cfg.PostgresMaxIdleTime
	pool, err := pgxpool.NewWithConfig(ctx, postgresCfg)
	if err != nil {
		return &Postgres{}, fmt.Errorf("failed to create connection pool with the config: %w", err)
	}
	pingErr := pool.Ping(ctx)
	if pingErr != nil {
		pool.Close()
		return &Postgres{}, fmt.Errorf("postgres ping error:%w", pingErr)
	}
	return &Postgres{db: pool}, nil
}

func (p *Postgres) Close() {
	if p != nil && p.db != nil {
		p.db.Close()
	}
}

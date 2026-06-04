package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dbConfig DBConfig) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dbConfig.DatabaseURL())
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = dbConfig.MaxConns
	cfg.MinConns = dbConfig.MinConns
	cfg.MaxConnLifetime = dbConfig.MaxConnLifetime
	cfg.HealthCheckPeriod = dbConfig.HealthCheckPeriod

	return pgxpool.NewWithConfig(ctx, cfg)
}

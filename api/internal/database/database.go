package database

import (
	"context"
	"tasks/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func Connect (ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	stringConn := cfg.DATABASE_URL

	pool, err := pgxpool.New(ctx, stringConn)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		return nil, err
	}

	return pool, nil
}

// NovoSqlx expõe o mesmo pool do pgx pela API do sqlx (via database/sql).
func NovoSqlx(pool *pgxpool.Pool) *sqlx.DB {
	return sqlx.NewDb(stdlib.OpenDBFromPool(pool), "pgx")
}

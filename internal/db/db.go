package db

import (
	"context"
	"fmt"

	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Open 创建 schema（若不存在）并返回应用连接池。
func Open(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	admin, err := pgx.Connect(ctx, cfg.DB.AdminDSN())
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	_, execErr := admin.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{cfg.DB.Schema}.Sanitize())
	_ = admin.Close(ctx)
	if execErr != nil {
		return nil, fmt.Errorf("创建 schema 失败: %w", execErr)
	}

	pool, err := pgxpool.New(ctx, cfg.DB.DSN())
	if err != nil {
		return nil, fmt.Errorf("建立连接池失败: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("数据库不可用: %w", err)
	}
	return pool, nil
}

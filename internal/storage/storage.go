package storage

import (
	"context"
	"time"
)

type Storage interface {
	GetRequestCount(ctx context.Context, key string) (int, error)
	IncrementRequestCount(ctx context.Context, key string, expiration time.Duration) error
	IsBlocked(ctx context.Context, key string) (bool, error)
	BlockKey(ctx context.Context, key string, duration time.Duration) error
	GetRemainingTime(ctx context.Context, key string) (time.Duration, error)

	// Close fecha a conexão de armazenamento
	Close() error
}

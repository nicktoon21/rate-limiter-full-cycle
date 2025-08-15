package storage

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(host, port, password string, db int) (*RedisStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("falha ao conectar ao Redis: %w", err)
	}

	return &RedisStorage{client: client}, nil
}

func (r *RedisStorage) GetRequestCount(ctx context.Context, key string) (int, error) {
	key = fmt.Sprintf("requests:%s", key)
	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("falha ao obter contagem de requisições: %w", err)
	}

	count, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("falha ao analisar contagem de requisições: %w", err)
	}

	return count, nil
}

func (r *RedisStorage) IncrementRequestCount(ctx context.Context, key string, expiration time.Duration) error {
	key = fmt.Sprintf("requests:%s", key)

	pipe := r.client.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, expiration)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("falha ao incrementar contagem de requisições: %w", err)
	}

	return nil
}

func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	key = fmt.Sprintf("blocked:%s", key)
	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("falha ao verificar se a chave está bloqueada: %w", err)
	}

	return exists > 0, nil
}

func (r *RedisStorage) BlockKey(ctx context.Context, key string, duration time.Duration) error {
	key = fmt.Sprintf("blocked:%s", key)
	err := r.client.Set(ctx, key, "blocked", duration).Err()
	if err != nil {
		return fmt.Errorf("falha ao bloquear chave: %w", err)
	}

	return nil
}

func (r *RedisStorage) GetRemainingTime(ctx context.Context, key string) (time.Duration, error) {
	key = fmt.Sprintf("blocked:%s", key)
	ttl, err := r.client.TTL(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("falha ao obter tempo restante: %w", err)
	}

	return ttl, nil
}

func (r *RedisStorage) Close() error {
	return r.client.Close()
}

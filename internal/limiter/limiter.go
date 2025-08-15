package limiter

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"rate-limiter/internal/storage"
)

type RateLimiter struct {
	storage storage.Storage
	config  RateLimitConfig
}

type RateLimitConfig struct {
	IPRequestsPerSecond       int
	IPBlockDurationSeconds    int
	TokenRequestsPerSecond    int
	TokenBlockDurationSeconds int
}

type RateLimitResult struct {
	Allowed      bool
	Remaining    int
	ResetTime    time.Time
	Blocked      bool
	BlockedUntil time.Time
}

func NewRateLimiter(storage storage.Storage, config RateLimitConfig) *RateLimiter {
	return &RateLimiter{
		storage: storage,
		config:  config,
	}
}

func (rl *RateLimiter) CheckRateLimit(ctx context.Context, req *http.Request) (*RateLimitResult, error) {
	ip := extractIP(req)

	apiKey := extractAPIKey(req)

	// Verificar se o IP está bloqueado
	if blocked, err := rl.storage.IsBlocked(ctx, ip); err != nil {
		return nil, fmt.Errorf("falha ao verificar status de bloqueio do IP: %w", err)
	} else if blocked {
		remainingTime, err := rl.storage.GetRemainingTime(ctx, ip)
		if err != nil {
			return nil, fmt.Errorf("falha ao obter tempo restante de bloqueio do IP: %w", err)
		}

		return &RateLimitResult{
			Allowed:      false,
			Blocked:      true,
			BlockedUntil: time.Now().Add(remainingTime),
		}, nil
	}

	// Verificar se a chave da API está bloqueada
	if apiKey != "" {
		if blocked, err := rl.storage.IsBlocked(ctx, apiKey); err != nil {
			return nil, fmt.Errorf("falha ao verificar status de bloqueio da chave da API: %w", err)
		} else if blocked {
			remainingTime, err := rl.storage.GetRemainingTime(ctx, apiKey)
			if err != nil {
				return nil, fmt.Errorf("falha ao obter tempo restante de bloqueio da chave da API: %w", err)
			}

			return &RateLimitResult{
				Allowed:      false,
				Blocked:      true,
				BlockedUntil: time.Now().Add(remainingTime),
			}, nil
		}
	}

	if apiKey != "" {
		return rl.checkTokenRateLimit(ctx, apiKey)
	}

	return rl.checkIPRateLimit(ctx, ip)
}

func (rl *RateLimiter) checkTokenRateLimit(ctx context.Context, apiKey string) (*RateLimitResult, error) {
	currentCount, err := rl.storage.GetRequestCount(ctx, apiKey)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter contagem de requisições do token: %w", err)
	}

	limit := rl.config.TokenRequestsPerSecond
	blockDuration := time.Duration(rl.config.TokenBlockDurationSeconds) * time.Second

	// Verificar se já atingiu o limite
	if currentCount >= limit {
		// Bloquear o token
		if err := rl.storage.BlockKey(ctx, apiKey, blockDuration); err != nil {
			return nil, fmt.Errorf("falha ao bloquear token: %w", err)
		}

		return &RateLimitResult{
			Allowed:      false,
			Remaining:    0,
			ResetTime:    time.Now().Add(blockDuration),
			Blocked:      true,
			BlockedUntil: time.Now().Add(blockDuration),
		}, nil
	}

	// Incrementar contagem de requisições
	if err := rl.storage.IncrementRequestCount(ctx, apiKey, time.Second); err != nil {
		return nil, fmt.Errorf("falha ao incrementar contagem de requisições do token: %w", err)
	}

	// Calcular requisições restantes após o incremento
	remaining := limit - (currentCount + 1)
	if remaining < 0 {
		remaining = 0
	}

	return &RateLimitResult{
		Allowed:   true,
		Remaining: remaining,
		ResetTime: time.Now().Add(time.Second),
		Blocked:   false,
	}, nil
}

func (rl *RateLimiter) checkIPRateLimit(ctx context.Context, ip string) (*RateLimitResult, error) {
	currentCount, err := rl.storage.GetRequestCount(ctx, ip)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter contagem de requisições do IP: %w", err)
	}

	limit := rl.config.IPRequestsPerSecond
	blockDuration := time.Duration(rl.config.IPBlockDurationSeconds) * time.Second

	// Verificar se já atingiu o limite
	if currentCount >= limit {
		if err := rl.storage.BlockKey(ctx, ip, blockDuration); err != nil {
			return nil, fmt.Errorf("falha ao bloquear IP: %w", err)
		}

		return &RateLimitResult{
			Allowed:      false,
			Remaining:    0,
			ResetTime:    time.Now().Add(blockDuration),
			Blocked:      true,
			BlockedUntil: time.Now().Add(blockDuration),
		}, nil
	}

	// Incrementar contagem de requisições
	if err := rl.storage.IncrementRequestCount(ctx, ip, time.Second); err != nil {
		return nil, fmt.Errorf("falha ao incrementar contagem de requisições do IP: %w", err)
	}

	// Calcular requisições restantes após o incremento
	remaining := limit - (currentCount + 1)
	if remaining < 0 {
		remaining = 0
	}

	return &RateLimitResult{
		Allowed:   true,
		Remaining: remaining,
		ResetTime: time.Now().Add(time.Second),
		Blocked:   false,
	}, nil
}

func extractIP(req *http.Request) string {
	// Verificar header X-Forwarded-For (para cenários de proxy)
	if forwardedFor := req.Header.Get("X-Forwarded-For"); forwardedFor != "" {
		ips := strings.Split(forwardedFor, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Verificar header X-Real-IP
	if realIP := req.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}

	if req.RemoteAddr != "" {
		if colonIndex := strings.LastIndex(req.RemoteAddr, ":"); colonIndex != -1 {
			return req.RemoteAddr[:colonIndex]
		}
		return req.RemoteAddr
	}

	return "unknown"
}

func extractAPIKey(req *http.Request) string {
	apiKey := req.Header.Get("API_KEY")
	if apiKey == "" {
		return ""
	}

	if after, ok := strings.CutPrefix(apiKey, "API_KEY: "); ok {
		apiKey = after
	}

	return strings.TrimSpace(apiKey)
}

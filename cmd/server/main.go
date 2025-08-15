package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"rate-limiter/config"
	"rate-limiter/internal/handlers"
	"rate-limiter/internal/limiter"
	"rate-limiter/internal/middleware"
	"rate-limiter/internal/storage"
)

func main() {
	// Carregar configuração
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Falha ao carregar configuração: %v", err)
	}

	// Inicializar storage Redis
	redisStorage, err := storage.NewRedisStorage(
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		log.Fatalf("Falha ao inicializar storage Redis: %v", err)
	}
	defer redisStorage.Close()

	// Inicializar rate limiter
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       cfg.RateLimit.IPRequestsPerSecond,
		IPBlockDurationSeconds:    cfg.RateLimit.IPBlockDurationSeconds,
		TokenRequestsPerSecond:    cfg.RateLimit.TokenRequestsPerSecond,
		TokenBlockDurationSeconds: cfg.RateLimit.TokenBlockDurationSeconds,
	})

	// Inicializar middleware do rate limiter
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware(rateLimiter)

	// Criar roteador
	r := chi.NewRouter()

	// Endpoint de health check (sem rate limiting)
	r.Get("/health", handlers.HealthHandler)

	// Rotas protegidas com rate limiting
	r.Group(func(r chi.Router) {
		r.Use(rateLimiterMiddleware.Handler)

		r.Get("/test", handlers.TestHandler)
		r.Get("/api/test", handlers.TestHandler)
	})

	// Criar servidor
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Iniciar servidor em uma goroutine
	go func() {
		log.Printf("Iniciando servidor na porta %s", cfg.Server.Port)
		log.Printf("Configuração do rate limiter:")
		log.Printf("  IP: %d requisições/segundo, duração do bloqueio: %d segundos",
			cfg.RateLimit.IPRequestsPerSecond, cfg.RateLimit.IPBlockDurationSeconds)
		log.Printf("  Token: %d requisições/segundo, duração do bloqueio: %d segundos",
			cfg.RateLimit.TokenRequestsPerSecond, cfg.RateLimit.TokenBlockDurationSeconds)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Falha ao iniciar servidor: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Desligando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Servidor forçado a desligar: %v", err)
	}

	log.Println("Servidor encerrado")
}

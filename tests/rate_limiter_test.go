package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"rate-limiter/internal/limiter"
	"rate-limiter/internal/middleware"
	"rate-limiter/internal/storage"
)

// Função para criar uma nova instância do Redis para cada teste
func newTestRedis(t *testing.T) *storage.RedisStorage {
	redisStorage, err := storage.NewRedisStorage("localhost", "6379", "", 0)
	if err != nil {
		t.Skipf("Redis não disponível, pulando teste: %v", err)
	}
	return redisStorage
}

func TestRateLimiter_IPBased(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Criar rate limiter com limites baixos para teste
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       2, // Apenas 2 requisições por segundo
		IPBlockDurationSeconds:    5, // Bloquear por 5 segundos
		TokenRequestsPerSecond:    100,
		TokenBlockDurationSeconds: 300,
	})

	// Criar middleware
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware(rateLimiter)

	// Criar handler de teste
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	// Envolver com middleware do rate limiter
	wrappedHandler := rateLimiterMiddleware.Handler(handler)

	// Deve retornar status 200 Success
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "192.168.1.1:12345"
	w1 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w1.Code)
	}

	// Deve retornar status 200 Success
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.1.1:12345"
	w2 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w2.Code)
	}

	// Deve retornar status 429 Too Many Requests
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.RemoteAddr = "192.168.1.1:12345"
	w3 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w3, req3)

	if w3.Code != http.StatusTooManyRequests {
		t.Errorf("Esperado status 429, obtido %d", w3.Code)
	}

	// Deve retornar mensagem de erro
	body := w3.Body.String()
	if !strings.Contains(body, "you have reached the maximum number of requests") {
		t.Errorf("Esperada mensagem de erro sobre limite de taxa, obtido: %s", body)
	}
}

func TestRateLimiter_TokenBased(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Criar rate limiter com limites baixos para teste
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       10,
		IPBlockDurationSeconds:    300,
		TokenRequestsPerSecond:    3, // Apenas 3 requisições por segundo
		TokenBlockDurationSeconds: 5, // Bloquear por 5 segundos
	})

	// Criar middleware
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware(rateLimiter)

	// Criar handler de teste
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	// Envolver com middleware do rate limiter
	wrappedHandler := rateLimiterMiddleware.Handler(handler)

	// Deve retornar status 200 Success
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "192.168.2.1:12345"
	req1.Header.Set("API_KEY", "test-token-123")
	w1 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w1.Code)
	}

	// Deve retornar status 200 Success
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.2.1:12345"
	req2.Header.Set("API_KEY", "test-token-123")
	w2 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w2.Code)
	}

	// Deve retornar status 200 Success
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.RemoteAddr = "192.168.2.1:12345"
	req3.Header.Set("API_KEY", "test-token-123")
	w3 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w3, req3)

	if w3.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w3.Code)
	}

	// Deve retornar status 429 Too Many Requests
	req4 := httptest.NewRequest("GET", "/test", nil)
	req4.RemoteAddr = "192.168.2.1:12345"
	req4.Header.Set("API_KEY", "test-token-123")
	w4 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w4, req4)

	if w4.Code != http.StatusTooManyRequests {
		t.Errorf("Esperado status 429, obtido %d", w4.Code)
	}

	// Deve retornar mensagem de erro
	body := w4.Body.String()
	if !strings.Contains(body, "you have reached the maximum number of requests") {
		t.Errorf("Esperada mensagem de erro sobre limite de taxa, obtido: %s", body)
	}
}

func TestRateLimiter_TokenOverridesIP(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Criar rate limiter onde token tem limite maior que IP
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       2, // IP limitado a 2 requisições por segundo
		IPBlockDurationSeconds:    5,
		TokenRequestsPerSecond:    5, // Token permite 5 requisições por segundo
		TokenBlockDurationSeconds: 5,
	})

	// Criar middleware
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware(rateLimiter)

	// Criar handler de teste
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	// Envolver com middleware do rate limiter
	wrappedHandler := rateLimiterMiddleware.Handler(handler)

	// Deve retornar status 200 Success
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.3.1:12345"
		req.Header.Set("API_KEY", "test-token-456")
		w := httptest.NewRecorder()

		wrappedHandler.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Requisição %d: Esperado status 200, obtido %d", i+1, w.Code)
		}
	}

	// Deve retornar status 429 Too Many Requests
	req6 := httptest.NewRequest("GET", "/test", nil)
	req6.RemoteAddr = "192.168.3.1:12345"
	req6.Header.Set("API_KEY", "test-token-456")
	w6 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w6, req6)

	if w6.Code != http.StatusTooManyRequests {
		t.Errorf("Esperado status 429, obtido %d", w6.Code)
	}
}

func TestRateLimiter_BlockDuration(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Criar rate limiter com duração de bloqueio curta para teste
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       1, // Apenas 1 requisição por segundo
		IPBlockDurationSeconds:    1, // Bloquear por apenas 1 segundo
		TokenRequestsPerSecond:    100,
		TokenBlockDurationSeconds: 300,
	})

	// Criar middleware
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware(rateLimiter)

	// Criar handler de teste
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	// Envolver com middleware do rate limiter
	wrappedHandler := rateLimiterMiddleware.Handler(handler)

	// Primeira requisição deve ser bem-sucedida
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "192.168.4.1:12345"
	w1 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w1.Code)
	}

	// Segunda requisição deve ser bloqueada
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.4.1:12345"
	w2 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("Esperado status 429, obtido %d", w2.Code)
	}

	// Aguardar bloqueio expirar
	time.Sleep(1100 * time.Millisecond)

	// Terceira requisição deve ser bem-sucedida após bloqueio expirar
	req3 := httptest.NewRequest("GET", "/test", nil)
	req3.RemoteAddr = "192.168.4.1:12345"
	w3 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w3, req3)

	if w3.Code != http.StatusOK {
		t.Errorf("Esperado status 200 após bloqueio expirar, obtido %d", w3.Code)
	}
}

func TestRateLimiter_ExtractIP(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Criar rate limiter
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       1,
		IPBlockDurationSeconds:    5,
		TokenRequestsPerSecond:    100,
		TokenBlockDurationSeconds: 300,
	})

	// Testar header X-Forwarded-For
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.Header.Set("X-Forwarded-For", "10.0.0.1, 10.0.0.2")

	result, err := rateLimiter.CheckRateLimit(context.Background(), req1)
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}

	// Deve ser permitido (primeira requisição)
	if !result.Allowed {
		t.Error("Esperado que requisição fosse permitida")
	}

	// Testar header X-Real-IP
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.Header.Set("X-Real-IP", "172.16.0.1")

	result2, err := rateLimiter.CheckRateLimit(context.Background(), req2)
	if err != nil {
		t.Fatalf("Erro inesperado: %v", err)
	}

	// Deve ser permitido (IP diferente)
	if !result2.Allowed {
		t.Error("Esperado que requisição fosse permitida")
	}
}

func TestRateLimiter_HeadersAndMetadata(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Criar rate limiter
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       5,
		IPBlockDurationSeconds:    10,
		TokenRequestsPerSecond:    10,
		TokenBlockDurationSeconds: 10,
	})

	// Criar middleware
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware(rateLimiter)

	// Criar handler de teste
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	// Envolver com middleware do rate limiter
	wrappedHandler := rateLimiterMiddleware.Handler(handler)

	// Testar requisição bem-sucedida e verificar headers
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.5.1:12345"
	w := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w.Code)
	}

	// Verificar headers de rate limit
	remainingHeader := w.Header().Get("X-RateLimit-Remaining")
	if remainingHeader == "" {
		t.Error("Header X-RateLimit-Remaining não encontrado")
	}

	resetHeader := w.Header().Get("X-RateLimit-Reset")
	if resetHeader == "" {
		t.Error("Header X-RateLimit-Reset não encontrado")
	}

	// Verificar que o valor de remaining é um número válido
	remaining, err := strconv.Atoi(remainingHeader)
	if err != nil {
		t.Errorf("Header X-RateLimit-Remaining deve ser um número válido: %v", err)
	}

	if remaining < 0 || remaining > 5 {
		t.Errorf("Header X-RateLimit-Remaining deve estar entre 0 e 5, obtido: %d", remaining)
	}
}

func TestRateLimiter_ConfigurationValidation(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Testar configuração com valores zero
	rateLimiter1 := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       0,
		IPBlockDurationSeconds:    0,
		TokenRequestsPerSecond:    0,
		TokenBlockDurationSeconds: 0,
	})

	// Deve funcionar sem erro (valores zero são válidos)
	if rateLimiter1 == nil {
		t.Error("Rate limiter não deve ser nil com configuração zero")
	}

	// Testar configuração com valores negativos
	rateLimiter2 := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       -1,
		IPBlockDurationSeconds:    -1,
		TokenRequestsPerSecond:    -1,
		TokenBlockDurationSeconds: -1,
	})

	// Deve funcionar sem erro (valores negativos são válidos, mas podem causar comportamento inesperado)
	if rateLimiter2 == nil {
		t.Error("Rate limiter não deve ser nil com configuração negativa")
	}

	// Testar configuração com valores muito altos
	rateLimiter3 := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       1000000,
		IPBlockDurationSeconds:    1000000,
		TokenRequestsPerSecond:    1000000,
		TokenBlockDurationSeconds: 1000000,
	})

	// Deve funcionar sem erro
	if rateLimiter3 == nil {
		t.Error("Rate limiter não deve ser nil com configuração com valores altos")
	}
}

func TestRateLimiter_ResponseFormat(t *testing.T) {
	// Criar storage Redis para testes
	redisStorage := newTestRedis(t)
	defer redisStorage.Close()

	// Criar rate limiter com limite baixo
	rateLimiter := limiter.NewRateLimiter(redisStorage, limiter.RateLimitConfig{
		IPRequestsPerSecond:       1,
		IPBlockDurationSeconds:    5,
		TokenRequestsPerSecond:    100,
		TokenBlockDurationSeconds: 300,
	})

	// Criar middleware
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware(rateLimiter)

	// Criar handler de teste
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	// Envolver com middleware do rate limiter
	wrappedHandler := rateLimiterMiddleware.Handler(handler)

	// Primeira requisição deve ser bem-sucedida
	req1 := httptest.NewRequest("GET", "/test", nil)
	req1.RemoteAddr = "192.168.6.1:12345"
	w1 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("Esperado status 200, obtido %d", w1.Code)
	}

	// Segunda requisição deve ser bloqueada
	req2 := httptest.NewRequest("GET", "/test", nil)
	req2.RemoteAddr = "192.168.6.1:12345"
	w2 := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("Esperado status 429, obtido %d", w2.Code)
	}

	// Verificar headers da resposta de erro
	contentType := w2.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Esperado Content-Type application/json, obtido %s", contentType)
	}

	resetHeader := w2.Header().Get("X-RateLimit-Reset")
	if resetHeader == "" {
		t.Error("Header X-RateLimit-Reset não encontrado na resposta de erro")
	}

	// Verificar corpo da resposta
	body := w2.Body.String()
	if !strings.Contains(body, "error") {
		t.Error("Resposta deve conter campo 'error'")
	}

	if !strings.Contains(body, "message") {
		t.Error("Resposta deve conter campo 'message'")
	}

	if !strings.Contains(body, "retry_after") {
		t.Error("Resposta deve conter campo 'retry_after'")
	}
}

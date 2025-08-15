package middleware

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"rate-limiter/internal/limiter"
)

type RateLimiterMiddleware struct {
	rateLimiter *limiter.RateLimiter
}

func NewRateLimiterMiddleware(rateLimiter *limiter.RateLimiter) *RateLimiterMiddleware {
	return &RateLimiterMiddleware{
		rateLimiter: rateLimiter,
	}
}

func (m *RateLimiterMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result, err := m.rateLimiter.CheckRateLimit(r.Context(), r)
		if err != nil {
			http.Error(w, "Erro interno do servidor", http.StatusInternalServerError)
			return
		}

		if result.Blocked {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-RateLimit-Reset", result.BlockedUntil.Format(time.RFC3339))
			w.WriteHeader(http.StatusTooManyRequests)

			response := map[string]interface{}{
				"error":       "Limite de taxa excedido",
				"message":     "you have reached the maximum number of requests or actions allowed within a certain time frame",
				"retry_after": time.Until(result.BlockedUntil).Seconds(),
			}

			json.NewEncoder(w).Encode(response)
			return
		}

		// Se a requisição não é permitida devido ao limite de taxa, retornar 429
		if !result.Allowed {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-RateLimit-Reset", result.ResetTime.Format(time.RFC3339))
			w.WriteHeader(http.StatusTooManyRequests)

			response := map[string]interface{}{
				"error":       "Limite de taxa excedido",
				"message":     "you have reached the maximum number of requests or actions allowed within a certain time frame",
				"retry_after": time.Until(result.ResetTime).Seconds(),
			}

			json.NewEncoder(w).Encode(response)
			return
		}

		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
		w.Header().Set("X-RateLimit-Reset", result.ResetTime.Format(time.RFC3339))

		next.ServeHTTP(w, r)
	})
}

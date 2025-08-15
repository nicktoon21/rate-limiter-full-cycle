package handlers

import (
	"encoding/json"
	"net/http"
	"time"
)

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
}

type TestResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Service:   "rate-limiter",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func TestHandler(w http.ResponseWriter, r *http.Request) {
	// Extrair endereço IP
	ip := extractIP(r)

	response := TestResponse{
		Message:   "Rate limiter is working!",
		Timestamp: time.Now(),
		IP:        ip,
		UserAgent: r.UserAgent(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func extractIP(r *http.Request) string {
	// Verificar header X-Forwarded-For (para cenários de proxy)
	if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
		// Retornar primeiro IP na lista
		for i, char := range forwardedFor {
			if char == ',' {
				return forwardedFor[:i]
			}
		}
		return forwardedFor
	}

	// Verificar header X-Real-IP
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}

	// Usar endereço remoto
	if r.RemoteAddr != "" {
		// Remover porta se presente
		for i := len(r.RemoteAddr) - 1; i >= 0; i-- {
			if r.RemoteAddr[i] == ':' {
				return r.RemoteAddr[:i]
			}
		}
		return r.RemoteAddr
	}

	return "unknown"
}

package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"

	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/logger"
	"suzuki-sales/backend/internal/platform/response"
)

type ctxKey string

const reqIDKey ctxKey = "request_id"

// RequestID menyuntik request id unik ke context.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		ctx := context.WithValue(r.Context(), reqIDKey, id)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFrom mengambil request id dari context.
func RequestIDFrom(ctx context.Context) string {
	if v, ok := ctx.Value(reqIDKey).(string); ok {
		return v
	}
	return ""
}

// Logging mencatat request: method, path, status, latency.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		logger.From(r.Context()).Info("http",
			slog.String("request_id", RequestIDFrom(r.Context())),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", sw.status),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Recover menangkap panic → 500.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.From(r.Context()).Error("panic", slog.Any("panic", rec))
				response.Error(w, &errs.HTTPError{Status: 500, Code: "INTERNAL", Msg: "internal error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// CORS restrictive: hanya origin yang diizinkan.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			for _, o := range allowedOrigins {
				if o == "*" || o == origin {
					w.Header().Set("Access-Control-Allow-Origin", o)
					break
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Idempotency-Key")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// rateLimiter — memory-based, per IP + path.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string][]time.Time
}

// RateLimit membatasi request per IP+path (default 30/menit).
func RateLimit(limit int) func(http.Handler) http.Handler {
	rl := &rateLimiter{
		limit:  limit,
		window: time.Minute,
		hits:   map[string][]time.Time{},
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.RemoteAddr + r.URL.Path
			rl.mu.Lock()
			now := time.Now()
			cutoff := now.Add(-rl.window)
			recent := rl.hits[key][:0]
			for _, t := range rl.hits[key] {
				if t.After(cutoff) {
					recent = append(recent, t)
				}
			}
			if len(recent) >= rl.limit {
				rl.mu.Unlock()
				w.Header().Set("X-RateLimit-Remaining", "0")
				response.Error(w, &errs.HTTPError{Status: 429, Code: "RATE_LIMITED", Msg: "rate limited"})
				return
			}
			recent = append(recent, now)
			rl.hits[key] = recent
			rl.mu.Unlock()
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(rl.limit-len(recent)))
			next.ServeHTTP(w, r)
		})
	}
}


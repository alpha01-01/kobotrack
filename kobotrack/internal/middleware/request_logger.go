package middleware

import (
	"KoboTC/internal/logging"
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type key int

const (
	requestIDKey key = iota
)

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := r.Header.Get("X-Request-Id")
		if reqID == "" {
			reqID = uuid.New().String()
		}
		ctx := context.WithValue(r.Context(), requestIDKey, reqID)
		// Create a request-scoped logger with key fields and attach to context
		userEmail := r.Header.Get("X-User-Email")
		ip := r.RemoteAddr
		reqLogger := logging.Logger.With(
			zap.String("request_id", reqID),
			zap.String("user_email", userEmail),
			zap.String("ip_address", ip),
		)
		ctx = logging.WithLogger(ctx, reqLogger)
		r = r.WithContext(ctx)
		w.Header().Set("X-Request-Id", reqID)
		// Log using the request-scoped logger
		reqLogger.Info("request_started")

		next.ServeHTTP(w, r)

		dur := time.Since(start).Milliseconds()
		reqLogger.Info("request_completed", zap.Int64("duration_ms", dur))
	})
}

func GetRequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

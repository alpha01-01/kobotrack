package middleware

import (
	"KoboTC/internal/repository"
	"net/http"
	"time"
)

// SessionTrackerMiddleware updates session last_activity on each request
func SessionTrackerMiddleware(sessionRepo *repository.SessionRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token if present
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" {
				parts := splitBearer(authHeader)
				if parts != "" {
					_ = sessionRepo.UpdateLastActivityByToken(parts, time.Now())
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func splitBearer(h string) string {
	// expected "Bearer <token>"
	if len(h) > 7 && h[:7] == "Bearer " {
		return h[7:]
	}
	return ""
}

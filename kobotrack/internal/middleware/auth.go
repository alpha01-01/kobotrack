package middleware

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/logging"
	appmetrics "KoboTC/internal/metrics"
	"KoboTC/internal/sentryutil"
	"KoboTC/internal/service"
	"context"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

type contextKey string

const UserContextKey contextKey = "user"

// AuthMiddleware validates JWT tokens and adds user to context
func AuthMiddleware(authService *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				appmetrics.IncAuthMissingHeader()
				appmetrics.IncAuthUnauthorized()
				http.Error(w, `{"error":"No authorization header"}`, http.StatusUnauthorized)
				return
			}

			// Extract token (format: "Bearer <token>")
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				appmetrics.IncAuthInvalidHeaderFormat()
				appmetrics.IncAuthUnauthorized()
				http.Error(w, `{"error":"Invalid authorization header format"}`, http.StatusUnauthorized)
				return
			}

			token := parts[1]

			// Validate token
			user, err := authService.ValidateToken(token)
			if err != nil {
				appmetrics.IncAuthTokenValidationFailed()
				appmetrics.IncAuthUnauthorized()
				requestID := r.Header.Get("X-Request-Id")
				userEmail := r.Header.Get("X-User-Email")
				ip := r.RemoteAddr
				logging.Logger.Warn("Token validation failed",
					zap.String("request_id", requestID),
					zap.String("user_email", userEmail),
					zap.String("ip_address", ip),
					zap.Error(err),
				)
				http.Error(w, `{"error":"Invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			// Add user to context
			ctx := context.WithValue(r.Context(), UserContextKey, user)

			// Attach non-PII user identifier to Sentry scope for better diagnostics
			if user != nil {
				sentryutil.SetUserContext(user.ID)
			}

			// Attempt to refresh session last activity via authService (ignore errors)
			if authService != nil {
				parts := strings.Split(r.Header.Get("Authorization"), " ")
				if len(parts) == 2 && parts[0] == "Bearer" {
					_ = authService.UpdateSessionLastActivityByToken(parts[1], time.Now())
				}
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole checks if user has required role
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil {
				appmetrics.IncAuthUnauthorized()
				http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}

			// Check if user's role is in allowed roles
			hasRole := false
			for _, role := range roles {
				if user.Role == role {
					hasRole = true
					break
				}
			}

			if !hasRole {
				appmetrics.IncAuthForbidden()
				http.Error(w, `{"error":"Forbidden: insufficient permissions"}`, http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUserFromContext extracts user from request context
func GetUserFromContext(ctx context.Context) *domain.User {
	user, ok := ctx.Value(UserContextKey).(*domain.User)
	if !ok {
		return nil
	}
	return user
}

// GetClientIP extracts client IP from request
func GetClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for proxies)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// Take the first IP if there are multiple
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	// Remove port if present
	if colonIndex := strings.LastIndex(ip, ":"); colonIndex != -1 {
		ip = ip[:colonIndex]
	}
	return ip
}

package middleware

import (
	"KoboTC/internal/logging"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/getsentry/sentry-go"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RecoveryMiddleware catches panics, logs to Sentry with full context, and returns HTTP 500
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Generate request ID for tracking
		requestID := uuid.New().String()

		// Add request ID to response header for debugging
		w.Header().Set("X-Request-ID", requestID)

		defer func() {
			if rec := recover(); rec != nil {
				// Capture stack trace
				stackTrace := string(debug.Stack())

				// Get user email if authenticated
				userEmail := "unauthenticated"
				if user := GetUserFromContext(r.Context()); user != nil {
					userEmail = user.Email
				}

				// Get client IP
				clientIP := GetClientIP(r)

				// Read and sanitize request body
				sanitizedBody := sanitizeRequestBody(r)

				// Log to console with full details
				logging.Logger.Error("PANIC RECOVERED",
					zap.String("request_id", requestID),
					zap.String("user_email", userEmail),
					zap.String("method", r.Method),
					zap.String("path", r.URL.Path),
					zap.String("ip_address", clientIP),
					zap.Any("panic", rec),
					zap.String("stack_trace", stackTrace),
				)

				// Capture to Sentry with rich context
				hub := sentry.CurrentHub().Clone()
				hub.ConfigureScope(func(scope *sentry.Scope) {
					// Set user context (email only, no PII)
					scope.SetUser(sentry.User{
						ID: userEmail, // Using email as ID (already scrubbed by BeforeSend)
					})

					// Set request context
					scope.SetRequest(r)

					// Add custom tags for filtering in Sentry
					scope.SetTag("request_id", requestID)
					scope.SetTag("user_email", userEmail)
					scope.SetTag("endpoint", r.URL.Path)
					scope.SetTag("method", r.Method)

					// Add extra context
					scope.SetContext("request_details", map[string]interface{}{
						"request_id":     requestID,
						"path":           r.URL.Path,
						"method":         r.Method,
						"ip_address":     clientIP,
						"user_agent":     r.Header.Get("User-Agent"),
						"content_type":   r.Header.Get("Content-Type"),
						"sanitized_body": sanitizedBody,
					})
				})

				// Capture the panic to Sentry
				if err, ok := rec.(error); ok {
					hub.CaptureException(err)
				} else {
					hub.CaptureMessage(fmt.Sprintf("panic: %v", rec))
				}

				// Return generic error to client (don't leak internal details)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error":      "Internal server error",
					"request_id": requestID,
					"message":    "An unexpected error occurred. Please contact support with the request ID if the issue persists.",
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// sanitizeRequestBody reads and sanitizes the request body, removing sensitive data
func sanitizeRequestBody(r *http.Request) string {
	if r.Body == nil {
		return ""
	}

	// Read body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return "[error reading body]"
	}

	// Restore body for downstream handlers
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Limit size to prevent huge logs
	if len(bodyBytes) > 10000 {
		return "[body too large, truncated]"
	}

	// Try to parse as JSON and sanitize
	var bodyMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &bodyMap); err == nil {
		// Remove sensitive fields
		sensitiveFields := []string{
			"password", "old_password", "new_password",
			"token", "access_token", "refresh_token",
			"secret", "api_key", "auth_token",
			"credit_card", "ssn", "pin",
		}
		for _, field := range sensitiveFields {
			for k := range bodyMap {
				if strings.EqualFold(k, field) || strings.Contains(strings.ToLower(k), field) {
					bodyMap[k] = "[REDACTED]"
				}
			}
		}
		sanitized, _ := json.Marshal(bodyMap)
		return string(sanitized)
	}

	// If not JSON, return truncated string
	bodyStr := string(bodyBytes)
	if len(bodyStr) > 500 {
		return bodyStr[:500] + "... [truncated]"
	}
	return bodyStr
}

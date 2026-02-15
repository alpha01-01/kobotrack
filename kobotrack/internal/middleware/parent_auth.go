package middleware

import (
	"KoboTC/internal/service"
	"context"
	"net/http"
	"strings"
	"time"
)

type parentContextKey string

const ParentContextKey parentContextKey = "parent"

type ParentContext struct {
	StudentID   int
	ParentPhone string
	Token       string
}

func ParentAuthMiddleware(parentAuth *service.ParentAuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `{"error":"No authorization header"}`, http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, `{"error":"Invalid authorization header format"}`, http.StatusUnauthorized)
				return
			}

			token := parts[1]
			session, err := parentAuth.ValidateToken(token)
			if err != nil {
				http.Error(w, `{"error":"Invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			_ = parentAuth.UpdateSessionLastActivityByToken(token, time.Now())

			ctx := context.WithValue(r.Context(), ParentContextKey, &ParentContext{
				StudentID:   session.StudentID,
				ParentPhone: session.ParentPhone,
				Token:       token,
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetParentFromContext(ctx context.Context) *ParentContext {
	parent, ok := ctx.Value(ParentContextKey).(*ParentContext)
	if !ok {
		return nil
	}
	return parent
}

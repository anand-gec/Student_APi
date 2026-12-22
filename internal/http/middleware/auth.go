package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/anand-gec/student-api/internal/config/utils/jwt"
	"github.com/anand-gec/student-api/internal/utils/response"
)

type contextKey string

// AdminContextKey is used to store and retrieve claims from the request context
const AdminContextKey contextKey = "admin_claims" 

func RequireAdminAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{
				"error": "Unauthorized: missing bearer token",
			})
			return
		}

		// Ensure it uses standard Bearer schema
		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid authorization format, must start with Bearer ",
			})
			return
		}

		// Strip "Bearer " prefix cleanly
		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		// Pass only the raw token string
		claims, err := jwt.ValidateToken(tokenStr)
		if err != nil {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{
				"error": "Unauthorized:invalid token",
			})
			return
		}

		// Inject the authenticated claims into the request context
		ctx := context.WithValue(r.Context(), AdminContextKey, claims)
		next(w, r.WithContext(ctx))
	}
}

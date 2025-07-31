package middlewares

import (
	"context"
	"net/http"
	"strings"

	"github.com/aminshahid573/todo-with-mongo/internal/utils"
)

// Use a custom type for context keys to avoid collisions.
// This type is unexported, so only this package can use it.
type contextKey string

// Define constants for the context keys. This avoids "magic strings" in your code.
const (
	UserIDKey    = contextKey("user_id")
	UserEmailKey = contextKey("user_email")
)

func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.WriteErrorResponse(w, http.StatusUnauthorized, "Missing authorization header", "")
				return
			}

			tokenParts := strings.Split(authHeader, " ")
			if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
				utils.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid authorization header format", "")
				return
			}
			token := tokenParts[1]
			claims, err := utils.ValidateToken(token, jwtSecret)
			if err != nil {
				utils.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid or expired token", err.Error())
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserId)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

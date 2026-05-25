package middleware

import (
	"context"
	"net/http"
	"strings"

	"QuickSlot/internal/httputil"
	"QuickSlot/pkg/auth"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserContextKey = contextKey("user")
const RoleContextKey = contextKey("role")

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "missing token")
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := auth.ParseToken(tokenStr)
		if err != nil || !token.Valid {
			httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "invalid token")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "invalid token claims")
			return
		}

		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "user_id not found in token")
			return
		}

		role, _ := claims["role"].(string)
		userID := int64(userIDFloat)

		ctx := context.WithValue(r.Context(), UserContextKey, userID)
		ctx = context.WithValue(ctx, RoleContextKey, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := r.Context().Value(RoleContextKey).(string)
		if !ok || role != "ADMIN" {
			httputil.WriteError(w, http.StatusForbidden, httputil.CodeForbidden, "admin access required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

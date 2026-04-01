package auth

import (
	"net/http"
	"strings"
)

// RequireRole middleware ensures the user has a specific role
func RequireRole(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Admin can access everything
		if claims.Role == "admin" {
			next.ServeHTTP(w, r)
			return
		}

		if claims.Role != requiredRole {
			http.Error(w, "Forbidden: insufficient permissions", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	}
}

// RequireAdmin is a convenience middleware for admin-only routes
func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return RequireRole("admin", next)
}

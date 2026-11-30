package auth

import (
	"context"
	"net/http"
	"strings"
)

// contextKey is a private type used for storing authentication data.
type contextKey string

const claimsContextKey contextKey = "claims"

// AuthMiddleware checks whether a request contains a valid JWT.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Read the Authorization header.
		authHeader := r.Header.Get("Authorization")

		// The header must contain a Bearer token.
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Missing or invalid authorization token", http.StatusUnauthorized)
			return
		}

		// Extract the JWT.
		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		if tokenString == "" {
			http.Error(w, "Missing or invalid authorization token", http.StatusUnauthorized)
			return
		}

		// Validate the JWT.
		claims, err := ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Attach the authenticated user's claims to the request context.
		ctx := context.WithValue(r.Context(), claimsContextKey, claims)

		// Continue to the original handler.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole allows access only to users with one of the specified roles.
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(claimsContextKey).(*Claims)
			if !ok || claims == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			for _, role := range allowedRoles {
				if claims.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			http.Error(w, "Forbidden", http.StatusForbidden)
		})
	}
}

// ClaimsFromContext returns the authenticated user's claims from a request.
func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*Claims)
	return claims, ok && claims != nil
}

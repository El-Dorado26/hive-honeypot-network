package auth

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestAuthMiddlewareRejectsMissingToken(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "test-secret-that-is-at-least-32-characters-long")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestAuthMiddlewareRejectsInvalidToken(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "test-secret-that-is-at-least-32-characters-long")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestAuthMiddlewareAcceptsValidToken(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "test-secret-that-is-at-least-32-characters-long")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	token, err := GenerateToken(3, "JonSnow", "ANALYST")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}
func TestRequireRole(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "test-secret-that-is-at-least-32-characters-long")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	tests := []struct {
		name         string
		userRole     string
		allowedRoles []string
		expectedCode int
	}{
		{
			name:         "ADMIN can access ADMIN route",
			userRole:     "ADMIN",
			allowedRoles: []string{"ADMIN"},
			expectedCode: http.StatusOK,
		},
		{
			name:         "ANALYST can access ANALYST route",
			userRole:     "ANALYST",
			allowedRoles: []string{"ANALYST"},
			expectedCode: http.StatusOK,
		},
		{
			name:         "ANALYST cannot access ADMIN route",
			userRole:     "ANALYST",
			allowedRoles: []string{"ADMIN"},
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GenerateToken(3, "testuser", tt.userRole)
			if err != nil {
				t.Fatalf("failed to generate token: %v", err)
			}

			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			handler := AuthMiddleware(RequireRole(tt.allowedRoles...)(nextHandler))

			req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf("expected status %d, got %d", tt.expectedCode, rec.Code)
			}
		})
	}
}

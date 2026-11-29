package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hive-honeypot-network/internal/database"
)

// mockUserCreator simulates the database during handler tests
type mockUserCreator struct {
	called       bool
	username     string
	passwordHash string
}

func (m *mockUserCreator) CreateUser(
	ctx context.Context,
	username string,
	passwordHash string,
) (database.User, error) {
	m.called = true
	m.username = username
	m.passwordHash = passwordHash

	return database.User{
		ID:        1,
		Username:  username,
		Enabled:   true,
		CreatedAt: time.Now(),
	}, nil
}

func TestRegistrationSuccess(t *testing.T) {
	store := &mockUserCreator{}
	handler := RegistrationHandler{Store: store}

	body := `{"username":"test_user","password":"HIVE_TestPassword123!"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/register",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	if !store.called {
		t.Fatal("Expected CreateUser to be called")
	}

	if store.username != "test_user" {
		t.Fatalf("Unexpected username: %s", store.username)
	}

	if store.passwordHash == "HIVE_TestPassword123!" {
		t.Fatal("Plain-text password was sent to the database")
	}

	if err := CheckPassword("HIVE_TestPassword123!", store.passwordHash); err != nil {
		t.Fatal("Stored password hash does not match the original password")
	}

	if strings.Contains(rec.Body.String(), "HIVE_TestPassword123!") {
		t.Fatal("Response exposed the plain-text password")
	}
}

func TestRegistrationRejectsShortPassword(t *testing.T) {
	store := &mockUserCreator{}
	handler := RegistrationHandler{Store: store}

	body := `{"username":"test_user","password":"short"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/register",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", rec.Code)
	}

	if store.called {
		t.Fatal("Database should not be called for an invalid password")
	}
}

func TestRegistrationRejectsGET(t *testing.T) {
	store := &mockUserCreator{}
	handler := RegistrationHandler{Store: store}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/auth/register",
		nil,
	)

	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Expected status 405, got %d", rec.Code)
	}
}

func TestRegistrationRejectsInvalidUsername(t *testing.T) {
	store := &mockUserCreator{}
	handler := RegistrationHandler{Store: store}

	body := `{"username":"   ","password":"HIVE_TestPassword123!"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/register",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", rec.Code)
	}

	if store.called {
		t.Fatal("Database should not be called for an invalid username")
	}
}

package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"hive-honeypot-network/internal/database"
)

type mockUserFinder struct {
	user   database.LoginUser
	err    error
	called bool
}

func (m *mockUserFinder) GetUserByUsername(
	ctx context.Context,
	username string,
) (database.LoginUser, error) {
	m.called = true
	return m.user, m.err
}

func TestLoginSuccess(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "HIVE_Test_Secret_Key_1234567890!")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	password := "HIVE_TestPassword123!"
	passwordHash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Could not hash test password: %v", err)
	}

	store := &mockUserFinder{
		user: database.LoginUser{
			ID:           3,
			Username:     "JonSnow",
			PasswordHash: passwordHash,
			Enabled:      true,
			Role:         "ANALYST",
		},
	}

	handler := LoginHandler{Store: store}

	body := `{"username":"JonSnow","password":"HIVE_TestPassword123!"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var response struct {
		Token string `json:"token"`
		User  struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Role     string `json:"role"`
		} `json:"user"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Could not decode login response: %v", err)
	}

	if response.Token == "" {
		t.Fatal("Expected a JWT token")
	}

	claims, err := ValidateToken(response.Token)
	if err != nil {
		t.Fatalf("Returned JWT is invalid: %v", err)
	}

	if claims.UserID != 3 || claims.Username != "JonSnow" || claims.Role != "ANALYST" {
		t.Fatal("JWT contains incorrect user information")
	}

	if response.User.Username != "JonSnow" {
		t.Fatal("Incorrect username in response")
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	passwordHash, err := HashPassword("CorrectPassword123!")
	if err != nil {
		t.Fatal(err)
	}

	store := &mockUserFinder{
		user: database.LoginUser{
			ID:           3,
			Username:     "JonSnow",
			PasswordHash: passwordHash,
			Enabled:      true,
			Role:         "ANALYST",
		},
	}

	handler := LoginHandler{Store: store}

	body := `{"username":"JonSnow","password":"WrongPassword123!"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", rec.Code)
	}
}

func TestLoginRejectsDisabledUser(t *testing.T) {
	password := "CorrectPassword123!"
	passwordHash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	store := &mockUserFinder{
		user: database.LoginUser{
			ID:           3,
			Username:     "JonSnow",
			PasswordHash: passwordHash,
			Enabled:      false,
			Role:         "ANALYST",
		},
	}

	handler := LoginHandler{Store: store}

	body := `{"username":"JonSnow","password":"CorrectPassword123!"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status 401, got %d", rec.Code)
	}
}

func TestLoginRejectsGET(t *testing.T) {
	handler := LoginHandler{Store: &mockUserFinder{}}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/auth/login",
		nil,
	)

	rec := httptest.NewRecorder()
	handler.Login(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Expected status 405, got %d", rec.Code)
	}
}

func TestLoginRejectsMissingCredentials(t *testing.T) {
	store := &mockUserFinder{}
	handler := LoginHandler{Store: store}

	body := `{"username":"JonSnow","password":""}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d", rec.Code)
	}

	if store.called {
		t.Fatal("Database should not be queried for missing credentials")
	}
}

func TestLoginTokenHasExpiration(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "HIVE_Test_Secret_Key_1234567890!")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	before := time.Now()

	token, err := GenerateToken(3, "JonSnow", "ANALYST")
	if err != nil {
		t.Fatal(err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatal(err)
	}

	if claims.ExpiresAt == nil {
		t.Fatal("Expected token expiration")
	}

	if !claims.ExpiresAt.Time.After(before) {
		t.Fatal("Token expiration should be in the future")
	}
}

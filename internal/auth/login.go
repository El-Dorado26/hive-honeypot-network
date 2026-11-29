package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"hive-honeypot-network/internal/database"
)

// UserFinder describes the database operation needed for login
type UserFinder interface {
	GetUserByUsername(
		ctx context.Context,
		username string,
	) (database.LoginUser, error)
}

// LoginHandler handles user login requests
type LoginHandler struct {
	Store UserFinder
}

// loginInput represents the login JSON request.
type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login handles POST /api/v1/auth/login.
func (h LoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed,
			map[string]string{"error": "Method not allowed"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10*1024)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input loginInput

	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest,
			map[string]string{"error": "Invalid login request"})
		return
	}

	input.Username = strings.TrimSpace(input.Username)

	if input.Username == "" || input.Password == "" {
		writeJSON(w, http.StatusBadRequest,
			map[string]string{"error": "Username and password are required"})
		return
	}

	if h.Store == nil {
		writeJSON(w, http.StatusInternalServerError,
			map[string]string{"error": "Login is unavailable"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.Store.GetUserByUsername(ctx, input.Username)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) ||
			errors.Is(err, context.Canceled) {
			writeJSON(w, http.StatusServiceUnavailable,
				map[string]string{"error": "Login temporarily unavailable"})
			return
		}

		writeJSON(w, http.StatusUnauthorized,
			map[string]string{"error": "Invalid username or password"})
		return
	}

	if !user.Enabled {
		writeJSON(w, http.StatusUnauthorized,
			map[string]string{"error": "Invalid username or password"})
		return
	}

	if err := CheckPassword(input.Password, user.PasswordHash); err != nil {
		writeJSON(w, http.StatusUnauthorized,
			map[string]string{"error": "Invalid username or password"})
		return
	}

	token, err := GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError,
			map[string]string{"error": "Could not generate authentication token"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Login successful",
		"token":   token,
		"user": map[string]any{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

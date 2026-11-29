package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"hive-honeypot-network/internal/database"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}

// UserCreator describes the database operation registration needs
type UserCreator interface {
	CreateUser(
		ctx context.Context,
		username string,
		passwordHash string,
	) (database.User, error)
}

// RegistrationHandler handles new user registration
type RegistrationHandler struct {
	Store UserCreator
}

// registrationInput represents the registration JSON request
type registrationInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Register handles POST /api/v1/auth/register
func (h RegistrationHandler) Register(w http.ResponseWriter, r *http.Request) {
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

	var input registrationInput

	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest,
			map[string]string{"error": "Invalid JSON request"})
		return
	}

	input.Username = strings.TrimSpace(input.Username)

	if input.Username == "" || utf8.RuneCountInString(input.Username) > 100 {
		writeJSON(w, http.StatusBadRequest,
			map[string]string{"error": "Username must contain 1 to 100 characters"})
		return
	}

	if len(input.Password) < 12 || len(input.Password) > 72 {
		writeJSON(w, http.StatusBadRequest,
			map[string]string{"error": "Password must contain 12 to 72 bytes"})
		return
	}

	if h.Store == nil {
		writeJSON(w, http.StatusInternalServerError,
			map[string]string{"error": "Registration is unavailable"})
		return
	}

	passwordHash, err := HashPassword(input.Password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError,
			map[string]string{"error": "Could not process password"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.Store.CreateUser(ctx, input.Username, passwordHash)
	if err != nil {
		// Do not expose internal database details.
		if errors.Is(err, context.DeadlineExceeded) ||
			errors.Is(err, context.Canceled) {
			writeJSON(w, http.StatusServiceUnavailable,
				map[string]string{"error": "Registration temporarily unavailable"})
			return
		}

		writeJSON(w, http.StatusConflict,
			map[string]string{"error": "Username may already be taken or registration failed"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":         user.ID,
		"username":   user.Username,
		"enabled":    user.Enabled,
		"created_at": user.CreatedAt,
		"role":       "ANALYST",
	})
}

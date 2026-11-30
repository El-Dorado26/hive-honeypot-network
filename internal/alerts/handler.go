package alerts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hive-honeypot-network/internal/database"
)

// Store describes the database operations needed by the alert handler.
type Store interface {
	ListAlerts(ctx context.Context, limit, offset int) ([]database.Alert, error)
	GetAlertByID(ctx context.Context, id int64) (database.Alert, error)
	UpdateAlertStatus(ctx context.Context, id int64, status string) (bool, error)
}

// Handler handles HTTP requests for security alerts.
type Handler struct {
	Store Store
}

// writeJSON sends a JSON response.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// ServeHTTP handles alert routes.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.Store == nil {
		http.Error(w, "Alert storage unavailable", http.StatusInternalServerError)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/alerts")

	if path == "" || path == "/" {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		h.List(w, r)
		return
	}

	idText := strings.TrimPrefix(path, "/")
	if idText == path || idText == "" || strings.Contains(idText, "/") {
		http.NotFound(w, r)
		return
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid alert ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.Get(w, r, id)
	case http.MethodPatch:
		h.UpdateStatus(w, r, id)
	default:
		w.Header().Set("Allow", "GET, PATCH")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// List returns a paginated list of alerts.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	limit := 50
	offset := 0

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 100 {
			http.Error(w, "Limit must be between 1 and 100", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			http.Error(w, "Offset must be zero or greater", http.StatusBadRequest)
			return
		}
		offset = parsed
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	alerts, err := h.Store.ListAlerts(ctx, limit, offset)
	if err != nil {
		http.Error(w, "Failed to retrieve alerts", http.StatusInternalServerError)
		return
	}

	if alerts == nil {
		alerts = []database.Alert{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"alerts": alerts,
		"limit":  limit,
		"offset": offset,
	})
}

// Get returns one alert.
func (h Handler) Get(w http.ResponseWriter, r *http.Request, id int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	alert, err := h.Store.GetAlertByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Alert not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to retrieve alert", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, alert)
}

// UpdateStatus changes an alert to ACKNOWLEDGED or RESOLVED.
func (h Handler) UpdateStatus(w http.ResponseWriter, r *http.Request, id int64) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)

	var request struct {
		Status string `json:"status"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != nil && !errors.Is(err, context.Canceled) {
		if err.Error() != "EOF" {
			http.Error(w, "Request must contain only one JSON object", http.StatusBadRequest)
			return
		}
	}

	status := strings.ToUpper(strings.TrimSpace(request.Status))
	if status != "ACKNOWLEDGED" && status != "RESOLVED" {
		http.Error(w, "Status must be ACKNOWLEDGED or RESOLVED", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	updated, err := h.Store.UpdateAlertStatus(ctx, id, status)
	if errors.Is(err, database.ErrInvalidAlertTransition) {
		http.Error(w, "Invalid alert status transition", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "Failed to update alert", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.Error(w, "Alert not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Alert status updated",
		"status":  status,
	})
}

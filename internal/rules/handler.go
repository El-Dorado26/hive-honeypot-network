package rules

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hive-honeypot-network/internal/auth"
	"hive-honeypot-network/internal/database"
)

// Store describes the database operations required by the rules handler.
type Store interface {
	ListDetectionRules(ctx context.Context) ([]database.DetectionRule, error)
	GetDetectionRuleByID(ctx context.Context, id int64) (database.DetectionRule, error)
	CreateDetectionRule(ctx context.Context, rule database.DetectionRule) (database.DetectionRule, error)
	UpdateDetectionRule(ctx context.Context, id int64, rule database.DetectionRule) (bool, error)
	SetDetectionRuleEnabled(ctx context.Context, id int64, enabled bool) (bool, error)
}

// AuditLogger records security-relevant actions.
type AuditLogger interface {
	CreateAuditLog(
		ctx context.Context,
		userID *int64,
		action string,
		outcome string,
		details json.RawMessage,
	) error
}

// Handler handles detection rule HTTP requests.
type Handler struct {
	Store Store
	Audit AuditLogger
}

// writeJSON sends a JSON response.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// recordAudit writes an audit entry for the authenticated user.
func (h Handler) recordAudit(r *http.Request, action string, details any) {
	if h.Audit == nil {
		return
	}

	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return
	}

	data, err := json.Marshal(details)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_ = h.Audit.CreateAuditLog(ctx, &claims.UserID, action, "SUCCESS", data)
}

// ServeHTTP handles detection rule routes.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.Store == nil {
		http.Error(w, "Rule storage unavailable", http.StatusInternalServerError)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/rules")

	if path == "" || path == "/" {
		switch r.Method {
		case http.MethodGet:
			h.List(w, r)
		case http.MethodPost:
			h.Create(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid rule ID", http.StatusBadRequest)
		return
	}

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			h.Get(w, r, id)
		case http.MethodPut:
			h.Update(w, r, id)
		default:
			w.Header().Set("Allow", "GET, PUT")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}

	if len(parts) == 2 && parts[1] == "enabled" && r.Method == http.MethodPatch {
		h.SetEnabled(w, r, id)
		return
	}

	http.NotFound(w, r)
}

// ruleRequest represents data accepted from API clients.
type ruleRequest struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Conditions  json.RawMessage `json:"conditions"`
}

// validateRule checks the rule name and supported condition fields.
func validateRule(request ruleRequest) (database.DetectionRule, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > 100 {
		return database.DetectionRule{}, errors.New("name must contain 1 to 100 characters")
	}

	var conditions map[string]json.RawMessage
	if err := json.Unmarshal(request.Conditions, &conditions); err != nil || conditions == nil {
		return database.DetectionRule{}, errors.New("conditions must be a JSON object")
	}

	allowed := map[string]bool{
		"source":     true,
		"sources":    true,
		"event_type": true,
		"result":     true,
	}

	for key, value := range conditions {
		if !allowed[key] {
			return database.DetectionRule{}, errors.New("unsupported condition field: " + key)
		}

		switch key {
		case "source", "event_type", "result":
			var text string
			if err := json.Unmarshal(value, &text); err != nil || strings.TrimSpace(text) == "" {
				return database.DetectionRule{}, errors.New(key + " must be a non-empty string")
			}
		case "sources":
			var sources []string
			if err := json.Unmarshal(value, &sources); err != nil || len(sources) == 0 {
				return database.DetectionRule{}, errors.New("sources must be a non-empty array of strings")
			}
			for _, source := range sources {
				if strings.TrimSpace(source) == "" {
					return database.DetectionRule{}, errors.New("sources cannot contain empty values")
				}
			}
		}
	}

	if len(conditions) == 0 {
		return database.DetectionRule{}, errors.New("at least one condition is required")
	}

	return database.DetectionRule{
		Name:        name,
		Description: strings.TrimSpace(request.Description),
		Conditions:  request.Conditions,
		Enabled:     true,
	}, nil
}

// decodeRuleRequest reads and validates a JSON request body.
func decodeRuleRequest(w http.ResponseWriter, r *http.Request) (ruleRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	var request ruleRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		return request, err
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return request, errors.New("request must contain only one JSON object")
	}

	return request, nil
}

// List returns all detection rules.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rules, err := h.Store.ListDetectionRules(ctx)
	if err != nil {
		http.Error(w, "Failed to retrieve rules", http.StatusInternalServerError)
		return
	}

	if rules == nil {
		rules = []database.DetectionRule{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"rules": rules})
}

// Get returns one detection rule.
func (h Handler) Get(w http.ResponseWriter, r *http.Request, id int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rule, err := h.Store.GetDetectionRuleByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Rule not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to retrieve rule", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, rule)
}

// Create adds a new detection rule.
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	request, err := decodeRuleRequest(w, r)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	rule, err := validateRule(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	created, err := h.Store.CreateDetectionRule(ctx, rule)
	if err != nil {
		http.Error(w, "Failed to create rule; check that its name is unique", http.StatusConflict)
		return
	}

	h.recordAudit(r, "RULE_CREATED", map[string]any{
		"rule_id": created.ID,
		"name":    created.Name,
	})

	writeJSON(w, http.StatusCreated, created)
}

// Update modifies an existing detection rule.
func (h Handler) Update(w http.ResponseWriter, r *http.Request, id int64) {
	request, err := decodeRuleRequest(w, r)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	rule, err := validateRule(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	updated, err := h.Store.UpdateDetectionRule(ctx, id, rule)
	if err != nil {
		http.Error(w, "Failed to update rule", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.Error(w, "Rule not found", http.StatusNotFound)
		return
	}

	h.recordAudit(r, "RULE_UPDATED", map[string]any{
		"rule_id": id,
	})

	writeJSON(w, http.StatusOK, map[string]string{"message": "Rule updated"})
}

// SetEnabled enables or disables a detection rule.
func (h Handler) SetEnabled(w http.ResponseWriter, r *http.Request, id int64) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)

	var request struct {
		Enabled *bool `json:"enabled"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil || request.Enabled == nil {
		http.Error(w, "Request must contain an enabled boolean", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	updated, err := h.Store.SetDetectionRuleEnabled(ctx, id, *request.Enabled)
	if err != nil {
		http.Error(w, "Failed to change rule status", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.Error(w, "Rule not found", http.StatusNotFound)
		return
	}

	action := "RULE_DISABLED"
	if *request.Enabled {
		action = "RULE_ENABLED"
	}

	h.recordAudit(r, action, map[string]any{
		"rule_id": id,
		"enabled": *request.Enabled,
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Rule status updated",
		"enabled": *request.Enabled,
	})
}

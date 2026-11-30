package rules

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hive-honeypot-network/internal/database"
)

type fakeStore struct {
	rules []database.DetectionRule
	rule  database.DetectionRule
}

func (f *fakeStore) ListDetectionRules(ctx context.Context) ([]database.DetectionRule, error) {
	return f.rules, nil
}

func (f *fakeStore) GetDetectionRuleByID(ctx context.Context, id int64) (database.DetectionRule, error) {
	if f.rule.ID != id {
		return database.DetectionRule{}, sql.ErrNoRows
	}
	return f.rule, nil
}

func (f *fakeStore) CreateDetectionRule(ctx context.Context, rule database.DetectionRule) (database.DetectionRule, error) {
	rule.ID = 1
	f.rule = rule
	return rule, nil
}

func (f *fakeStore) UpdateDetectionRule(ctx context.Context, id int64, rule database.DetectionRule) (bool, error) {
	if f.rule.ID != id {
		return false, nil
	}
	rule.ID = id
	f.rule = rule
	return true, nil
}

func (f *fakeStore) SetDetectionRuleEnabled(ctx context.Context, id int64, enabled bool) (bool, error) {
	if f.rule.ID != id {
		return false, nil
	}
	f.rule.Enabled = enabled
	return true, nil
}

func newTestRule() database.DetectionRule {
	return database.DetectionRule{
		ID:          1,
		Name:        "SSH Login Detection",
		Description: "Detects SSH login events",
		Conditions:  json.RawMessage(`{"source":"ssh","event_type":"login"}`),
		Enabled:     true,
	}
}
func TestListRules(t *testing.T) {
	store := &fakeStore{
		rules: []database.DetectionRule{newTestRule()},
	}
	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rules", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"rules"`) {
		t.Fatal("expected response to contain rules")
	}
}

func TestGetRule(t *testing.T) {
	store := &fakeStore{rule: newTestRule()}
	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rules/1", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "SSH Login Detection") {
		t.Fatal("expected rule name in response")
	}
}

func TestGetMissingRule(t *testing.T) {
	store := &fakeStore{rule: newTestRule()}
	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rules/99", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestCreateRule(t *testing.T) {
	store := &fakeStore{}
	handler := Handler{Store: store}

	body := `{
		"name": "SSH Login Detection",
		"description": "Detect SSH logins",
		"conditions": {
			"source": "ssh",
			"event_type": "login"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/rules", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if store.rule.Name != "SSH Login Detection" {
		t.Fatal("expected rule to be stored")
	}
	if !store.rule.Enabled {
		t.Fatal("new rule should be enabled by default")
	}
}

func TestRejectUnsupportedCondition(t *testing.T) {
	store := &fakeStore{}
	handler := Handler{Store: store}

	body := `{
		"name": "Invalid Rule",
		"conditions": {
			"unknown_field": "value"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/rules", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestSetRuleEnabled(t *testing.T) {
	store := &fakeStore{rule: newTestRule()}
	handler := Handler{Store: store}

	body := `{"enabled":false}`
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/rules/1/enabled",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if store.rule.Enabled {
		t.Fatal("expected rule to be disabled")
	}
}

func TestRejectInvalidRuleID(t *testing.T) {
	store := &fakeStore{}
	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rules/abc", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

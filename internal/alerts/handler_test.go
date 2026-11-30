package alerts

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hive-honeypot-network/internal/database"
)

// fakeStore simulates the database for handler tests.
type fakeStore struct {
	alerts        []database.Alert
	alert         database.Alert
	updatedStatus string
}

func (f *fakeStore) ListAlerts(ctx context.Context, limit, offset int) ([]database.Alert, error) {
	return f.alerts, nil
}

func (f *fakeStore) GetAlertByID(ctx context.Context, id int64) (database.Alert, error) {
	if f.alert.ID != id {
		return database.Alert{}, sql.ErrNoRows
	}
	return f.alert, nil
}

func (f *fakeStore) UpdateAlertStatus(ctx context.Context, id int64, status string) (bool, error) {
	if f.alert.ID != id {
		return false, nil
	}

	validTransition :=
		(f.alert.Status == "NEW" && status == "ACKNOWLEDGED") ||
			(f.alert.Status == "ACKNOWLEDGED" && status == "RESOLVED")

	if !validTransition {
		return false, database.ErrInvalidAlertTransition
	}

	f.alert.Status = status
	f.updatedStatus = status
	return true, nil
}

func newTestAlert() database.Alert {
	return database.Alert{
		ID:        1,
		RuleID:    1,
		EventID:   10,
		Severity:  "MEDIUM",
		Status:    "NEW",
		CreatedAt: time.Now(),
	}
}

func TestListAlerts(t *testing.T) {
	store := &fakeStore{
		alerts: []database.Alert{newTestAlert()},
	}

	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), `"alerts"`) {
		t.Fatal("expected response to contain alerts")
	}
}

func TestGetAlert(t *testing.T) {
	store := &fakeStore{
		alert: newTestAlert(),
	}

	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts/1", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), `"severity":"MEDIUM"`) {
		t.Fatal("expected alert severity in response")
	}
}

func TestGetMissingAlert(t *testing.T) {
	store := &fakeStore{
		alert: newTestAlert(),
	}

	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts/99", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestAcknowledgeAlert(t *testing.T) {
	store := &fakeStore{
		alert: newTestAlert(),
	}

	handler := Handler{Store: store}

	body := `{"status":"ACKNOWLEDGED"}`
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/alerts/1",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if store.updatedStatus != "ACKNOWLEDGED" {
		t.Fatalf("expected ACKNOWLEDGED, got %s", store.updatedStatus)
	}
}

func TestResolveAlert(t *testing.T) {
	store := &fakeStore{
		alert: newTestAlert(),
	}

	// First transition: NEW -> ACKNOWLEDGED.
	store.alert.Status = "ACKNOWLEDGED"

	handler := Handler{Store: store}

	body := `{"status":"RESOLVED"}`
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/alerts/1",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if store.updatedStatus != "RESOLVED" {
		t.Fatalf("expected RESOLVED, got %s", store.updatedStatus)
	}
}
func TestRejectDirectResolution(t *testing.T) {
	store := &fakeStore{
		alert: newTestAlert(),
	}

	handler := Handler{Store: store}

	body := `{"status":"RESOLVED"}`
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/alerts/1",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d: %s", rec.Code, rec.Body.String())
	}

	if store.updatedStatus != "" {
		t.Fatal("invalid transition should not update the alert")
	}
}
func TestRejectInvalidAlertStatus(t *testing.T) {
	store := &fakeStore{
		alert: newTestAlert(),
	}

	handler := Handler{Store: store}

	body := `{"status":"DELETED"}`
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/alerts/1",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}

	if store.updatedStatus != "" {
		t.Fatal("invalid status should not update the alert")
	}
}

func TestAlertStoreError(t *testing.T) {
	store := &errorStore{}

	handler := Handler{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/alerts", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
}

type errorStore struct{}

func (e *errorStore) ListAlerts(ctx context.Context, limit, offset int) ([]database.Alert, error) {
	return nil, errors.New("database error")
}

func (e *errorStore) GetAlertByID(ctx context.Context, id int64) (database.Alert, error) {
	return database.Alert{}, errors.New("database error")
}

func (e *errorStore) UpdateAlertStatus(ctx context.Context, id int64, status string) (bool, error) {
	return false, errors.New("database error")
}

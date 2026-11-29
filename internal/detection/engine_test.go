package detection

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"hive-honeypot-network/internal/database"
)

type fakeRuleStore struct {
	rules     []database.DetectionRule
	alerts    []database.Alert
	listErr   error
	createErr error
}

func (f *fakeRuleStore) ListEnabledDetectionRules(
	ctx context.Context,
) ([]database.DetectionRule, error) {
	return f.rules, f.listErr
}

func (f *fakeRuleStore) CreateAlert(
	ctx context.Context,
	ruleID, eventID int64,
	severity string,
) (bool, error) {
	if f.createErr != nil {
		return false, f.createErr
	}

	for _, alert := range f.alerts {
		if alert.RuleID == ruleID && alert.EventID == eventID {
			return false, nil
		}
	}

	f.alerts = append(f.alerts, database.Alert{
		RuleID:   ruleID,
		EventID:  eventID,
		Severity: severity,
		Status:   "NEW",
	})

	return true, nil
}

func makeRule(id int64, conditions string) database.DetectionRule {
	return database.DetectionRule{
		ID:         id,
		Name:       "Test rule",
		Conditions: json.RawMessage(conditions),
		Enabled:    true,
	}
}

func makeEvent(source, eventType, result string) database.Event {
	data, _ := json.Marshal(map[string]string{
		"result": result,
	})

	return database.Event{
		ID:        100,
		Source:    source,
		EventType: eventType,
		EventData: data,
	}
}

func TestEvaluateSSHFailedLogin(t *testing.T) {
	store := &fakeRuleStore{
		rules: []database.DetectionRule{
			makeRule(1, `{"source":"ssh-honeypot","event_type":"login_attempt","result":"failed"}`),
		},
	}

	engine := NewEngine(store)
	event := makeEvent("ssh-honeypot", "login_attempt", "failed")

	if err := engine.Evaluate(context.Background(), event); err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}

	if len(store.alerts) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(store.alerts))
	}

	if store.alerts[0].Severity != "MEDIUM" {
		t.Errorf("expected MEDIUM severity, got %s", store.alerts[0].Severity)
	}
}

func TestEvaluateHTTPFailedLogin(t *testing.T) {
	store := &fakeRuleStore{
		rules: []database.DetectionRule{
			makeRule(2, `{"sources":["http-honeypot","api-honeypot"],"event_type":"login_attempt","result":"failed"}`),
		},
	}

	engine := NewEngine(store)
	event := makeEvent("http-honeypot", "login_attempt", "failed")

	if err := engine.Evaluate(context.Background(), event); err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}

	if len(store.alerts) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(store.alerts))
	}
}

func TestEvaluateSuccessfulLoginDoesNotAlert(t *testing.T) {
	store := &fakeRuleStore{
		rules: []database.DetectionRule{
			makeRule(1, `{"source":"ssh-honeypot","event_type":"login_attempt","result":"failed"}`),
		},
	}

	engine := NewEngine(store)
	event := makeEvent("ssh-honeypot", "login_attempt", "success")

	if err := engine.Evaluate(context.Background(), event); err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}

	if len(store.alerts) != 0 {
		t.Fatalf("expected no alerts, got %d", len(store.alerts))
	}
}

func TestEvaluateUnrelatedEventDoesNotAlert(t *testing.T) {
	store := &fakeRuleStore{
		rules: []database.DetectionRule{
			makeRule(1, `{"source":"ssh-honeypot","event_type":"login_attempt","result":"failed"}`),
		},
	}

	engine := NewEngine(store)
	event := makeEvent("http-honeypot", "http_request", "failed")

	if err := engine.Evaluate(context.Background(), event); err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}

	if len(store.alerts) != 0 {
		t.Fatalf("expected no alerts, got %d", len(store.alerts))
	}
}

func TestEvaluateDoesNotDuplicateAlert(t *testing.T) {
	store := &fakeRuleStore{
		rules: []database.DetectionRule{
			makeRule(1, `{"source":"ssh-honeypot","event_type":"login_attempt","result":"failed"}`),
		},
	}

	engine := NewEngine(store)
	event := makeEvent("ssh-honeypot", "login_attempt", "failed")

	for i := 0; i < 2; i++ {
		if err := engine.Evaluate(context.Background(), event); err != nil {
			t.Fatalf("Evaluate returned error: %v", err)
		}
	}

	if len(store.alerts) != 1 {
		t.Fatalf("expected 1 alert after duplicate evaluation, got %d", len(store.alerts))
	}
}

func TestEvaluateReturnsStoreError(t *testing.T) {
	store := &fakeRuleStore{
		listErr: errors.New("database unavailable"),
	}

	engine := NewEngine(store)

	err := engine.Evaluate(context.Background(), makeEvent(
		"ssh-honeypot",
		"login_attempt",
		"failed",
	))

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

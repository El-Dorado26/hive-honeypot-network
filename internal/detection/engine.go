package detection

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"hive-honeypot-network/internal/database"
)

// RuleStore defines the database operations required by the engine.
type RuleStore interface {
	ListEnabledDetectionRules(ctx context.Context) ([]database.DetectionRule, error)
	CreateAlert(ctx context.Context, ruleID, eventID int64, severity string) (bool, error)
}

// Engine evaluates incoming events against detection rules.
type Engine struct {
	Store RuleStore
}

// NewEngine creates a detection engine.
func NewEngine(store RuleStore) *Engine {
	return &Engine{Store: store}
}

// conditions represents the supported fields in a detection rule.
type conditions struct {
	Source    string   `json:"source"`
	Sources   []string `json:"sources"`
	EventType string   `json:"event_type"`
	Result    string   `json:"result"`
}

// matches checks whether an event satisfies a rule.
func matches(event database.Event, rule database.DetectionRule) (bool, error) {
	var ruleConditions conditions

	if err := json.Unmarshal(rule.Conditions, &ruleConditions); err != nil {
		return false, fmt.Errorf("decode rule conditions: %w", err)
	}

	var eventData map[string]any
	if err := json.Unmarshal(event.EventData, &eventData); err != nil {
		return false, fmt.Errorf("decode event data: %w", err)
	}

	if ruleConditions.Source != "" && event.Source != ruleConditions.Source {
		return false, nil
	}

	if len(ruleConditions.Sources) > 0 {
		sourceFound := false

		for _, source := range ruleConditions.Sources {
			if event.Source == source {
				sourceFound = true
				break
			}
		}

		if !sourceFound {
			return false, nil
		}
	}

	if ruleConditions.EventType != "" && event.EventType != ruleConditions.EventType {
		return false, nil
	}

	if ruleConditions.Result != "" {
		result, ok := eventData["result"].(string)
		if !ok || result != ruleConditions.Result {
			return false, nil
		}
	}

	return true, nil
}

// Evaluate checks one event against all enabled rules.
func (e *Engine) Evaluate(ctx context.Context, event database.Event) error {
	if e.Store == nil {
		return fmt.Errorf("detection store is unavailable")
	}

	rules, err := e.Store.ListEnabledDetectionRules(ctx)
	if err != nil {
		return fmt.Errorf("retrieve detection rules: %w", err)
	}

	for _, rule := range rules {
		matched, err := matches(event, rule)
		if err != nil {
			log.Printf("Skipping detection rule %q: %v", rule.Name, err)
			continue
		}

		if !matched {
			continue
		}

		severity := "MEDIUM"

		created, err := e.Store.CreateAlert(
			ctx,
			rule.ID,
			event.ID,
			severity,
		)
		if err != nil {
			return fmt.Errorf("create alert for rule %q: %w", rule.Name, err)
		}

		if created {
			log.Printf(
				"Security alert created: rule=%q event_id=%d severity=%s",
				rule.Name,
				event.ID,
				severity,
			)
		}
	}

	return nil
}

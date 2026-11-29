package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// DetectionRule represents a rule stored in PostgreSQL.
type DetectionRule struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Conditions  json.RawMessage `json:"conditions"`
	Enabled     bool            `json:"enabled"`
}

// Alert represents a security alert.
type Alert struct {
	ID        int64     `json:"id"`
	RuleID    int64     `json:"rule_id"`
	EventID   int64     `json:"event_id"`
	Severity  string    `json:"severity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// ListEnabledDetectionRules retrieves all enabled rules.
func (db *DBStore) ListEnabledDetectionRules(
	ctx context.Context,
) ([]DetectionRule, error) {
	rows, err := db.conn.QueryContext(
		ctx,
		`SELECT id, name, description, conditions, enabled
		 FROM detection_rules
		 WHERE enabled = TRUE
		 ORDER BY id`,
	)
	if err != nil {
		return nil, fmt.Errorf("list detection rules: %w", err)
	}
	defer rows.Close()

	rules := make([]DetectionRule, 0)

	for rows.Next() {
		var rule DetectionRule
		var conditions []byte

		err := rows.Scan(
			&rule.ID,
			&rule.Name,
			&rule.Description,
			&conditions,
			&rule.Enabled,
		)
		if err != nil {
			return nil, fmt.Errorf("scan detection rule: %w", err)
		}

		rule.Conditions = json.RawMessage(conditions)
		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate detection rules: %w", err)
	}

	return rules, nil
}

// CreateAlert inserts an alert for a matching event.
// A rule can generate only one alert for the same event.
func (db *DBStore) CreateAlert(
	ctx context.Context,
	ruleID int64,
	eventID int64,
	severity string,
) (bool, error) {
	result, err := db.conn.ExecContext(
		ctx,
		`INSERT INTO alerts (rule_id, event_id, severity)
		 VALUES ($1, $2, $3)
		 ON CONFLICT DO NOTHING`,
		ruleID,
		eventID,
		severity,
	)
	if err != nil {
		return false, fmt.Errorf("create alert: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check alert insertion: %w", err)
	}

	return rowsAffected == 1, nil
}

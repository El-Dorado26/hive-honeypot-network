package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// scanDetectionRule reads one detection rule from a database row.
func scanDetectionRule(row interface {
	Scan(...any) error
}) (DetectionRule, error) {
	var rule DetectionRule
	var description sql.NullString
	var conditions []byte

	err := row.Scan(
		&rule.ID,
		&rule.Name,
		&description,
		&conditions,
		&rule.Enabled,
	)
	if err != nil {
		return DetectionRule{}, err
	}

	rule.Description = description.String
	rule.Conditions = json.RawMessage(conditions)

	return rule, nil
}

// ListDetectionRules retrieves all detection rules.
func (db *DBStore) ListDetectionRules(
	ctx context.Context,
) ([]DetectionRule, error) {
	rows, err := db.conn.QueryContext(
		ctx,
		`SELECT id, name, description, conditions, enabled
		 FROM detection_rules
		 ORDER BY id`,
	)
	if err != nil {
		return nil, fmt.Errorf("list detection rules: %w", err)
	}
	defer rows.Close()

	rules := make([]DetectionRule, 0)

	for rows.Next() {
		rule, err := scanDetectionRule(rows)
		if err != nil {
			return nil, fmt.Errorf("scan detection rule: %w", err)
		}
		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate detection rules: %w", err)
	}

	return rules, nil
}

// GetDetectionRuleByID retrieves one rule by its ID.
func (db *DBStore) GetDetectionRuleByID(
	ctx context.Context,
	id int64,
) (DetectionRule, error) {
	rule, err := scanDetectionRule(
		db.conn.QueryRowContext(
			ctx,
			`SELECT id, name, description, conditions, enabled
			 FROM detection_rules
			 WHERE id = $1`,
			id,
		),
	)
	if err != nil {
		return DetectionRule{}, fmt.Errorf("get detection rule: %w", err)
	}

	return rule, nil
}

// CreateDetectionRule inserts a new detection rule.
func (db *DBStore) CreateDetectionRule(
	ctx context.Context,
	rule DetectionRule,
) (DetectionRule, error) {
	created, err := scanDetectionRule(
		db.conn.QueryRowContext(
			ctx,
			`INSERT INTO detection_rules
			 (name, description, conditions, enabled)
			 VALUES ($1, $2, $3::jsonb, $4)
			 RETURNING id, name, description, conditions, enabled`,
			rule.Name,
			rule.Description,
			rule.Conditions,
			rule.Enabled,
		),
	)
	if err != nil {
		return DetectionRule{}, fmt.Errorf("create detection rule: %w", err)
	}

	return created, nil
}

// UpdateDetectionRule updates an existing rule.
func (db *DBStore) UpdateDetectionRule(
	ctx context.Context,
	id int64,
	rule DetectionRule,
) (bool, error) {
	result, err := db.conn.ExecContext(
		ctx,
		`UPDATE detection_rules
		 SET name = $1,
		     description = $2,
		     conditions = $3::jsonb
		 WHERE id = $4`,
		rule.Name,
		rule.Description,
		rule.Conditions,
		id,
	)
	if err != nil {
		return false, fmt.Errorf("update detection rule: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check detection rule update: %w", err)
	}

	return affected == 1, nil
}

// SetDetectionRuleEnabled enables or disables a rule.
func (db *DBStore) SetDetectionRuleEnabled(
	ctx context.Context,
	id int64,
	enabled bool,
) (bool, error) {
	result, err := db.conn.ExecContext(
		ctx,
		`UPDATE detection_rules
		 SET enabled = $1
		 WHERE id = $2`,
		enabled,
		id,
	)
	if err != nil {
		return false, fmt.Errorf("change detection rule status: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check detection rule status update: %w", err)
	}

	return affected == 1, nil
}

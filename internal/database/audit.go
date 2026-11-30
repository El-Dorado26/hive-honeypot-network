package database

import (
	"context"
	"encoding/json"
	"fmt"
)

// CreateAuditLog inserts an audit record into PostgreSQL.
func (db *DBStore) CreateAuditLog(
	ctx context.Context,
	userID *int64,
	action string,
	outcome string,
	details json.RawMessage,
) error {
	if len(details) == 0 {
		details = json.RawMessage(`{}`)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(details, &object); err != nil || object == nil {
		return fmt.Errorf("audit details must be a JSON object")
	}

	_, err := db.conn.ExecContext(
		ctx,
		`INSERT INTO audit_logs (user_id, action, outcome, details)
		 VALUES ($1, $2, $3, $4::jsonb)`,
		userID,
		action,
		outcome,
		details,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}

	return nil
}

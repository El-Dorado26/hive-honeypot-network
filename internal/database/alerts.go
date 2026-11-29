package database

import (
	"context"
	"fmt"
)

// ListAlerts retrieves alerts in newest first order.
func (db *DBStore) ListAlerts(
	ctx context.Context,
	limit int,
	offset int,
) ([]Alert, error) {
	rows, err := db.conn.QueryContext(
		ctx,
		`SELECT id, rule_id, event_id, severity, status, created_at
		 FROM alerts
		 ORDER BY created_at DESC, id DESC
		 LIMIT $1 OFFSET $2`,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()

	alerts := make([]Alert, 0, limit)

	for rows.Next() {
		var alert Alert

		err := rows.Scan(
			&alert.ID,
			&alert.RuleID,
			&alert.EventID,
			&alert.Severity,
			&alert.Status,
			&alert.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan alert: %w", err)
		}

		alerts = append(alerts, alert)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate alerts: %w", err)
	}

	return alerts, nil
}

// GetAlertByID retrieves one alert using its ID.
func (db *DBStore) GetAlertByID(
	ctx context.Context,
	id int64,
) (Alert, error) {
	var alert Alert

	err := db.conn.QueryRowContext(
		ctx,
		`SELECT id, rule_id, event_id, severity, status, created_at
		 FROM alerts
		 WHERE id = $1`,
		id,
	).Scan(
		&alert.ID,
		&alert.RuleID,
		&alert.EventID,
		&alert.Severity,
		&alert.Status,
		&alert.CreatedAt,
	)

	if err != nil {
		return Alert{}, fmt.Errorf("get alert: %w", err)
	}

	return alert, nil
}

// UpdateAlertStatus changes an alert's status.
func (db *DBStore) UpdateAlertStatus(
	ctx context.Context,
	id int64,
	status string,
) (bool, error) {
	result, err := db.conn.ExecContext(
		ctx,
		`UPDATE alerts
		 SET status = $1
		 WHERE id = $2`,
		status,
		id,
	)
	if err != nil {
		return false, fmt.Errorf("update alert status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check alert update: %w", err)
	}

	return rowsAffected == 1, nil
}

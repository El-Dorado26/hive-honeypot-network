package database

import (
	"context"
	"fmt"
	"time"
)

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}

// LoginUser represents a user for login purposes
type LoginUser struct {
	ID           int64
	Username     string
	PasswordHash string
	Enabled      bool
	Role         string
}

func (db *DBStore) CreateUser(
	ctx context.Context,
	username string,
	passwordHash string,
) (User, error) {

	var user User

	tx, err := db.conn.BeginTx(ctx, nil)
	if err != nil {
		return user, fmt.Errorf("begin user transaction: %w", err)
	}
	defer tx.Rollback()

	var roleID int64

	err = tx.QueryRowContext(
		ctx,
		`SELECT id FROM roles WHERE name = $1`,
		"ANALYST",
	).Scan(&roleID)

	if err != nil {
		return user, fmt.Errorf("find ANALYST role: %w", err)
	}

	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO users (username, password_hash)
         VALUES ($1, $2)
         RETURNING id, username, enabled, created_at`,
		username,
		passwordHash,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Enabled,
		&user.CreatedAt,
	)

	if err != nil {
		return user, fmt.Errorf("insert user: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO user_roles (user_id, role_id)
         VALUES ($1, $2)`,
		user.ID,
		roleID,
	)

	if err != nil {
		return user, fmt.Errorf("assign ANALYST role: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return user, fmt.Errorf("commit user transaction: %w", err)
	}

	return user, nil
}

// GetUserByUsername retrieves a user and their assigned role for login
func (db *DBStore) GetUserByUsername(
	ctx context.Context,
	username string,
) (LoginUser, error) {

	var user LoginUser

	err := db.conn.QueryRowContext(
		ctx,
		`SELECT
            u.id,
            u.username,
            u.password_hash,
            u.enabled,
            r.name
         FROM users u
         JOIN user_roles ur ON ur.user_id = u.id
         JOIN roles r ON r.id = ur.role_id
         WHERE u.username = $1`,
		username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Enabled,
		&user.Role,
	)

	if err != nil {
		return user, fmt.Errorf("find user by username: %w", err)
	}

	return user, nil
}

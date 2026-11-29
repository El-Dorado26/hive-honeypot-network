package database

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestCreateUserAssignsAnalystRole(t *testing.T) {

	if os.Getenv("HIVE_DB_PASSWORD") == "" {
		t.Skip("HIVE_DB_PASSWORD is not set")
	}

	// Connect to PostgreSQL.
	conn, err := Open()
	if err != nil {
		t.Fatalf("Could not connect to database: %v", err)
	}
	t.Cleanup(func() {
		conn.Close()
	})

	store := NewDBStore(conn)

	username := fmt.Sprintf("test_user_%d", time.Now().UnixNano())

	t.Cleanup(func() {
		_, err := conn.Exec(
			`DELETE FROM users WHERE username = $1`,
			username,
		)
		if err != nil {
			t.Errorf("Could not clean up test user: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Create the user.
	user, err := store.CreateUser(
		ctx,
		username,
		"test-bcrypt-hash",
	)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// Verify the generated user information.
	if user.ID <= 0 {
		t.Fatal("Expected a valid user ID")
	}

	if user.Username != username {
		t.Fatalf("Expected username %q, got %q", username, user.Username)
	}

	if !user.Enabled {
		t.Fatal("Expected the new user to be enabled")
	}

	var roleName string

	err = conn.QueryRow(
		`SELECT r.name
		 FROM roles r
		 JOIN user_roles ur ON ur.role_id = r.id
		 WHERE ur.user_id = $1`,
		user.ID,
	).Scan(&roleName)

	if err != nil {
		t.Fatalf("Could not retrieve assigned role: %v", err)
	}

	if roleName != "ANALYST" {
		t.Fatalf("Expected ANALYST role, got %q", roleName)
	}
}

func TestGetUserByUsername(t *testing.T) {
	if os.Getenv("HIVE_DB_PASSWORD") == "" {
		t.Skip("HIVE_DB_PASSWORD is not set")
	}

	conn, err := Open()
	if err != nil {
		t.Fatalf("Could not connect to database: %v", err)
	}
	t.Cleanup(func() {
		conn.Close()
	})

	store := NewDBStore(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := store.GetUserByUsername(ctx, "JonSnow")
	if err != nil {
		t.Fatalf("GetUserByUsername failed: %v", err)
	}

	if user.Username != "JonSnow" {
		t.Fatalf("Expected JonSnow, got %q", user.Username)
	}

	if user.PasswordHash == "" {
		t.Fatal("Expected a stored password hash")
	}

	if !user.Enabled {
		t.Fatal("Expected user account to be enabled")
	}

	if user.Role != "ANALYST" {
		t.Fatalf("Expected ANALYST role, got %q", user.Role)
	}
}

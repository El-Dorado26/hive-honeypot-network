package auth

import (
	"os"
	"testing"
)

func TestGenerateAndValidateToken(t *testing.T) {
	// Set a test secret for JWT signing
	os.Setenv("HIVE_JWT_SECRET", "HIVE_Test_Secret_Key_1234567890!")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	// Generate a token
	tokenString, err := GenerateToken(3, "JonSnow", "ANALYST")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	if tokenString == "" {
		t.Fatal("Expected a JWT token, got an empty string")
	}

	// Validate the generated token
	claims, err := ValidateToken(tokenString)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	// Check the information stored inside the token
	if claims.UserID != 3 {
		t.Fatalf("Expected user ID 3, got %d", claims.UserID)
	}

	if claims.Username != "JonSnow" {
		t.Fatalf("Expected username JonSnow, got %s", claims.Username)
	}

	if claims.Role != "ANALYST" {
		t.Fatalf("Expected role ANALYST, got %s", claims.Role)
	}
}

func TestValidateTokenRejectsInvalidToken(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "HIVE_Test_Secret_Key_1234567890!")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	_, err := ValidateToken("this-is-not-a-valid-jwt")

	if err == nil {
		t.Fatal("Expected invalid token to be rejected")
	}
}

func TestGenerateTokenRejectsShortSecret(t *testing.T) {
	os.Setenv("HIVE_JWT_SECRET", "short-secret")
	defer os.Unsetenv("HIVE_JWT_SECRET")

	_, err := GenerateToken(3, "JonSnow", "ANALYST")

	if err == nil {
		t.Fatal("Expected short JWT secret to be rejected")
	}
}

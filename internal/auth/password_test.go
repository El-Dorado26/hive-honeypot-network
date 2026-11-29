package auth

import "testing"

func TestHashPassword(t *testing.T) {
	password := "HIVE_TestPassword123!"

	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}

	if hashedPassword == password {
		t.Fatal("Password was not hashed")
	}

	if err := CheckPassword(password, hashedPassword); err != nil {
		t.Fatal("Correct password was rejected")
	}
}

func TestCheckPasswordRejectsWrongPassword(t *testing.T) {
	password := "HIVE_TestPassword123!"
	wrongPassword := "WrongPassword123!"

	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}

	if err := CheckPassword(wrongPassword, hashedPassword); err == nil {
		t.Fatal("Wrong password was accepted")
	}
}

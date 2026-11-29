
package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)


type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`

	jwt.RegisteredClaims
}

//GenerateToken creates a signed JWT for an authenticated user
func GenerateToken(userID int64, username string, role string) (string, error) {
	secret := os.Getenv("HIVE_JWT_SECRET")

	if len(secret) < 32 {
		return "", errors.New("HIVE_JWT_SECRET must contain at least 32 characters")
	}

	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			Issuer:    "HIVE",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}

//ValidateToken verifies a JWT and returns its claims
func ValidateToken(tokenString string) (*Claims, error) {
	secret := os.Getenv("HIVE_JWT_SECRET")

	if len(secret) < 32 {
		return nil, errors.New("HIVE_JWT_SECRET must contain at least 32 characters")
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}

			return []byte(secret), nil
		},
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

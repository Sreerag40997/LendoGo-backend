package utils

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestPasswordHashingAndCheck(t *testing.T) {
	hash, err := HashPassword("StrongPass!123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "StrongPass!123" {
		t.Fatal("password hash must not equal plaintext")
	}
	if !CheckPasswordHash("StrongPass!123", hash) {
		t.Fatal("expected CheckPasswordHash to return true for valid password")
	}
	if CheckPasswordHash("WrongPass", hash) {
		t.Fatal("expected CheckPasswordHash to return false for invalid password")
	}
}

func TestGenerateTokenClaims(t *testing.T) {
	t.Setenv("JWT_SECRET", "unit_test_secret")

	tokenStr, err := GenerateToken("user-123", "user", "Test User", "test@example.com")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	parsed, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte("unit_test_secret"), nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("expected valid JWT, got err=%v", err)
	}

	claims := parsed.Claims.(jwt.MapClaims)
	if claims["user_id"] != "user-123" || claims["role"] != "user" || claims["email"] != "test@example.com" {
		t.Fatalf("unexpected JWT claims: %+v", claims)
	}
}

package auth

import (
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestMain(m *testing.M) {
	os.Setenv("JWT_SECRET", "test-jwt-secret-for-testing-only")
	code := m.Run()
	os.Unsetenv("JWT_SECRET")
	os.Exit(code)
}

func TestGenerateToken(t *testing.T) {
	userID := uuid.New()
	token, err := GenerateToken(userID, "admin")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("GenerateToken returned empty token")
	}
}

func TestValidateTokenValid(t *testing.T) {
	userID := uuid.New()
	token, err := GenerateToken(userID, "editor")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if claims.UserID != userID {
		t.Fatalf("ValidateToken userID: got %v, want %v", claims.UserID, userID)
	}
	if claims.Role != "editor" {
		t.Fatalf("ValidateToken role: got %q, want %q", claims.Role, "editor")
	}
}

func TestValidateTokenInvalid(t *testing.T) {
	_, err := ValidateToken("invalid-token-string")
	if err == nil {
		t.Fatal("ValidateToken with invalid token should fail")
	}
}

func TestValidateTokenExpired(t *testing.T) {
	userID := uuid.New()
	claims := &Claims{
		UserID: userID,
		Role:   "viewer",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("test-jwt-secret-for-testing-only"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	_, err = ValidateToken(tokenString)
	if err == nil {
		t.Fatal("ValidateToken with expired token should fail")
	}
}

func TestValidateTokenWrongSecret(t *testing.T) {
	userID := uuid.New()
	claims := &Claims{
		UserID: userID,
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("different-secret"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	_, err = ValidateToken(tokenString)
	if err == nil {
		t.Fatal("ValidateToken with wrong secret should fail")
	}
}

func TestValidateTokenMalformed(t *testing.T) {
	_, err := ValidateToken("eyJ.eyJ.")
	if err == nil {
		t.Fatal("ValidateToken with malformed token should fail")
	}
}

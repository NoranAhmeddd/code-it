package auth

import (
	"errors"
	"testing"
	"time"
)

func TestTokenGenerateAndVerify(t *testing.T) {
	mgr := NewTokenManager("test-secret", time.Hour)

	tok, err := mgr.GenerateToken(42, "alice", "Admin")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := mgr.ParseToken(tok)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserID != 42 || claims.Username != "alice" || claims.Role != "Admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if claims.IssuedAt == nil || claims.ExpiresAt == nil {
		t.Fatal("expected iat and exp claims to be set")
	}

	userID, err := mgr.VerifyToken(tok)
	if err != nil || userID != 42 {
		t.Fatalf("VerifyToken = (%d, %v), want (42, nil)", userID, err)
	}
}

func TestTokenRequiresConfiguredSecret(t *testing.T) {
	mgr := NewTokenManager("", time.Hour)
	if _, err := mgr.GenerateToken(1, "alice", "User"); !errors.Is(err, ErrMissingJWTSecret) {
		t.Fatalf("got err %v, want ErrMissingJWTSecret", err)
	}
}

func TestTokenRejectsTamperedOrWrongSecret(t *testing.T) {
	mgr1 := NewTokenManager("secret-one", time.Hour)
	mgr2 := NewTokenManager("secret-two", time.Hour)

	tok, err := mgr1.GenerateToken(7, "bob", "User")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	if _, err := mgr2.VerifyToken(tok); err == nil {
		t.Fatal("expected error when verifying token with wrong secret")
	}
	if _, err := mgr1.VerifyToken(tok + "tamper"); err == nil {
		t.Fatal("expected error when verifying tampered token")
	}
}

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := HashPassword("supersecret123")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if err := CheckPassword("supersecret123", hash); err != nil {
		t.Fatalf("CheckPassword failed for valid password: %v", err)
	}
	if err := CheckPassword("wrongpassword", hash); err == nil {
		t.Fatal("expected CheckPassword to fail for wrong password")
	}
}

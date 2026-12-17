package security

import (
	"testing"
	"time"
)

func TestGenerateAndParseToken(t *testing.T) {
	token, err := GenerateToken("secret", time.Hour, 42, "alice", RoleMini)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	claims, err := ParseToken("secret", token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if claims.UserID != 42 || claims.Username != "alice" || claims.Role != RoleMini {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := ParseToken("wrong", token); err == nil {
		t.Fatal("expected error with wrong secret")
	}
}

func TestParseExpiredToken(t *testing.T) {
	token, err := GenerateToken("secret", -time.Second, 42, "alice", RoleMini)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	if _, err := ParseToken("secret", token); err != ErrExpiredToken {
		t.Fatalf("expected ErrExpiredToken, got %v", err)
	}
}

func TestParseTokenRejectsAlgNone(t *testing.T) {
	// base64url({"alg":"none","typ":"JWT"}).base64url({"uid":1,"exp":9999999999}).
	token := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1aWQiOjEsImV4cCI6OTk5OTk5OTk5OX0."
	if _, err := ParseToken("secret", token); err == nil {
		t.Fatal("expected error for alg=none")
	}
}

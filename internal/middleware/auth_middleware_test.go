package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func authRouter(secret string) *gin.Engine {
	r := gin.New()
	r.Use(Auth(secret))
	r.GET("/protected", func(c *gin.Context) {
		id, _ := GetUserID(c)
		name, _ := GetUsername(c)
		c.JSON(http.StatusOK, gin.H{"uid": id, "username": name})
	})
	return r
}

func TestAuthMissingOrInvalidHeader(t *testing.T) {
	r := authRouter("secret")
	cases := []struct {
		name   string
		header string
	}{
		{"missing", ""},
		{"wrong scheme", "Token abc"},
		{"empty bearer", "Bearer   "},
		{"malformed token", "Bearer a.b"},
		{"wrong secret", "Bearer " + mustToken(t, "other", time.Hour)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("want 401, got %d", w.Code)
			}
		})
	}
}

func TestAuthSuccess(t *testing.T) {
	r := authRouter("secret")
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+mustToken(t, "secret", time.Hour))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !containsAll(w.Body.String(), `"uid":7`, `"username":"alice"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAuthExpiredToken(t *testing.T) {
	r := authRouter("secret")
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+mustToken(t, "secret", -time.Second))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", w.Code)
	}
}

func TestAuthContextGettersMissing(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	if _, ok := GetUserID(c); ok {
		t.Fatal("expected no user id")
	}
	if _, ok := GetUsername(c); ok {
		t.Fatal("expected no username")
	}
}

func TestParseTokenRejectsAlgNone(t *testing.T) {
	// base64url({"alg":"none","typ":"JWT"}).base64url({"uid":1,"exp":9999999999}).
	token := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1aWQiOjEsImV4cCI6OTk5OTk5OTk5OX0."
	if _, err := ParseToken("secret", token); err == nil {
		t.Fatal("expected error for alg=none")
	}
}

func mustToken(t *testing.T, secret string, ttl time.Duration) string {
	t.Helper()
	token, err := GenerateToken(secret, ttl, 7, "alice")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !contains(s, sub) {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/security"
)

func init() {
	gin.SetMode(gin.TestMode)
}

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

func mustToken(t *testing.T, secret string, ttl time.Duration, role string) string {
	t.Helper()
	token, err := security.GenerateToken(secret, ttl, 7, "alice", role)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestAuthMissingOrInvalidHeader(t *testing.T) {
	r := authRouter("secret")
	cases := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{"missing", "", http.StatusUnauthorized},
		{"wrong scheme", "Token abc", http.StatusUnauthorized},
		{"empty bearer", "Bearer   ", http.StatusUnauthorized},
		{"malformed token", "Bearer a.b", http.StatusUnauthorized},
		{"wrong secret", "Bearer " + mustToken(t, "other", time.Hour, security.RoleMini), http.StatusUnauthorized},
		{"admin role token", "Bearer " + mustToken(t, "secret", time.Hour, security.RoleAdmin), http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d", tc.wantStatus, w.Code)
			}
		})
	}
}

func TestAuthSuccess(t *testing.T) {
	r := authRouter("secret")
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+mustToken(t, "secret", time.Hour, security.RoleMini))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !containsAll(body, `"uid":7`, `"username":"alice"`) {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestAuthExpiredToken(t *testing.T) {
	r := authRouter("secret")
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+mustToken(t, "secret", -time.Second, security.RoleMini))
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

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !contains(s, sub) {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

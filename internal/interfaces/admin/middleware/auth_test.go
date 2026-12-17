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
		id, _ := GetAdminID(c)
		name, _ := GetAdminUsername(c)
		c.JSON(http.StatusOK, gin.H{"id": id, "username": name})
	})
	return r
}

func mustToken(t *testing.T, secret string, ttl time.Duration, role string) string {
	t.Helper()
	token, err := security.GenerateToken(secret, ttl, 0, "admin", role)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestAuthRejectsInvalidAndMiniToken(t *testing.T) {
	r := authRouter("admin-secret")
	cases := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{"missing", "", http.StatusUnauthorized},
		{"wrong scheme", "Token abc", http.StatusUnauthorized},
		{"empty bearer", "Bearer   ", http.StatusUnauthorized},
		{"malformed token", "Bearer a.b", http.StatusUnauthorized},
		{"wrong secret", "Bearer " + mustToken(t, "other", time.Hour, security.RoleAdmin), http.StatusUnauthorized},
		{"mini role token", "Bearer " + mustToken(t, "admin-secret", time.Hour, security.RoleMini), http.StatusForbidden},
		{"expired", "Bearer " + mustToken(t, "admin-secret", -time.Second, security.RoleAdmin), http.StatusUnauthorized},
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

func TestAuthAdminSuccess(t *testing.T) {
	r := authRouter("admin-secret")
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+mustToken(t, "admin-secret", time.Hour, security.RoleAdmin))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if w.Body.String() != `{"id":0,"username":"admin"}` {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestAuthContextGettersMissing(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	if _, ok := GetAdminID(c); ok {
		t.Fatal("expected no admin id")
	}
	if _, ok := GetAdminUsername(c); ok {
		t.Fatal("expected no admin username")
	}
}

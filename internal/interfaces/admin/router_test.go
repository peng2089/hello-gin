package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/domain/user"
	"hello-gin/internal/infra/security"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type stubService struct{}

func (stubService) Register(context.Context, user.RegisterParams) (*user.User, error) {
	return nil, nil
}
func (stubService) Login(context.Context, string, string) (*user.User, error) { return nil, nil }
func (stubService) GetByID(context.Context, int64) (*user.User, error)        { return nil, nil }
func (stubService) List(context.Context, int, int) ([]*user.User, int64, error) {
	return []*user.User{{ID: 1, Username: "alice"}}, 1, nil
}

func TestHealthAndAdminLogin(t *testing.T) {
	r := SetupRouter(stubService{}, "admin", "pass123", "admin-secret", time.Hour)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ok"`) ||
		!strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("unexpected health response: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing X-Request-ID header")
	}

	req := httptest.NewRequest(http.MethodPost, "/admin/api/v1/login", strings.NewReader(`{"username":"admin","password":"pass123"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"token"`) {
		t.Fatalf("unexpected login response: %d %s", w.Code, w.Body.String())
	}
}

func TestAdminProtectedRequiresAdminToken(t *testing.T) {
	r := SetupRouter(stubService{}, "admin", "pass123", "admin-secret", time.Hour)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/api/v1/users", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401 without token, got %d", w.Code)
	}

	// mini token 不能访问 admin 接口
	miniToken, err := security.GenerateToken("mini-secret", time.Hour, 1, "alice", security.RoleMini)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/admin/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+miniToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("mini token must be rejected, got %d", w.Code)
	}

	adminToken, err := security.GenerateToken("admin-secret", time.Hour, 0, "admin", security.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/admin/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"username":"alice"`) {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}

func TestAdminNotFoundJSON(t *testing.T) {
	r := SetupRouter(stubService{}, "admin", "pass123", "admin-secret", time.Hour)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/not-exist", nil))
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"code":40401`) {
		t.Fatalf("unexpected 404 response: %d %s", w.Code, w.Body.String())
	}
}

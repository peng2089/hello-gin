package mini

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/domain/user"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type stubService struct{}

func (stubService) Register(context.Context, user.RegisterParams) (*user.User, error) {
	return &user.User{ID: 1, Username: "alice"}, nil
}
func (stubService) Login(context.Context, string, string) (*user.User, error) {
	return &user.User{ID: 1, Username: "alice"}, nil
}
func (stubService) GetByID(context.Context, int64) (*user.User, error) {
	return &user.User{ID: 1, Username: "alice"}, nil
}

func TestHealthAndMiddleware(t *testing.T) {
	r := SetupRouter(stubService{}, "secret", time.Hour)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"ok"`) ||
		!strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("unexpected health response: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing X-Request-ID header")
	}
}

func TestRegisterInvalidJSON(t *testing.T) {
	r := SetupRouter(stubService{}, "secret", time.Hour)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/register", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestProfileRequiresAuth(t *testing.T) {
	r := SetupRouter(stubService{}, "secret", time.Hour)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNotFoundAndMethodNotAllowedReturnJSON(t *testing.T) {
	r := SetupRouter(stubService{}, "secret", time.Hour)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/not-exist", nil))
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"code":40401`) {
		t.Fatalf("unexpected 404 response: %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"request_id"`) {
		t.Fatalf("missing request_id: %s", w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/health", nil))
	if w.Code != http.StatusMethodNotAllowed || !strings.Contains(w.Body.String(), `"code":40501`) {
		t.Fatalf("unexpected 405 response: %d %s", w.Code, w.Body.String())
	}
}

func TestRegisterBindErrorDetails(t *testing.T) {
	r := SetupRouter(stubService{}, "secret", time.Hour)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/register", strings.NewReader(`{"username":"alice"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"code":40001`) ||
		!strings.Contains(w.Body.String(), `"password":"不能为空"`) {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}

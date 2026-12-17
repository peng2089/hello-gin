package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/domain/user"
	"hello-gin/internal/infra/security"
)

type mockUserService struct {
	listFn func(ctx context.Context, limit, offset int) ([]*user.User, int64, error)
}

func (m *mockUserService) List(ctx context.Context, limit, offset int) ([]*user.User, int64, error) {
	return m.listFn(ctx, limit, offset)
}

func init() {
	gin.SetMode(gin.TestMode)
}

func TestAdminLoginSuccessAndFailure(t *testing.T) {
	h := NewAuthHandler("admin", "pass123", "admin-secret", time.Hour)
	r := gin.New()
	r.POST("/login", h.Login)

	do := func(body string) (int, map[string]any) {
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var resp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return w.Code, resp
	}

	code, _ := do(`{"username":"admin"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", code)
	}

	code, body := do(`{"username":"admin","password":"wrong"}`)
	if code != http.StatusUnauthorized || body["code"].(float64) != 20101 {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}

	code, body = do(`{"username":"admin","password":"pass123"}`)
	if code != http.StatusOK || body["message"] != "登录成功" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
	data := body["data"].(map[string]any)
	token, _ := data["token"].(string)
	adminInfo, _ := data["admin"].(map[string]any)
	if token == "" || adminInfo["username"] != "admin" || data["expires_at"].(float64) <= 0 {
		t.Fatalf("unexpected login data: %+v", data)
	}
	claims, err := security.ParseToken("admin-secret", token)
	if err != nil || claims.Role != security.RoleAdmin {
		t.Fatalf("invalid admin token: %+v %v", claims, err)
	}
}

func TestUserList(t *testing.T) {
	var gotCtx context.Context
	svc := &mockUserService{
		listFn: func(ctx context.Context, limit, offset int) ([]*user.User, int64, error) {
			gotCtx = ctx
			if limit != 10 || offset != 5 {
				t.Fatalf("unexpected paging: %d %d", limit, offset)
			}
			return []*user.User{{ID: 1, Username: "alice", Email: "a@example.com"}}, 1, nil
		},
	}
	h := NewUserHandler(svc)
	r := gin.New()
	r.GET("/users", h.List)

	type ctxKey struct{}
	req := httptest.NewRequest(http.MethodGet, "/users?limit=10&offset=5", nil)
	req = req.WithContext(context.WithValue(context.Background(), ctxKey{}, "trace"))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if gotCtx == nil || gotCtx.Value(ctxKey{}) != "trace" {
		t.Fatal("request ctx not propagated to service")
	}
	body := w.Body.String()
	for _, want := range []string{`"username":"alice"`, `"total":1`, `"limit":10`, `"offset":5`} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %s: %s", want, body)
		}
	}
}

func TestUserListBadPagingAndError(t *testing.T) {
	svc := &mockUserService{
		listFn: func(context.Context, int, int) ([]*user.User, int64, error) {
			return nil, 0, errors.New("boom")
		},
	}
	h := NewUserHandler(svc)
	r := gin.New()
	r.GET("/users", h.List)

	for _, tc := range []struct {
		query string
		field string
	}{
		{"limit=abc", "limit"},
		{"limit=0", "limit"},
		{"offset=-1", "offset"},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/users?"+tc.query, nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s: want 400, got %d", tc.query, w.Code)
		}
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		details, _ := body["details"].(map[string]any)
		if _, ok := details[tc.field]; !ok {
			t.Fatalf("%s: missing detail %s: %+v", tc.query, tc.field, body)
		}
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/users", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

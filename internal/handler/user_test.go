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

	"hello-gin/internal/middleware"
	"hello-gin/internal/model"
	"hello-gin/internal/pkg/errs"
	"hello-gin/internal/service"
)

type mockUserService struct {
	registerFn func(ctx context.Context, p service.RegisterParams) (*model.User, error)
	loginFn    func(ctx context.Context, username, password string) (*model.User, error)
	getByIDFn  func(ctx context.Context, id int64) (*model.User, error)
}

func (m *mockUserService) Register(ctx context.Context, p service.RegisterParams) (*model.User, error) {
	return m.registerFn(ctx, p)
}

func (m *mockUserService) Login(ctx context.Context, username, password string) (*model.User, error) {
	return m.loginFn(ctx, username, password)
}

func (m *mockUserService) GetByID(ctx context.Context, id int64) (*model.User, error) {
	return m.getByIDFn(ctx, id)
}

func init() {
	gin.SetMode(gin.TestMode)
}

func setupRouter(svc UserService) *gin.Engine {
	h := NewUserHandler(svc, "test-secret", time.Hour)
	r := gin.New()
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	return r
}

func doJSON(r *gin.Engine, path, body string) (int, map[string]any) {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

func TestRegisterSuccess(t *testing.T) {
	svc := &mockUserService{
		registerFn: func(_ context.Context, p service.RegisterParams) (*model.User, error) {
			if p.Username != "alice" || p.Email != "a@example.com" {
				t.Fatalf("unexpected params: %+v", p)
			}
			return &model.User{ID: 1, Username: "alice", Email: "a@example.com", CreatedAt: 100}, nil
		},
	}
	code, body := doJSON(setupRouter(svc), "/register", `{"username":"alice","password":"123456","email":"a@example.com"}`)
	if code != http.StatusOK || body["message"] != "注册成功" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
	data := body["data"].(map[string]any)
	if data["username"] != "alice" || data["created_at"].(float64) != 100 {
		t.Fatalf("unexpected data: %+v", data)
	}
	if _, ok := data["password"]; ok {
		t.Fatal("password must not be exposed")
	}
}

func TestRegisterBadRequest(t *testing.T) {
	svc := &mockUserService{
		registerFn: func(context.Context, service.RegisterParams) (*model.User, error) {
			t.Fatal("service should not be called")
			return nil, nil
		},
	}
	code, body := doJSON(setupRouter(svc), "/register", `{"username":"alice"}`)
	if code != http.StatusBadRequest || body["code"].(float64) != 400 {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestRegisterServiceError(t *testing.T) {
	svc := &mockUserService{
		registerFn: func(context.Context, service.RegisterParams) (*model.User, error) {
			return nil, errs.New(1003, "用户名已存在", http.StatusConflict)
		},
	}
	code, body := doJSON(setupRouter(svc), "/register", `{"username":"alice","password":"123456"}`)
	if code != http.StatusConflict || body["code"].(float64) != 1003 {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestLoginSuccess(t *testing.T) {
	svc := &mockUserService{
		loginFn: func(_ context.Context, username, password string) (*model.User, error) {
			if username != "alice" || password != "123456" {
				t.Fatalf("unexpected credentials: %s %s", username, password)
			}
			return &model.User{ID: 2, Username: "alice", CreatedAt: 200}, nil
		},
	}
	code, body := doJSON(setupRouter(svc), "/login", `{"username":"alice","password":"123456"}`)
	if code != http.StatusOK || body["message"] != "登录成功" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
	data := body["data"].(map[string]any)
	if data["id"].(float64) != 2 || data["username"] != "alice" {
		t.Fatalf("unexpected data: %+v", data)
	}
	token, ok := data["token"].(string)
	if !ok || token == "" {
		t.Fatalf("missing token: %+v", data)
	}
	if _, err := middleware.ParseToken("test-secret", token); err != nil {
		t.Fatalf("issued token invalid: %v", err)
	}
}

func TestLoginBadRequestAndError(t *testing.T) {
	svc := &mockUserService{
		loginFn: func(context.Context, string, string) (*model.User, error) {
			return nil, service.ErrPasswordIncorrect
		},
	}
	r := setupRouter(svc)

	code, _ := doJSON(r, "/login", `{"username":"alice"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", code)
	}

	code, body := doJSON(r, "/login", `{"username":"alice","password":"wrong"}`)
	if code != http.StatusUnauthorized || body["code"].(float64) != 1002 {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestRegisterUnknownError(t *testing.T) {
	svc := &mockUserService{
		registerFn: func(context.Context, service.RegisterParams) (*model.User, error) {
			return nil, errors.New("boom")
		},
	}
	code, body := doJSON(setupRouter(svc), "/register", `{"username":"alice","password":"123456"}`)
	if code != http.StatusInternalServerError || body["code"].(float64) != 500 {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

type ctxKey struct{}

func TestHandlerPassesRequestContext(t *testing.T) {
	want := "trace-ctx"
	svc := &mockUserService{
		registerFn: func(ctx context.Context, _ service.RegisterParams) (*model.User, error) {
			if ctx.Value(ctxKey{}) != want {
				t.Fatalf("register ctx not propagated: %v", ctx.Value(ctxKey{}))
			}
			return &model.User{ID: 1, Username: "alice"}, nil
		},
		loginFn: func(ctx context.Context, _, _ string) (*model.User, error) {
			if ctx.Value(ctxKey{}) != want {
				t.Fatalf("login ctx not propagated: %v", ctx.Value(ctxKey{}))
			}
			return &model.User{ID: 1, Username: "alice"}, nil
		},
		getByIDFn: func(ctx context.Context, _ int64) (*model.User, error) {
			if ctx.Value(ctxKey{}) != want {
				t.Fatalf("profile ctx not propagated: %v", ctx.Value(ctxKey{}))
			}
			return &model.User{ID: 1, Username: "alice"}, nil
		},
	}
	r := setupRouter(svc)

	for _, tc := range []struct{ path, body string }{
		{"/register", `{"username":"alice","password":"123456"}`},
		{"/login", `{"username":"alice","password":"123456"}`},
	} {
		req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
		req = req.WithContext(context.WithValue(context.Background(), ctxKey{}, want))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: want 200, got %d: %s", tc.path, w.Code, w.Body.String())
		}
	}
}

func TestProfileSuccess(t *testing.T) {
	svc := &mockUserService{
		getByIDFn: func(_ context.Context, id int64) (*model.User, error) {
			if id != 7 {
				t.Fatalf("unexpected user id: %d", id)
			}
			return &model.User{ID: 7, Username: "alice", Email: "a@example.com", CreatedAt: 100}, nil
		},
	}
	h := NewUserHandler(svc, "test-secret", time.Hour)
	r := gin.New()
	r.Use(middleware.Auth("test-secret"))
	r.GET("/profile", h.Profile)

	token, err := middleware.GenerateToken("test-secret", time.Hour, 7, "alice")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"username":"alice"`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestProfileUnauthorizedAndNotFound(t *testing.T) {
	svc := &mockUserService{
		getByIDFn: func(context.Context, int64) (*model.User, error) {
			return nil, service.ErrUserNotFound
		},
	}
	h := NewUserHandler(svc, "test-secret", time.Hour)
	r := gin.New()
	r.Use(middleware.Auth("test-secret"))
	r.GET("/profile", h.Profile)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/profile", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401 without token, got %d", w.Code)
	}

	token, err := middleware.GenerateToken("test-secret", time.Hour, 7, "alice")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401 when user missing, got %d", w.Code)
	}
}

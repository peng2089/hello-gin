package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func perform(fn func(c *gin.Context)) (int, map[string]any) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(RequestIDKey, "rid-test")
	fn(c)
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w.Code, body
}

func TestSuccess(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		Success(c, gin.H{"a": 1})
	})
	if code != http.StatusOK || body["code"].(float64) != 0 || body["message"] != "ok" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
	if body["request_id"] != "rid-test" {
		t.Fatalf("missing request_id: %+v", body)
	}
}

func TestSuccessWithMessage(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		SuccessWithMessage(c, "成功", gin.H{"a": 1})
	})
	if code != http.StatusOK || body["code"].(float64) != 0 || body["message"] != "成功" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestErrorAppError(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		Error(c, New(1001, "业务错误", http.StatusConflict))
	})
	if code != http.StatusConflict || body["code"].(float64) != 1001 || body["message"] != "业务错误" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestErrorWrappedBusinessError(t *testing.T) {
	wrapped := fmt.Errorf("查询用户失败: %w", New(10101, "用户不存在", http.StatusNotFound))
	code, body := perform(func(c *gin.Context) {
		Error(c, wrapped)
	})
	if code != http.StatusNotFound || body["code"].(float64) != 10101 {
		t.Fatalf("wrapped error not mapped: %d %+v", code, body)
	}
}

func TestErrorUnknown(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		Error(c, errors.New("boom"))
	})
	if code != http.StatusInternalServerError || body["code"].(float64) != 50000 || body["message"] != "服务器内部错误" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
	if _, ok := body["data"]; ok {
		t.Fatalf("data should be omitted on error: %+v", body)
	}
}

func TestErrorWithDetailsAndBindError(t *testing.T) {
	type req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	code, body := perform(func(c *gin.Context) {
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"username":""}`))
		c.Request.Header.Set("Content-Type", "application/json")
		var r req
		if err := c.ShouldBindJSON(&r); err != nil {
			BindError(c, &r, err)
		}
	})
	if code != http.StatusBadRequest || body["code"].(float64) != 40001 {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
	details := body["details"].(map[string]any)
	if details["username"] != "不能为空" || details["password"] != "不能为空" {
		t.Fatalf("unexpected details: %+v", details)
	}
}

func TestBindErrorUsesJSONTagsAndNestedFields(t *testing.T) {
	type address struct {
		City string `json:"city_name" binding:"required"`
	}
	type profile struct {
		UserID string  `json:"user_id" binding:"required"`
		Addr   address `json:"address"`
	}
	code, body := perform(func(c *gin.Context) {
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"user_id":"","address":{}}`))
		c.Request.Header.Set("Content-Type", "application/json")
		var p profile
		if err := c.ShouldBindJSON(&p); err != nil {
			BindError(c, &p, err)
		}
	})
	if code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", code)
	}
	details := body["details"].(map[string]any)
	if details["user_id"] != "不能为空" || details["address.city_name"] != "不能为空" {
		t.Fatalf("unexpected details: %+v", details)
	}
}

func TestBindErrorInvalidBody(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{bad}`))
		c.Request.Header.Set("Content-Type", "application/json")
		var r struct {
			Username string `json:"username" binding:"required"`
		}
		if err := c.ShouldBindJSON(&r); err != nil {
			BindError(c, &r, err)
		}
	})
	if code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", code)
	}
	details := body["details"].(map[string]any)
	if details["body"] != "请求体格式错误" {
		t.Fatalf("unexpected details: %+v", details)
	}
}

func TestServerErrorLogsOriginalError(t *testing.T) {
	var buf bytes.Buffer
	orig := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(orig)

	code, _ := perform(func(c *gin.Context) {
		Error(c, errors.New("db exploded"))
	})
	if code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", code)
	}
	out := buf.String()
	for _, want := range []string{"[error]", "request_id=rid-test", "db exploded", "status=500"} {
		if !strings.Contains(out, want) {
			t.Fatalf("log missing %q: %s", want, out)
		}
	}
}

func TestCORS(t *testing.T) {
	r := gin.New()
	r.Use(CORS())
	r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("want 204 for preflight, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("missing CORS header")
	}
}

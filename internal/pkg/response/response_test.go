package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/pkg/errs"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func perform(fn func(c *gin.Context)) (int, map[string]any) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	fn(c)
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w.Code, body
}

func TestSuccess(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		Success(c, gin.H{"a": 1})
	})
	if code != http.StatusOK || body["code"].(float64) != 200 || body["message"] != "ok" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestSuccessWithMessage(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		SuccessWithMessage(c, "成功", gin.H{"a": 1})
	})
	if code != http.StatusOK || body["message"] != "成功" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestErrorAppError(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		Error(c, errs.New(1001, "业务错误", http.StatusConflict))
	})
	if code != http.StatusConflict || body["code"].(float64) != 1001 || body["message"] != "业务错误" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
}

func TestErrorUnknown(t *testing.T) {
	code, body := perform(func(c *gin.Context) {
		Error(c, errors.New("boom"))
	})
	if code != http.StatusInternalServerError || body["code"].(float64) != 500 || body["message"] != "服务器内部错误" {
		t.Fatalf("unexpected response: %d %+v", code, body)
	}
	if _, ok := body["data"]; ok {
		t.Fatalf("data should be omitted on error: %+v", body)
	}
}

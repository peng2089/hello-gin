package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuditLogsWriteRequests(t *testing.T) {
	var buf bytes.Buffer
	orig := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(orig)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(AdminUsernameKey, "admin")
		c.Next()
	}, Audit())
	r.POST("/users", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/users", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/users", nil))
	out := buf.String()
	if !strings.Contains(out, "[audit]") || !strings.Contains(out, "admin=admin") ||
		!strings.Contains(out, "method=POST") || !strings.Contains(out, "path=/users") {
		t.Fatalf("unexpected audit log: %q", out)
	}

	buf.Reset()
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/users", nil))
	if buf.Len() != 0 {
		t.Fatalf("GET should not write audit log: %q", buf.String())
	}
}

package errs

import (
	"net/http"
	"testing"
)

func TestNew(t *testing.T) {
	e := New(1001, "msg", http.StatusBadRequest)
	if e.Code != 1001 || e.Message != "msg" || e.HTTPStatus != http.StatusBadRequest {
		t.Fatalf("unexpected error: %+v", e)
	}
	if e.Error() != "msg" {
		t.Fatalf("unexpected Error(): %s", e.Error())
	}
}

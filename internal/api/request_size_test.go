package api

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOversizedJSONReturnsRequestEntityTooLarge(t *testing.T) {
	a := NewApplication()
	body := `{"title":"` + strings.Repeat("x", 1<<20) + `","source":"archive"}`
	req := httptest.NewRequest("POST", "/sessions", bytes.NewBufferString(body))
	resp := httptest.NewRecorder()
	a.Handler().ServeHTTP(resp, req)
	if resp.Code != 413 {
		t.Fatalf("status=%d body=%s", resp.Code, resp.Body.String())
	}
}
func TestSmallJSONStillCreatesSession(t *testing.T) {
	a := NewApplication()
	req := httptest.NewRequest("POST", "/sessions", strings.NewReader(`{"title":"Small","source":"archive"}`))
	resp := httptest.NewRecorder()
	a.Handler().ServeHTTP(resp, req)
	if resp.Code != 201 {
		t.Fatalf("status=%d", resp.Code)
	}
}

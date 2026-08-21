package api

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCanceledCreateSessionDoesNotPersist(t *testing.T) {
	a := NewApplication()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(http.MethodPost, "/sessions", bytes.NewBufferString(`{"title":"取消卷","source":"馆藏"}`)).WithContext(ctx)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	a.Handler().ServeHTTP(response, request)
	if response.Code == http.StatusCreated {
		t.Fatalf("canceled request created session: %s", response.Body.String())
	}
	if got := len(a.repository.ListSessions()); got != 0 {
		t.Fatalf("canceled request persisted %d sessions", got)
	}
}
func TestLiveCreateSessionStillPersists(t *testing.T) {
	a := NewApplication()
	request := httptest.NewRequest(http.MethodPost, "/sessions", bytes.NewBufferString(`{"title":"正常卷","source":"馆藏"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	a.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status=%d", response.Code)
	}
	if got := len(a.repository.ListSessions()); got != 1 {
		t.Fatalf("sessions=%d", got)
	}
}

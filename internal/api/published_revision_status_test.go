package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func frozenReq(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func frozenID(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var x struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	return x.ID
}
func frozenSession(t *testing.T, h http.Handler) string {
	t.Helper()
	s := frozenID(t, frozenReq(t, h, http.MethodPost, "/sessions", `{"title":"封存卷","source":"馆藏"}`))
	f := frozenID(t, frozenReq(t, h, http.MethodPost, "/sessions/"+s+"/folios", `{"label":"f.1r","excerpt":"摘录"}`))
	r := frozenID(t, frozenReq(t, h, http.MethodPost, "/sessions/"+s+"/folios/"+f+"/revisions", `{"text":"可发布的正文"}`))
	if got := frozenReq(t, h, http.MethodPost, "/sessions/"+s+"/revisions/"+r+"/review", `{"decision":"approved","reason":"核对完成","reviewer":"校阅员"}`).Code; got != http.StatusOK {
		t.Fatalf("review=%d", got)
	}
	if got := frozenReq(t, h, http.MethodPost, "/sessions/"+s+"/editions", `{}`).Code; got != http.StatusCreated {
		t.Fatalf("edition=%d", got)
	}
	return s
}
func TestPublishedSessionRevisionReturnsConflict(t *testing.T) {
	h := NewApplication().Handler()
	s := frozenSession(t, h)
	response := frozenReq(t, h, http.MethodPost, "/sessions/"+s+"/folios/folio-missing/revisions", `{"text":"后来补录的正文"}`)
	if response.Code != http.StatusConflict {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
func TestUnknownSessionRevisionStillReturnsNotFound(t *testing.T) {
	h := NewApplication().Handler()
	response := frozenReq(t, h, http.MethodPost, "/sessions/missing/folios/missing/revisions", `{"text":"无效提交"}`)
	if response.Code != http.StatusNotFound {
		t.Fatalf("status=%d", response.Code)
	}
}

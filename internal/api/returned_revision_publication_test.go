package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func returnedReq(t *testing.T, h http.Handler, m, p, b string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(m, p, bytes.NewBufferString(b))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func returnedID(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var x struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	return x.ID
}
func TestReturnedRevisionCannotBePublished(t *testing.T) {
	h := NewApplication().Handler()
	s := returnedID(t, returnedReq(t, h, http.MethodPost, "/sessions", `{"title":"退回卷","source":"馆藏"}`))
	f := returnedID(t, returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/folios", `{"label":"f.1r","excerpt":"摘录"}`))
	r := returnedID(t, returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/folios/"+f+"/revisions", `{"text":"需要退回的文字"}`))
	if got := returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/revisions/"+r+"/review", `{"decision":"returned","reason":"原文不符请重录","reviewer":"校阅员"}`).Code; got != http.StatusOK {
		t.Fatalf("review=%d", got)
	}
	published := returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/editions", `{}`)
	if published.Code == http.StatusCreated || strings.Contains(published.Body.String(), "需要退回的文字") {
		t.Fatalf("returned text was publishable: status=%d body=%s", published.Code, published.Body.String())
	}
}
func TestApprovedRevisionRemainsPublishable(t *testing.T) {
	h := NewApplication().Handler()
	s := returnedID(t, returnedReq(t, h, http.MethodPost, "/sessions", `{"title":"通过卷","source":"馆藏"}`))
	f := returnedID(t, returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/folios", `{"label":"f.1r","excerpt":"摘录"}`))
	r := returnedID(t, returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/folios/"+f+"/revisions", `{"text":"可以发布的文字"}`))
	_ = returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/revisions/"+r+"/review", `{"decision":"approved","reason":"校对完成","reviewer":"校阅员"}`)
	if got := returnedReq(t, h, http.MethodPost, "/sessions/"+s+"/editions", `{}`).Code; got != http.StatusCreated {
		t.Fatalf("approved publish=%d", got)
	}
}

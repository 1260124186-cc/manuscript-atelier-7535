package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func publicationRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
func publicationID(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var value struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	return value.ID
}
func TestEditionExcludesPendingRevision(t *testing.T) {
	handler := NewApplication().Handler()
	session := publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions", `{"title":"边稿","source":"馆藏"}`))
	first := publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/folios", `{"label":"f.1r","excerpt":"首叶摘录"}`))
	approved := publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/folios/"+first+"/revisions", `{"text":"已校定的正文"}`))
	if got := publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/revisions/"+approved+"/review", `{"decision":"approved","reason":"已核对原页","reviewer":"校阅员"}`).Code; got != http.StatusOK {
		t.Fatalf("review status=%d", got)
	}
	second := publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/folios", `{"label":"f.2r","excerpt":"次叶摘录"}`))
	_ = publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/folios/"+second+"/revisions", `{"text":"未经审校的段落"}`))
	response := publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/editions", `{}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("publish status=%d body=%s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "未经审校的段落") {
		t.Fatalf("pending transcription leaked into edition: %s", response.Body.String())
	}
}
func TestEditionKeepsAllApprovedRevisions(t *testing.T) {
	handler := NewApplication().Handler()
	session := publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions", `{"title":"合稿","source":"馆藏"}`))
	for _, item := range []struct{ label, text string }{{"f.1r", "第一段已校文字"}, {"f.2r", "第二段已校文字"}} {
		folio := publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/folios", `{"label":"`+item.label+`","excerpt":"摘录"}`))
		revision := publicationID(t, publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/folios/"+folio+"/revisions", `{"text":"`+item.text+`"}`))
		_ = publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/revisions/"+revision+"/review", `{"decision":"approved","reason":"内容已核对","reviewer":"校阅员"}`)
	}
	response := publicationRequest(t, handler, http.MethodPost, "/sessions/"+session+"/editions", `{}`)
	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), "第一段已校文字") || !strings.Contains(response.Body.String(), "第二段已校文字") {
		t.Fatalf("approved texts missing: status=%d body=%s", response.Code, response.Body.String())
	}
}

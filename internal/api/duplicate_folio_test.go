package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func duplicateReq(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func duplicateID(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var x struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	return x.ID
}
func TestDuplicateFolioErrorDoesNotPersistSecondFolio(t *testing.T) {
	h := NewApplication().Handler()
	session := duplicateID(t, duplicateReq(t, h, http.MethodPost, "/sessions", `{"title":"卷册","source":"馆藏"}`))
	if got := duplicateReq(t, h, http.MethodPost, "/sessions/"+session+"/folios", `{"label":"f.1r","excerpt":"原始摘录"}`).Code; got != http.StatusCreated {
		t.Fatalf("first=%d", got)
	}
	if got := duplicateReq(t, h, http.MethodPost, "/sessions/"+session+"/folios", `{"label":"f.1r","excerpt":"重复摘录"}`).Code; got != http.StatusConflict {
		t.Fatalf("duplicate=%d", got)
	}
	view := duplicateReq(t, h, http.MethodGet, "/sessions/"+session, "")
	var x struct {
		Folios []struct {
			Label string `json:"label"`
		} `json:"folios"`
	}
	if err := json.Unmarshal(view.Body.Bytes(), &x); err != nil {
		t.Fatal(err)
	}
	if len(x.Folios) != 1 {
		t.Fatalf("duplicate error left %d folios", len(x.Folios))
	}
}
func TestDifferentFolioLabelsRemainCreatable(t *testing.T) {
	h := NewApplication().Handler()
	session := duplicateID(t, duplicateReq(t, h, http.MethodPost, "/sessions", `{"title":"卷册","source":"馆藏"}`))
	for _, label := range []string{"f.1r", "f.2r"} {
		if got := duplicateReq(t, h, http.MethodPost, "/sessions/"+session+"/folios", `{"label":"`+label+`","excerpt":"摘录"}`).Code; got != http.StatusCreated {
			t.Fatalf("%s=%d", label, got)
		}
	}
}

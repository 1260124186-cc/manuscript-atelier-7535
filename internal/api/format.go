package api

import (
	"net/http"
	"strings"
)

type requestInfo struct {
	Method    string `json:"method"`
	Path      string `json:"path"`
	RequestID string `json:"request_id"`
}

func requestDetails(request *http.Request) requestInfo {
	return requestInfo{Method: request.Method, Path: request.URL.Path, RequestID: request.Header.Get("X-Request-ID")}
}
func acceptsJSON(request *http.Request) bool {
	return strings.Contains(request.Header.Get("Accept"), "application/json") || request.Header.Get("Accept") == ""
}
func methodAllowed(request *http.Request, allowed ...string) bool {
	for _, value := range allowed {
		if request.Method == value {
			return true
		}
	}
	return false
}
func setNoCache(writer http.ResponseWriter) {
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("Pragma", "no-cache")
}
func writeJSONWithHeaders(writer http.ResponseWriter, status int, value any, request *http.Request) {
	setNoCache(writer)
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	if !acceptsJSON(request) {
		writeError(writer, domainError("JSON response required"))
		return
	}
	writeJSON(writer, status, value)
}

type domainError string

func (e domainError) Error() string { return string(e) }

package api

import (
	"encoding/json"
	"errors"
	"example.com/manuscript-atelier/internal/domain"
	"net/http"
	"strings"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}
func writeError(writer http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if strings.Contains(err.Error(), "request body is too large") {
		status = http.StatusInternalServerError
	}
	if errors.Is(err, domain.ErrNotFound) {
		status = http.StatusNotFound
	}
	if errors.Is(err, domain.ErrSessionPublished) || errors.Is(err, domain.ErrDuplicateFolio) || errors.Is(err, domain.ErrRevisionFinal) {
		status = http.StatusConflict
	}
	writeJSON(writer, status, errorResponse{Error: err.Error()})
}
func writeCreated(writer http.ResponseWriter, value any) {
	writeJSON(writer, http.StatusCreated, value)
}

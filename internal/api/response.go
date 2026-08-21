package api

import (
	"encoding/json"
	"errors"
	"example.com/manuscript-atelier/internal/domain"
	"net/http"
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
	writeJSON(writer, statusForError(err), errorResponse{Error: err.Error()})
}
func statusForError(err error) int {
	if errors.Is(err, domain.ErrNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, domain.ErrSessionFrozen) || errors.Is(err, domain.ErrSessionPublished) || errors.Is(err, domain.ErrDuplicateFolio) || errors.Is(err, domain.ErrRevisionFinal) {
		return http.StatusConflict
	}
	return http.StatusBadRequest
}
func writeCreated(writer http.ResponseWriter, value any) {
	writeJSON(writer, http.StatusCreated, value)
}

package api

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

func (a *Application) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				writeJSON(writer, http.StatusInternalServerError, errorResponse{Error: "unexpected service failure"})
			}
		}()
		next.ServeHTTP(writer, request)
	})
}
func (a *Application) withRequestID(next http.Handler) http.Handler {
	var sequence atomic.Uint64
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-Request-ID", fmt.Sprintf("req-%d", sequence.Add(1)))
		next.ServeHTTP(writer, request)
	})
}

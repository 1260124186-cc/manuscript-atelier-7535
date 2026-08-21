package api

import (
	"encoding/json"
	"example.com/manuscript-atelier/internal/domain"
	"net/http"
)

type sessionRequest struct {
	Title  string `json:"title"`
	Source string `json:"source"`
}
type folioRequest struct {
	Label   string `json:"label"`
	Excerpt string `json:"excerpt"`
}
type revisionRequest struct {
	Text string `json:"text"`
}
type reviewRequest struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
	Reviewer string `json:"reviewer"`
}
type editionRequest struct {
	Title string `json:"title"`
}

func decodeBody(request *http.Request, target any) error {
	if request.ContentLength > 1<<20 {
		return domain.ErrRequestTooLarge
	}
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

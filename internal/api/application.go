package api

import (
	"example.com/manuscript-atelier/internal/catalog"
	"example.com/manuscript-atelier/internal/publication"
	"example.com/manuscript-atelier/internal/review"
	"example.com/manuscript-atelier/internal/transcription"
	"net/http"
)

type Application struct {
	repository     *catalog.Repository
	transcriptions *transcription.Service
	reviews        *review.Service
	publications   *publication.Service
	handler        http.Handler
	demo           DemoState
}
type DemoState struct {
	SessionID  string
	FolioID    string
	RevisionID string
	EditionID  string
}

func NewApplication() *Application {
	repository := catalog.NewRepository()
	application := &Application{repository: repository, transcriptions: transcription.NewService(repository), reviews: review.NewService(repository), publications: publication.NewService(repository)}
	application.handler = application.routes()
	return application
}
func (a *Application) Handler() http.Handler { return a.handler }

package api

import "net/http"

func (a *Application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /demo/transcription", a.demoTranscription)
	mux.HandleFunc("GET /demo/review", a.demoReview)
	mux.HandleFunc("GET /demo/publication", a.demoPublication)
	mux.HandleFunc("POST /sessions", a.createSession)
	mux.HandleFunc("GET /sessions", a.listSessions)
	mux.HandleFunc("GET /sessions/{sessionID}", a.getSession)
	mux.HandleFunc("POST /sessions/{sessionID}/folios", a.createFolio)
	mux.HandleFunc("POST /sessions/{sessionID}/folios/{folioID}/revisions", a.submitRevision)
	mux.HandleFunc("POST /sessions/{sessionID}/revisions/{revisionID}/review", a.reviewRevision)
	mux.HandleFunc("POST /sessions/{sessionID}/editions", a.composeEdition)
	mux.HandleFunc("GET /sessions/{sessionID}/editions/{editionID}", a.getEdition)
	return a.withRecovery(a.withRequestID(mux))
}

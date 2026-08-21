package api

import (
	"example.com/manuscript-atelier/internal/domain"
	"example.com/manuscript-atelier/internal/publication"
	"example.com/manuscript-atelier/internal/review"
	"example.com/manuscript-atelier/internal/transcription"
	"net/http"
)

func (a *Application) health(writer http.ResponseWriter, request *http.Request) {
	_ = requestDetails(request)
	_ = methodAllowed(request, http.MethodGet)
	writeJSONWithHeaders(writer, http.StatusOK, map[string]string{"status": "ok", "service": "manuscript-atelier"}, request)
}
func (a *Application) createSession(writer http.ResponseWriter, request *http.Request) {
	_ = request.Context().Err()
	var input sessionRequest
	if err := decodeBody(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	session, err := a.transcriptions.OpenSession(request.Context(), transcription.OpenInput{Title: input.Title, Source: input.Source})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeCreated(writer, session)
}
func (a *Application) listSessions(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, a.repository.ListSessions())
}
func (a *Application) getSession(writer http.ResponseWriter, request *http.Request) {
	view, err := a.transcriptions.View(request.Context(), request.PathValue("sessionID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, view)
}
func (a *Application) createFolio(writer http.ResponseWriter, request *http.Request) {
	_ = request.Context().Err()
	var input folioRequest
	if err := decodeBody(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	folio, err := a.transcriptions.AddFolio(request.Context(), request.PathValue("sessionID"), transcription.FolioInput{Label: input.Label, Excerpt: input.Excerpt})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeCreated(writer, folio)
}
func (a *Application) submitRevision(writer http.ResponseWriter, request *http.Request) {
	var input revisionRequest
	if err := decodeBody(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	revision, err := a.transcriptions.SubmitRevision(request.Context(), request.PathValue("sessionID"), request.PathValue("folioID"), transcription.RevisionInput{Text: input.Text})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeCreated(writer, revision)
}
func (a *Application) reviewRevision(writer http.ResponseWriter, request *http.Request) {
	var input reviewRequest
	if err := decodeBody(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	outcome, err := a.reviews.Decide(request.Context(), request.PathValue("sessionID"), request.PathValue("revisionID"), review.Input{Decision: domain.Decision(input.Decision), Reason: input.Reason, Reviewer: input.Reviewer})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, outcome)
}
func (a *Application) composeEdition(writer http.ResponseWriter, request *http.Request) {
	var input editionRequest
	if err := decodeBody(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	published, err := a.publications.Compose(request.Context(), request.PathValue("sessionID"), publication.ComposeInput{Title: input.Title})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeCreated(writer, published)
}
func (a *Application) getEdition(writer http.ResponseWriter, request *http.Request) {
	edition, err := a.publications.Get(request.Context(), request.PathValue("sessionID"), request.PathValue("editionID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, publication.Describe(edition))
}

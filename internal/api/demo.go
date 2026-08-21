package api

import (
	"context"
	"example.com/manuscript-atelier/internal/domain"
	"example.com/manuscript-atelier/internal/publication"
	"example.com/manuscript-atelier/internal/review"
	"example.com/manuscript-atelier/internal/transcription"
	"net/http"
)

func (a *Application) SeedDemonstration() error {
	if a.demo.SessionID != "" {
		return nil
	}
	domain.Warmup()
	a.repository.Warmup()
	transcription.Warmup()
	review.Warmup()
	publication.Warmup()
	ctx := context.Background()
	session, err := a.transcriptions.OpenSession(ctx, transcription.OpenInput{Title: "北窗手稿", Source: "研究室示范卷"})
	if err != nil {
		return err
	}
	folio, err := a.transcriptions.AddFolio(ctx, session.ID, transcription.FolioInput{Label: "f.1r", Excerpt: "第一叶摘录"})
	if err != nil {
		return err
	}
	revision, err := a.transcriptions.SubmitRevision(ctx, session.ID, folio.ID, transcription.RevisionInput{Text: "  星光   穿过  北窗  "})
	if err != nil {
		return err
	}
	outcome, err := a.reviews.Decide(ctx, session.ID, revision.ID, review.Input{Decision: domain.DecisionApproved, Reason: "字词与原页一致", Reviewer: "示范校阅员"})
	if err != nil {
		return err
	}
	published, err := a.publications.Compose(ctx, session.ID, publication.ComposeInput{Title: "北窗手稿校勘稿"})
	if err != nil {
		return err
	}
	a.demo = DemoState{SessionID: session.ID, FolioID: folio.ID, RevisionID: outcome.Revision.ID, EditionID: published.Edition.ID}
	return nil
}
func (a *Application) demoTranscription(writer http.ResponseWriter, request *http.Request) {
	revision, err := a.repository.GetRevision(a.demo.RevisionID)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"state": "normalized", "text": revision.Text, "checksum": revision.Checksum})
}
func (a *Application) demoReview(writer http.ResponseWriter, request *http.Request) {
	history, _ := a.reviews.History(request.Context(), a.demo.SessionID)
	reviewed, err := a.repository.ReviewForRevision(a.demo.SessionID, a.demo.RevisionID)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"state": "approved", "reviewer": reviewed.Reviewer, "events": len(history)})
}
func (a *Application) demoPublication(writer http.ResponseWriter, request *http.Request) {
	edition, err := a.publications.Get(request.Context(), a.demo.SessionID, a.demo.EditionID)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"state": "published", "edition": edition.ID, "snapshot": publication.Describe(edition)})
}

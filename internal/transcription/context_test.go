package transcription

import (
	"context"
	"example.com/manuscript-atelier/internal/catalog"
	"testing"
)

func TestCanceledSubmitStopsBeforeRepositoryMutation(t *testing.T) {
	r := catalog.NewRepository()
	s := NewService(r)
	session, _ := s.OpenSession(context.Background(), OpenInput{Title: "Context", Source: "Archive"})
	folio, _ := s.AddFolio(context.Background(), session.ID, FolioInput{Label: "f.1r", Excerpt: "excerpt"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.SubmitRevision(ctx, session.ID, folio.ID, RevisionInput{Text: "valid text"}); err == nil {
		t.Fatal("canceled context was ignored")
	}
	if len(r.ListRevisions(session.ID)) != 0 {
		t.Fatal("revision was persisted")
	}
}
func TestLiveSubmitStillNormalizesText(t *testing.T) {
	r := catalog.NewRepository()
	s := NewService(r)
	session, _ := s.OpenSession(context.Background(), OpenInput{Title: "Live", Source: "Archive"})
	folio, _ := s.AddFolio(context.Background(), session.ID, FolioInput{Label: "f.2r", Excerpt: "excerpt"})
	revision, err := s.SubmitRevision(context.Background(), session.ID, folio.ID, RevisionInput{Text: "  live   text  "})
	if err != nil || revision.Text != "live text" {
		t.Fatalf("revision=%+v err=%v", revision, err)
	}
}

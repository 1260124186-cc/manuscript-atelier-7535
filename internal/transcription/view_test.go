package transcription

import (
	"context"
	"example.com/manuscript-atelier/internal/catalog"
	"example.com/manuscript-atelier/internal/domain"
	"testing"
	"time"
)

func TestViewMutationCannotContaminateRepository(t *testing.T) {
	r := catalog.NewRepository()
	s := NewService(r)
	session, _ := s.OpenSession(context.Background(), OpenInput{Title: "Isolation", Source: "Archive"})
	folio, _ := s.AddFolio(context.Background(), session.ID, FolioInput{Label: "f.1r", Excerpt: "excerpt"})
	revision, _ := s.SubmitRevision(context.Background(), session.ID, folio.ID, RevisionInput{Text: "original text"})
	_, _ = r.MarkRevision(session.ID, revision.ID, domain.RevisionApproved)
	view, _ := s.View(context.Background(), session.ID)
	if view.Revisions[0].ReviewedAt == nil {
		t.Fatal("approved revision did not receive review timestamp")
	}
	changed := time.Date(1999, time.January, 1, 0, 0, 0, 0, time.UTC)
	*view.Revisions[0].ReviewedAt = changed
	fresh, _ := s.View(context.Background(), session.ID)
	if fresh.Revisions[0].ReviewedAt == nil || fresh.Revisions[0].ReviewedAt.Equal(changed) {
		t.Fatalf("repository contaminated: %+v", fresh.Revisions[0].ReviewedAt)
	}
}
func TestViewContainsStableWorkflowCounts(t *testing.T) {
	r := catalog.NewRepository()
	s := NewService(r)
	session, _ := s.OpenSession(context.Background(), OpenInput{Title: "Counts", Source: "Archive"})
	_, _ = s.AddFolio(context.Background(), session.ID, FolioInput{Label: "f.1r", Excerpt: "excerpt"})
	view, err := s.View(context.Background(), session.ID)
	if err != nil || len(view.Folios) != 1 || len(view.Revisions) != 0 {
		t.Fatalf("view=%+v err=%v", view, err)
	}
}

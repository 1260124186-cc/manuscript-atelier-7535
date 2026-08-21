package review

import (
	"context"
	"example.com/manuscript-atelier/internal/catalog"
	"example.com/manuscript-atelier/internal/domain"
	"testing"
)

func TestApprovalFailureDoesNotLeaveOrphanReview(t *testing.T) {
	r := catalog.NewRepository()
	s := NewService(r)
	session, _ := r.CreateSession("Broken checksum", "Archive")
	folio, _ := r.CreateFolio(session.ID, "F.1R", "excerpt")
	revision, _ := r.CreateRevision(session.ID, folio.ID, "valid text", "")
	_, err := s.Decide(context.Background(), session.ID, revision.ID, Input{Decision: domain.DecisionApproved, Reason: "checked", Reviewer: "reader"})
	if err == nil {
		t.Fatal("approval unexpectedly succeeded")
	}
	if len(r.ListReviews(session.ID)) != 0 {
		t.Fatal("orphan review remained")
	}
	current, _ := r.GetRevision(revision.ID)
	if current.Status != domain.RevisionPending {
		t.Fatalf("status=%s", current.Status)
	}
}
func TestApprovalWithChecksumStillWorks(t *testing.T) {
	r := catalog.NewRepository()
	s := NewService(r)
	session, _ := r.CreateSession("Valid", "Archive")
	folio, _ := r.CreateFolio(session.ID, "F.1R", "excerpt")
	revision, _ := r.CreateRevision(session.ID, folio.ID, "valid text", "checksum")
	outcome, err := s.Decide(context.Background(), session.ID, revision.ID, Input{Decision: domain.DecisionApproved, Reason: "checked", Reviewer: "reader"})
	if err != nil || outcome.Revision.Status != domain.RevisionApproved {
		t.Fatalf("outcome=%+v err=%v", outcome, err)
	}
}

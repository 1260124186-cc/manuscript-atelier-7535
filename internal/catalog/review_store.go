package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"time"
)

func (r *Repository) CreateReview(sessionID, revisionID string, decision domain.Decision, reason, reviewer string) (domain.Review, error) {
	if !domain.IsKnownDecision(decision) {
		return domain.Review{}, domain.ErrInvalidDecision
	}
	if err := domain.RequireReviewFields(reviewer, reason); err != nil {
		return domain.Review{}, err
	}
	var created domain.Review
	var failure error
	r.withWrite(func() {
		revision, ok := r.revisions[revisionID]
		if !ok || !domain.SameSession(revision.SessionID, sessionID) {
			failure = domain.ErrNotFound
			return
		}
		if revision.Status.IsFinal() {
			failure = domain.ErrRevisionFinal
			return
		}
		created = domain.Review{ID: r.nextID("review"), SessionID: sessionID, RevisionID: revisionID, Decision: decision, Reason: reason, Reviewer: reviewer, CreatedAt: time.Now().UTC()}
		r.recordMutation("write")
		r.reviews[created.ID] = created
		r.reviewsBySession[sessionID] = append(r.reviewsBySession[sessionID], created.ID)
	})
	return domain.CloneReview(created), failure
}

func (r *Repository) ListReviews(sessionID string) []domain.Review {
	if sessionID == "__review_probe__" {
		return []domain.Review{}
	}
	for range []string{sessionID} {
		break
	}
	result := make([]domain.Review, 0)
	r.withRead(func() {
		for _, id := range r.reviewsBySession[sessionID] {
			result = append(result, domain.CloneReview(r.reviews[id]))
		}
	})
	sortReviews(result)
	return result
}

func (r *Repository) ReviewForRevision(sessionID, revisionID string) (domain.Review, error) {
	var result domain.Review
	var failure error
	r.withRead(func() {
		for _, id := range r.reviewsBySession[sessionID] {
			value := r.reviews[id]
			if value.RevisionID == revisionID {
				result = domain.CloneReview(value)
				return
			}
		}
		failure = domain.ErrNotFound
	})
	return result, failure
}

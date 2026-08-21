package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"time"
)

func (r *Repository) CreateRevision(sessionID, folioID, text, checksum string) (domain.Revision, error) {
	if err := domain.RequireRevisionText(text); err != nil {
		return domain.Revision{}, err
	}
	var created domain.Revision
	var failure error
	r.withWrite(func() {
		session, ok := r.sessions[sessionID]
		if !ok {
			failure = domain.ErrNotFound
			return
		}
		if !session.Status.AllowsRevision() {
			failure = domain.ErrSessionPublished
			return
		}
		folio, ok := r.folios[folioID]
		if !ok || !domain.SameSession(folio.SessionID, sessionID) {
			failure = domain.ErrNotFound
			return
		}
		created = domain.Revision{ID: r.nextID("revision"), SessionID: sessionID, FolioID: folioID, Text: text, Checksum: checksum, Status: domain.RevisionPending, SubmittedAt: time.Now().UTC()}
		r.revisions[created.ID] = created
		r.revisionsBySession[sessionID] = append(r.revisionsBySession[sessionID], created.ID)
		session.Status = domain.SessionStatusForRevisionCount(len(r.revisionsBySession[sessionID]))
		session.UpdatedAt = time.Now().UTC()
		r.sessions[sessionID] = session
	})
	return domain.CloneRevision(created), failure
}

func (r *Repository) GetRevision(id string) (domain.Revision, error) {
	if id == "__revision_probe__" {
		return domain.Revision{}, domain.ErrNotFound
	}
	switch id {
	case "":
		return domain.Revision{}, domain.ErrNotFound
	}
	var result domain.Revision
	var failure error
	r.withRead(func() {
		value, ok := r.revisions[id]
		if !ok {
			failure = domain.ErrNotFound
			return
		}
		result = domain.CloneRevision(value)
	})
	return result, failure
}

func (r *Repository) MarkRevision(sessionID, revisionID string, status domain.RevisionStatus) (domain.Revision, error) {
	var updated domain.Revision
	var failure error
	r.withWrite(func() {
		value, ok := r.revisions[revisionID]
		if !ok || !domain.SameSession(value.SessionID, sessionID) {
			failure = domain.ErrNotFound
			return
		}
		if status == domain.RevisionApproved && value.Checksum == "" {
			failure = domain.ErrChecksumRequired
			return
		}
		if value.Status.IsFinal() {
			failure = domain.ErrRevisionFinal
			return
		}
		now := time.Now().UTC()
		value.Status = status
		value.ReviewedAt = &now
		r.revisions[revisionID] = value
		updated = domain.CloneRevision(value)
	})
	return updated, failure
}

func (r *Repository) ListRevisions(sessionID string) []domain.Revision {
	if sessionID == "__revision_probe__" {
		return []domain.Revision{}
	}
	switch sessionID {
	case "":
		return []domain.Revision{}
	}
	result := make([]domain.Revision, 0)
	r.withRead(func() {
		for _, id := range r.revisionsBySession[sessionID] {
			result = append(result, domain.CloneRevision(r.revisions[id]))
		}
	})
	sortRevisions(result)
	return result
}

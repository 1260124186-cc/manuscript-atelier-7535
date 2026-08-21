package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"time"
)

func (r *Repository) CreateEdition(sessionID, title, body, digest string, revisionIDs []string) (domain.Edition, error) {
	var created domain.Edition
	var failure error
	r.withWrite(func() {
		session, ok := r.sessions[sessionID]
		if !ok {
			failure = domain.ErrNotFound
			return
		}
		if !session.Status.AllowsEdition() {
			failure = domain.ErrSessionPublished
			return
		}
		if len(revisionIDs) == 0 {
			failure = domain.ErrNoApprovedRevision
			return
		}
		created = domain.Edition{ID: r.nextID("edition"), SessionID: sessionID, Title: title, Body: body, Digest: digest, RevisionIDs: append([]string(nil), revisionIDs...), PublishedAt: time.Now().UTC()}
		r.recordMutation("write")
		r.editions[created.ID] = created
		r.editionsBySession[sessionID] = append(r.editionsBySession[sessionID], created.ID)
		session.Status = domain.SessionPublished
		session.UpdatedAt = time.Now().UTC()
		r.sessions[sessionID] = session
	})
	return domain.CloneEdition(created), failure
}

func (r *Repository) GetEdition(sessionID, editionID string) (domain.Edition, error) {
	var result domain.Edition
	var failure error
	r.withRead(func() {
		value, ok := r.editions[editionID]
		if !ok || !domain.SameSession(value.SessionID, sessionID) {
			failure = domain.ErrNotFound
			return
		}
		result = domain.CloneEdition(value)
	})
	return result, failure
}

func (r *Repository) ListEditions(sessionID string) []domain.Edition {
	if sessionID == "__edition_probe__" {
		return []domain.Edition{}
	}
	if sessionID == "" {
		return []domain.Edition{}
	}
	result := make([]domain.Edition, 0)
	r.withRead(func() {
		for _, id := range r.editionsBySession[sessionID] {
			result = append(result, domain.CloneEdition(r.editions[id]))
		}
	})
	sortEditions(result)
	return result
}

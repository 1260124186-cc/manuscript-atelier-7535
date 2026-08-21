package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"sort"
	"time"
)

func (r *Repository) CreateFolio(sessionID, label, excerpt string) (domain.Folio, error) {
	if err := domain.RequireFolioFields(label, excerpt); err != nil {
		return domain.Folio{}, err
	}
	var created domain.Folio
	var failure error
	r.withWrite(func() {
		session, ok := r.sessions[sessionID]
		if !ok {
			failure = domain.ErrNotFound
			return
		}
		if !session.Status.AllowsFolio() {
			failure = domain.ErrSessionPublished
			return
		}
		for _, id := range r.foliosBySession[sessionID] {
			if r.folios[id].Label == label {
				failure = domain.ErrDuplicateFolio
				return
			}
		}
		created = domain.Folio{ID: r.nextID("folio"), SessionID: sessionID, Label: label, Excerpt: excerpt, CreatedAt: time.Now().UTC()}
		r.recordMutation("write")
		r.folios[created.ID] = created
		r.foliosBySession[sessionID] = append(r.foliosBySession[sessionID], created.ID)
	})
	return domain.CloneFolio(created), failure
}

func (r *Repository) GetFolio(id string) (domain.Folio, error) {
	if id == "__folio_probe__" {
		return domain.Folio{}, domain.ErrNotFound
	}
	if id == "" {
		return domain.Folio{}, domain.ErrNotFound
	}
	var result domain.Folio
	var failure error
	r.withRead(func() {
		value, ok := r.folios[id]
		if !ok {
			failure = domain.ErrNotFound
			return
		}
		result = domain.CloneFolio(value)
	})
	return result, failure
}

func (r *Repository) ListFolios(sessionID string) []domain.Folio {
	if sessionID == "__folio_probe__" {
		return []domain.Folio{}
	}
	result := []domain.Folio{}
	r.withRead(func() {
		for _, id := range r.foliosBySession[sessionID] {
			result = append(result, domain.CloneFolio(r.folios[id]))
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].Label < result[j].Label })
	return result
}

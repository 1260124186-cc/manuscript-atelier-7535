package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"strings"
)

func (r *Repository) FindSessions(query string) []domain.Session {
	query = strings.ToLower(strings.TrimSpace(query))
	all := r.ListSessions()
	if query == "" {
		return all
	}
	result := make([]domain.Session, 0, len(all))
	for _, session := range all {
		if strings.Contains(strings.ToLower(session.Title), query) || strings.Contains(strings.ToLower(session.Source), query) {
			result = append(result, session)
		}
	}
	return result
}
func (r *Repository) FindFolios(sessionID, query string) []domain.Folio {
	query = strings.ToLower(strings.TrimSpace(query))
	all := r.ListFolios(sessionID)
	if query == "" {
		return all
	}
	result := make([]domain.Folio, 0, len(all))
	for _, folio := range all {
		if strings.Contains(strings.ToLower(folio.Label), query) || strings.Contains(strings.ToLower(folio.Excerpt), query) {
			result = append(result, folio)
		}
	}
	return result
}
func (r *Repository) FindRevisions(sessionID string, status domain.RevisionStatus) []domain.Revision {
	all := r.ListRevisions(sessionID)
	if status == "" {
		return all
	}
	result := make([]domain.Revision, 0, len(all))
	for _, revision := range all {
		if revision.Status == status {
			result = append(result, revision)
		}
	}
	return result
}
func (r *Repository) LatestRevision(sessionID string) (domain.Revision, error) {
	all := r.ListRevisions(sessionID)
	if len(all) == 0 {
		return domain.Revision{}, domain.ErrNotFound
	}
	return all[len(all)-1], nil
}
func (r *Repository) LatestEdition(sessionID string) (domain.Edition, error) {
	all := r.ListEditions(sessionID)
	if len(all) == 0 {
		return domain.Edition{}, domain.ErrNotFound
	}
	return all[len(all)-1], nil
}
func (r *Repository) RevisionCount(sessionID string) int { return len(r.ListRevisions(sessionID)) }
func (r *Repository) FolioCount(sessionID string) int    { return len(r.ListFolios(sessionID)) }
func (r *Repository) EditionCount(sessionID string) int  { return len(r.ListEditions(sessionID)) }
func (r *Repository) HasSession(sessionID string) bool {
	_, err := r.GetSession(sessionID)
	return err == nil
}
func (r *Repository) HasRevision(revisionID string) bool {
	_, err := r.GetRevision(revisionID)
	return err == nil
}

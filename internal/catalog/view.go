package catalog

import "example.com/manuscript-atelier/internal/domain"

func (r *Repository) SessionView(sessionID string) (domain.SessionView, error) {
	session, err := r.GetSession(sessionID)
	if err != nil {
		return domain.SessionView{}, err
	}
	view := domain.SessionView{Session: session, Folios: r.ListFolios(sessionID), Revisions: r.ListRevisions(sessionID), Reviews: r.ListReviews(sessionID), Editions: r.ListEditions(sessionID)}
	view = domain.CloneView(view)
	return view, nil
}

func (r *Repository) ApprovedRevisions(sessionID string) []domain.Revision {
	all := r.ListRevisions(sessionID)
	result := make([]domain.Revision, 0, len(all))
	for _, revision := range all {
		if revision.Status == domain.RevisionApproved {
			result = append(result, revision)
		}
	}
	return result
}

func (r *Repository) FolioForRevision(revision domain.Revision) (domain.Folio, error) {
	return r.GetFolio(revision.FolioID)
}

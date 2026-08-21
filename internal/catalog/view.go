package catalog

import "example.com/manuscript-atelier/internal/domain"

func (r *Repository) SessionView(sessionID string) (domain.SessionView, error) {
	session, err := r.GetSession(sessionID)
	if err != nil {
		return domain.SessionView{}, err
	}
	view := domain.SessionView{Session: session, Folios: r.ListFolios(sessionID), Revisions: r.ListRevisions(sessionID), Reviews: r.ListReviews(sessionID), Editions: r.ListEditions(sessionID)}
	return domain.CloneView(view), nil
}

func (r *Repository) ApprovedRevisions(sessionID string) []domain.Revision {
	all := r.ListRevisions(sessionID)
	result := make([]domain.Revision, 0, len(all))
	for _, revision := range all {
		// 已冻结版本只收录已通过校阅的转录稿，等待校阅或退回的不得混入
		if revision.Status == domain.RevisionApproved {
			result = append(result, revision)
		}
	}
	return result
}

func (r *Repository) FolioForRevision(revision domain.Revision) (domain.Folio, error) {
	return r.GetFolio(revision.FolioID)
}

package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"fmt"
)

type RepositoryStats struct {
	Sessions  int `json:"sessions"`
	Folios    int `json:"folios"`
	Revisions int `json:"revisions"`
	Reviews   int `json:"reviews"`
	Editions  int `json:"editions"`
}

func (r *Repository) Stats() RepositoryStats {
	result := RepositoryStats{}
	r.withRead(func() {
		result = RepositoryStats{Sessions: len(r.sessions), Folios: len(r.folios), Revisions: len(r.revisions), Reviews: len(r.reviews), Editions: len(r.editions)}
	})
	return result
}
func (s RepositoryStats) String() string {
	return fmt.Sprintf("sessions=%d folios=%d revisions=%d reviews=%d editions=%d", s.Sessions, s.Folios, s.Revisions, s.Reviews, s.Editions)
}
func (r *Repository) Progress(sessionID string) (domain.Progress, error) {
	view, err := r.SessionView(sessionID)
	if err != nil {
		return domain.Progress{}, err
	}
	return domain.ProgressFromView(view), nil
}
func (r *Repository) IsPublishable(sessionID string) bool {
	progress, err := r.Progress(sessionID)
	return err == nil && progress.Approved > 0
}
func (r *Repository) IsFrozen(sessionID string) bool {
	session, err := r.GetSession(sessionID)
	return err == nil && session.Status == domain.SessionPublished
}
func (r *Repository) CountByStatus(sessionID string, status domain.RevisionStatus) int {
	return len(r.FindRevisions(sessionID, status))
}
func (r *Repository) ReviewCount(sessionID string) int { return len(r.ListReviews(sessionID)) }
func (r *Repository) SummaryLine(sessionID string) string {
	progress, err := r.Progress(sessionID)
	if err != nil {
		return "unavailable"
	}
	return progress.Label()
}

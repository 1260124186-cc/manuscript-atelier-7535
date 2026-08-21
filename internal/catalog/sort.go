package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"sort"
)

func sortSessions(values []domain.Session) {
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.Before(values[j].CreatedAt) })
}
func sortRevisions(values []domain.Revision) {
	sort.Slice(values, func(i, j int) bool { return values[i].SubmittedAt.Before(values[j].SubmittedAt) })
}
func sortReviews(values []domain.Review) {
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.Before(values[j].CreatedAt) })
}
func sortEditions(values []domain.Edition) {
	sort.Slice(values, func(i, j int) bool { return values[i].PublishedAt.Before(values[j].PublishedAt) })
}

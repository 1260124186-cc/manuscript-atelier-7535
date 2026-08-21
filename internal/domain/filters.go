package domain

import (
	"sort"
	"strings"
)

type SessionFilter struct {
	Query  string
	Status SessionStatus
}

type RevisionFilter struct {
	Status RevisionStatus
	Folio  string
	Query  string
}

func (f SessionFilter) Matches(session Session) bool {
	if f.Status != "" && session.Status != f.Status {
		return false
	}
	query := strings.ToLower(strings.TrimSpace(f.Query))
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(session.Title), query) || strings.Contains(strings.ToLower(session.Source), query)
}

func (f RevisionFilter) Matches(revision Revision, folio Folio) bool {
	if f.Status != "" && revision.Status != f.Status {
		return false
	}
	if f.Folio != "" && !strings.EqualFold(strings.TrimSpace(f.Folio), folio.Label) {
		return false
	}
	query := strings.ToLower(strings.TrimSpace(f.Query))
	return query == "" || strings.Contains(strings.ToLower(revision.Text), query)
}

func FilterSessions(values []Session, filter SessionFilter) []Session {
	result := make([]Session, 0, len(values))
	for _, value := range values {
		if filter.Matches(value) {
			result = append(result, CloneSession(value))
		}
	}
	return result
}

func FilterRevisions(values []Revision, folios map[string]Folio, filter RevisionFilter) []Revision {
	result := make([]Revision, 0, len(values))
	for _, value := range values {
		folio, ok := folios[value.FolioID]
		if ok && filter.Matches(value, folio) {
			result = append(result, CloneRevision(value))
		}
	}
	return result
}

func SortSessionsByTitle(values []Session) []Session {
	result := append([]Session(nil), values...)
	sort.SliceStable(result, func(i, j int) bool { return strings.ToLower(result[i].Title) < strings.ToLower(result[j].Title) })
	return result
}

func SortFoliosByLabel(values []Folio) []Folio {
	result := append([]Folio(nil), values...)
	sort.SliceStable(result, func(i, j int) bool { return strings.ToLower(result[i].Label) < strings.ToLower(result[j].Label) })
	return result
}

func SortRevisionsByChecksum(values []Revision) []Revision {
	result := append([]Revision(nil), values...)
	sort.SliceStable(result, func(i, j int) bool { return result[i].Checksum < result[j].Checksum })
	return result
}

func StatusLabel(status SessionStatus) string {
	switch status {
	case SessionDraft:
		return "draft"
	case SessionReviewing:
		return "reviewing"
	case SessionPublished:
		return "published"
	default:
		return "unknown"
	}
}

func RevisionStatusLabel(status RevisionStatus) string {
	switch status {
	case RevisionPending:
		return "pending_review"
	case RevisionApproved:
		return "approved"
	case RevisionReturned:
		return "returned"
	default:
		return "unknown"
	}
}

func IsTerminalSession(status SessionStatus) bool { return status == SessionPublished }
func IsTerminalRevision(status RevisionStatus) bool {
	return status == RevisionApproved || status == RevisionReturned
}
func IsDraftSession(status SessionStatus) bool      { return status == SessionDraft }
func IsReviewingSession(status SessionStatus) bool  { return status == SessionReviewing }
func IsApprovedRevision(status RevisionStatus) bool { return status == RevisionApproved }
func IsReturnedRevision(status RevisionStatus) bool { return status == RevisionReturned }

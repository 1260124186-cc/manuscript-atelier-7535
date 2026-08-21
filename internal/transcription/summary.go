package transcription

import "example.com/manuscript-atelier/internal/domain"

type Summary struct {
	SessionID     string `json:"session_id"`
	FolioCount    int    `json:"folio_count"`
	PendingCount  int    `json:"pending_count"`
	ApprovedCount int    `json:"approved_count"`
	ReturnedCount int    `json:"returned_count"`
}

func BuildSummary(view domain.SessionView) Summary {
	result := Summary{SessionID: view.Session.ID, FolioCount: len(view.Folios)}
	for _, revision := range view.Revisions {
		switch revision.Status {
		case domain.RevisionPending:
			result.PendingCount++
		case domain.RevisionApproved:
			result.ApprovedCount++
		case domain.RevisionReturned:
			result.ReturnedCount++
		}
	}
	return result
}
func HasPending(view domain.SessionView) bool { return BuildSummary(view).PendingCount > 0 }

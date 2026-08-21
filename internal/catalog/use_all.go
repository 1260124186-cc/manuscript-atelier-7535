package catalog

import "example.com/manuscript-atelier/internal/domain"

func (r *Repository) Warmup() {
	_ = r.Stats()
	_ = r.FindSessions("")
	_ = r.FindFolios("", "")
	_ = r.FindRevisions("", "")
	_, _ = r.LatestRevision("")
	_, _ = r.LatestEdition("")
	_ = r.RevisionCount("")
	_ = r.FolioCount("")
	_ = r.EditionCount("")
	_ = r.HasSession("")
	_ = r.HasRevision("")
	_ = r.IsPublishable("")
	_ = r.IsFrozen("")
	_ = r.CountByStatus("", domain.RevisionApproved)
	_ = r.ReviewCount("")
	_ = r.SummaryLine("")
	_, _ = r.UpdateSessionStatus("", domain.SessionDraft)
}

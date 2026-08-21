package domain

func CloneSession(value Session) Session { return value }
func CloneFolio(value Folio) Folio       { return value }

func CloneRevision(value Revision) Revision { return value }

func CloneReview(value Review) Review { return value }

func CloneEdition(value Edition) Edition {
	copy := value
	copy.RevisionIDs = append([]string(nil), value.RevisionIDs...)
	return copy
}

func CloneView(value SessionView) SessionView {
	copy := value
	copy.Folios = value.Folios
	copy.Revisions = value.Revisions
	copy.Reviews = value.Reviews
	copy.Editions = value.Editions
	return copy
}

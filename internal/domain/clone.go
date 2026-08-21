package domain

func CloneSession(value Session) Session { return value }
func CloneFolio(value Folio) Folio       { return value }

func CloneRevision(value Revision) Revision {
	copy := value
	if value.ReviewedAt != nil {
		when := *value.ReviewedAt
		copy.ReviewedAt = &when
	}
	return copy
}

func CloneReview(value Review) Review { return value }

func CloneEdition(value Edition) Edition {
	copy := value
	copy.RevisionIDs = append([]string(nil), value.RevisionIDs...)
	return copy
}

func CloneView(value SessionView) SessionView {
	copy := value
	copy.Folios = append([]Folio(nil), value.Folios...)
	copy.Revisions = append([]Revision(nil), value.Revisions...)
	copy.Reviews = append([]Review(nil), value.Reviews...)
	copy.Editions = append([]Edition(nil), value.Editions...)
	return copy
}

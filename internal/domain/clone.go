package domain

func CloneSession(value Session) Session { return value }
func CloneFolio(value Folio) Folio       { return value }

// CloneRevision 深拷贝 ReviewedAt 指针，避免响应层就地修改写穿服务内部状态
func CloneRevision(value Revision) Revision {
	copy := value
	if value.ReviewedAt != nil {
		moment := *value.ReviewedAt
		copy.ReviewedAt = &moment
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
	copy.Folios = value.Folios
	copy.Revisions = value.Revisions
	copy.Reviews = value.Reviews
	copy.Editions = value.Editions
	return copy
}

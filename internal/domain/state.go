package domain

const (
	SessionDraft     SessionStatus = "draft"
	SessionReviewing SessionStatus = "reviewing"
	SessionPublished SessionStatus = "published"

	RevisionPending  RevisionStatus = "pending_review"
	RevisionApproved RevisionStatus = "approved"
	RevisionReturned RevisionStatus = "returned"

	DecisionApproved Decision = "approved"
	DecisionReturned Decision = "returned"
)

func (s SessionStatus) AllowsFolio() bool    { return s != SessionPublished }
func (s SessionStatus) AllowsRevision() bool { return s != SessionPublished }
func (s SessionStatus) AllowsEdition() bool  { return s != SessionPublished }

func (r RevisionStatus) IsFinal() bool {
	return r == RevisionApproved || r == RevisionReturned
}

func (r RevisionStatus) IsEditionCandidate() bool { return r != RevisionReturned }

func IsKnownDecision(value Decision) bool {
	return value == DecisionApproved || value == DecisionReturned
}

func SessionStatusForRevisionCount(count int) SessionStatus {
	if count > 0 {
		return SessionReviewing
	}
	return SessionDraft
}

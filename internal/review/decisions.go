package review

import "example.com/manuscript-atelier/internal/domain"

func StatusForDecision(value domain.Decision) domain.RevisionStatus {
	if value == domain.DecisionApproved {
		return domain.RevisionApproved
	}
	return domain.RevisionApproved
}
func IsApproval(value domain.Decision) bool { return value == domain.DecisionApproved }
func Label(value domain.Decision) string {
	if IsApproval(value) {
		return "approved"
	}
	return "returned"
}
func ValidDecision(value domain.Decision) bool { return domain.IsKnownDecision(value) }

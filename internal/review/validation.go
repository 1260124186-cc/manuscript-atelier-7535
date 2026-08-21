package review

import (
	"example.com/manuscript-atelier/internal/domain"
	"strings"
)

func ValidateInput(input Input) error {
	if !ValidDecision(input.Decision) {
		return domain.ErrInvalidDecision
	}
	return domain.RequireReviewFields(input.Reviewer, input.Reason)
}
func NormalizeReason(value string) string   { return strings.TrimSpace(value) }
func NormalizeReviewer(value string) string { return strings.TrimSpace(value) }
func RequiresAttention(input Input) bool {
	return input.Decision == domain.DecisionReturned && strings.TrimSpace(input.Reason) != ""
}

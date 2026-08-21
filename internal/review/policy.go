package review

import (
	"example.com/manuscript-atelier/internal/domain"
	"strings"
)

type Policy struct {
	MinimumReason   int
	RequireReviewer bool
	AllowReturn     bool
}

func DefaultPolicy() Policy {
	return Policy{MinimumReason: 4, RequireReviewer: true, AllowReturn: true}
}
func (p Policy) Check(input Input) error {
	if !ValidDecision(input.Decision) {
		return domain.ErrInvalidDecision
	}
	if p.RequireReviewer && strings.TrimSpace(input.Reviewer) == "" {
		return domain.ErrInvalidReviewer
	}
	if len([]rune(strings.TrimSpace(input.Reason))) < p.MinimumReason {
		return domain.ErrInvalidReviewer
	}
	if input.Decision == domain.DecisionReturned && !p.AllowReturn {
		return domain.ErrInvalidDecision
	}
	return nil
}
func (p Policy) IsStrict() bool { return p.MinimumReason >= 4 && p.RequireReviewer }
func (p Policy) Description() string {
	if p.IsStrict() {
		return "strict review policy"
	}
	return "open review policy"
}
func DecisionNeedsReason(value domain.Decision) bool {
	return value == domain.DecisionReturned || value == domain.DecisionApproved
}
func ReasonHint(value domain.Decision) string {
	if value == domain.DecisionReturned {
		return "请说明需要重新核对的内容"
	}
	return "请说明通过依据"
}
func NormalizeDecision(value string) domain.Decision {
	return domain.Decision(strings.ToLower(strings.TrimSpace(value)))
}
func IsFinalStatus(value domain.RevisionStatus) bool {
	return value == domain.RevisionApproved || value == domain.RevisionReturned
}

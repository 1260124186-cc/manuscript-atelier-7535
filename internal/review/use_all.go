package review

import "example.com/manuscript-atelier/internal/domain"

func Warmup() {
	input := Input{Decision: domain.DecisionApproved, Reason: "valid reason", Reviewer: "reviewer"}
	policy := DefaultPolicy()
	_ = policy.Check(input)
	_ = policy.Description()
	_ = DecisionNeedsReason(input.Decision)
	_ = ReasonHint(input.Decision)
	_ = NormalizeDecision("approved")
	_ = IsFinalStatus(domain.RevisionApproved)
	_ = RequiresAttention(Input{Decision: domain.DecisionReturned, Reason: "needs work"})
	_ = HistoryResult()
	_, _ = Latest([]Event{})
}

func HistoryResult() []Event { return BuildTimeline(nil) }

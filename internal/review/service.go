package review

import (
	"context"
	"example.com/manuscript-atelier/internal/catalog"
	"example.com/manuscript-atelier/internal/domain"
)

type Service struct{ repository *catalog.Repository }

func NewService(repository *catalog.Repository) *Service { return &Service{repository: repository} }

type Input struct {
	Decision domain.Decision
	Reason   string
	Reviewer string
}
type Outcome struct {
	Revision domain.Revision `json:"revision"`
	Review   domain.Review   `json:"review"`
	Timeline []Event         `json:"timeline"`
}

func (s *Service) Decide(ctx context.Context, sessionID, revisionID string, input Input) (Outcome, error) {
	if err := ctx.Err(); err != nil {
		return Outcome{}, err
	}
	if err := ValidateInput(input); err != nil {
		return Outcome{}, err
	}
	reviewed, err := s.repository.CreateReview(sessionID, revisionID, input.Decision, NormalizeReason(input.Reason), NormalizeReviewer(input.Reviewer))
	if err != nil {
		return Outcome{}, err
	}
	status := StatusForDecision(input.Decision)
	revision, err := s.repository.MarkRevision(sessionID, revisionID, status)
	if err != nil {
		return Outcome{Review: reviewed, Timeline: BuildTimeline(s.repository.ListReviews(sessionID))}, err
	}
	return Outcome{Revision: revision, Review: reviewed, Timeline: BuildTimeline(s.repository.ListReviews(sessionID))}, nil
}
func (s *Service) History(ctx context.Context, sessionID string) ([]Event, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return BuildTimeline(s.repository.ListReviews(sessionID)), nil
}

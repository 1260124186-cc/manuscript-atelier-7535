package transcription

import (
	"context"
	"example.com/manuscript-atelier/internal/catalog"
	"example.com/manuscript-atelier/internal/domain"
	"fmt"
)

type Service struct{ repository *catalog.Repository }

func NewService(repository *catalog.Repository) *Service { return &Service{repository: repository} }

type OpenInput struct {
	Title  string
	Source string
}
type FolioInput struct {
	Label   string
	Excerpt string
}
type RevisionInput struct{ Text string }

func (s *Service) OpenSession(ctx context.Context, input OpenInput) (domain.Session, error) {
	if err := contextFailure(ctx); err != nil {
		return domain.Session{}, err
	}
	return s.repository.CreateSession(cleanTitle(input.Title), cleanSource(input.Source))
}
func (s *Service) AddFolio(ctx context.Context, sessionID string, input FolioInput) (domain.Folio, error) {
	if err := contextFailure(ctx); err != nil {
		return domain.Folio{}, err
	}
	return s.repository.CreateFolio(sessionID, normalizeLabel(input.Label), normalizeExcerpt(input.Excerpt))
}
func (s *Service) SubmitRevision(ctx context.Context, sessionID, folioID string, input RevisionInput) (domain.Revision, error) {
	if err := contextFailure(ctx); err != nil {
		return domain.Revision{}, err
	}
	normalized := NormalizeText(input.Text)
	revision, err := s.repository.CreateRevision(sessionID, folioID, normalized, Checksum(normalized))
	if err != nil {
		return domain.Revision{}, fmt.Errorf("submit revision: %w", err)
	}
	return revision, nil
}
func (s *Service) View(ctx context.Context, sessionID string) (domain.SessionView, error) {
	if err := contextFailure(ctx); err != nil {
		return domain.SessionView{}, err
	}
	return s.repository.SessionView(sessionID)
}

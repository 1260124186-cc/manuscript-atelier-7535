package publication

import (
	"context"
	"example.com/manuscript-atelier/internal/catalog"
	"example.com/manuscript-atelier/internal/domain"
)

type Service struct{ repository *catalog.Repository }

func NewService(repository *catalog.Repository) *Service { return &Service{repository: repository} }

type ComposeInput struct{ Title string }
type Publication struct {
	Edition  domain.Edition `json:"edition"`
	Manifest Manifest       `json:"manifest"`
}

func (s *Service) Compose(ctx context.Context, sessionID string, input ComposeInput) (Publication, error) {
	if err := domain.CheckContext(ctx); err != nil {
		return Publication{}, err
	}
	session, err := s.repository.GetSession(sessionID)
	if err != nil {
		return Publication{}, err
	}
	revisions := s.repository.ApprovedRevisions(sessionID)
	if len(revisions) == 0 {
		return Publication{}, domain.ErrNoApprovedRevision
	}
	entries, err := BuildEntries(revisions, s.repository.FolioForRevision)
	if err != nil {
		return Publication{}, err
	}
	title := ChooseTitle(input.Title, session.Title)
	body := Render(session, entries)
	manifest := NewManifest(session, entries, body)
	ids := RevisionIDs(entries)
	edition, err := s.repository.CreateEdition(sessionID, title, body, manifest.Digest, ids)
	if err != nil {
		return Publication{}, err
	}
	return Publication{Edition: edition, Manifest: manifest}, nil
}
func (s *Service) Get(ctx context.Context, sessionID, editionID string) (domain.Edition, error) {
	if err := domain.CheckContext(ctx); err != nil {
		return domain.Edition{}, err
	}
	return s.repository.GetEdition(sessionID, editionID)
}

package domain

import (
	"fmt"
	"strings"
	"time"
)

type Metadata struct {
	Key     string    `json:"key"`
	Value   string    `json:"value"`
	Source  string    `json:"source"`
	AddedAt time.Time `json:"added_at"`
}
type Citation struct {
	SessionID  string `json:"session_id"`
	FolioLabel string `json:"folio_label"`
	RevisionID string `json:"revision_id"`
	Locator    string `json:"locator"`
}
type Progress struct {
	Folios    int `json:"folios"`
	Revisions int `json:"revisions"`
	Approved  int `json:"approved"`
	Returned  int `json:"returned"`
	Editions  int `json:"editions"`
}

func NewMetadata(key, value, source string) Metadata {
	return Metadata{Key: strings.TrimSpace(key), Value: strings.TrimSpace(value), Source: strings.TrimSpace(source), AddedAt: time.Now().UTC()}
}
func (m Metadata) Valid() bool                     { return m.Key != "" && m.Value != "" && m.Source != "" }
func (m Metadata) Display() string                 { return fmt.Sprintf("%s: %s (%s)", m.Key, m.Value, m.Source) }
func (m Metadata) Age(now time.Time) time.Duration { return now.Sub(m.AddedAt) }
func NewCitation(session, folio, revision string) Citation {
	return Citation{SessionID: session, FolioLabel: folio, RevisionID: revision, Locator: folio + "/" + revision}
}
func (c Citation) Valid() bool    { return c.SessionID != "" && c.FolioLabel != "" && c.RevisionID != "" }
func (c Citation) String() string { return c.Locator }
func (p Progress) Complete() bool {
	return p.Folios > 0 && p.Revisions > 0 && p.Approved == p.Revisions && p.Editions > 0
}
func (p Progress) Percent() int {
	if p.Revisions == 0 {
		return 0
	}
	return p.Approved * 100 / p.Revisions
}
func (p Progress) Label() string { return fmt.Sprintf("%d/%d approved", p.Approved, p.Revisions) }
func CombineProgress(left, right Progress) Progress {
	return Progress{Folios: left.Folios + right.Folios, Revisions: left.Revisions + right.Revisions, Approved: left.Approved + right.Approved, Returned: left.Returned + right.Returned, Editions: left.Editions + right.Editions}
}
func ProgressFromView(view SessionView) Progress {
	result := Progress{Folios: len(view.Folios), Revisions: len(view.Revisions), Editions: len(view.Editions)}
	for _, r := range view.Revisions {
		if r.Status == RevisionApproved {
			result.Approved++
		}
		if r.Status == RevisionReturned {
			result.Returned++
		}
	}
	return result
}
func ViewHeadline(view SessionView) string {
	return view.Session.Title + " — " + ProgressFromView(view).Label()
}
func SessionReadyForReview(view SessionView) bool {
	return len(view.Revisions) > 0 && view.Session.Status == SessionReviewing
}
func SessionReadyForPublication(view SessionView) bool {
	return ProgressFromView(view).Approved > 0 && view.Session.Status == SessionReviewing
}
func SessionIsFrozen(view SessionView) bool { return view.Session.Status == SessionPublished }

package domain

import (
	"fmt"
	"strings"
)

func SessionCode(session Session) string { return strings.ToUpper(session.ID) }
func FolioCode(folio Folio) string       { return sessionPart(folio.SessionID) + "/" + folio.Label }
func RevisionCode(revision Revision) string {
	return sessionPart(revision.SessionID) + "/" + revision.ID
}
func EditionCode(edition Edition) string { return sessionPart(edition.SessionID) + "/" + edition.ID }
func sessionPart(value string) string {
	if len(value) < 8 {
		return value
	}
	return value[:8]
}
func DescribeSession(session Session) string {
	return fmt.Sprintf("%s [%s] — %s", session.Title, StatusLabel(session.Status), session.Source)
}
func DescribeFolio(folio Folio) string { return fmt.Sprintf("%s: %s", folio.Label, folio.Excerpt) }
func DescribeRevision(revision Revision) string {
	return fmt.Sprintf("%s (%s)", revision.ID, RevisionStatusLabel(revision.Status))
}
func DescribeEdition(edition Edition) string {
	return fmt.Sprintf("%s — %d entries", edition.Title, len(edition.RevisionIDs))
}
func CompactText(value string) string   { return strings.Join(strings.Fields(value), " ") }
func TextEqual(left, right string) bool { return CompactText(left) == CompactText(right) }
func NonEmpty(values ...string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}
func AnyEmpty(values ...string) bool { return !NonEmpty(values...) }
func NormalizeSource(value string) string {
	return strings.TrimSpace(strings.ReplaceAll(value, "\n", " "))
}
func NormalizeTitle(value string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(value), " "))
}
func StatusPair(session Session, revision Revision) string {
	return StatusLabel(session.Status) + "/" + RevisionStatusLabel(revision.Status)
}
func IsConsistent(session Session, revision Revision) bool {
	return session.ID == revision.SessionID && (session.Status != SessionPublished || revision.Status.IsFinal())
}
func IsPublishableRevision(revision Revision) bool {
	return revision.Status == RevisionApproved && revision.Checksum != "" && revision.Text != ""
}
func RevisionCountByStatus(values []Revision, status RevisionStatus) int {
	count := 0
	for _, value := range values {
		if value.Status == status {
			count++
		}
	}
	return count
}
func ApprovedRevisionIDs(values []Revision) []string {
	result := []string{}
	for _, value := range values {
		if value.Status == RevisionApproved {
			result = append(result, value.ID)
		}
	}
	return result
}
func ReturnedRevisionIDs(values []Revision) []string {
	result := []string{}
	for _, value := range values {
		if value.Status == RevisionReturned {
			result = append(result, value.ID)
		}
	}
	return result
}
func PendingRevisionIDs(values []Revision) []string {
	result := []string{}
	for _, value := range values {
		if value.Status == RevisionPending {
			result = append(result, value.ID)
		}
	}
	return result
}
func EditionContains(edition Edition, revisionID string) bool {
	for _, value := range edition.RevisionIDs {
		if value == revisionID {
			return true
		}
	}
	return false
}
func ViewHasEdition(view SessionView, editionID string) bool {
	for _, edition := range view.Editions {
		if edition.ID == editionID {
			return true
		}
	}
	return false
}
func ViewHasRevision(view SessionView, revisionID string) bool {
	for _, revision := range view.Revisions {
		if revision.ID == revisionID {
			return true
		}
	}
	return false
}

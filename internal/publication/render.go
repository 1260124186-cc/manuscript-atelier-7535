package publication

import (
	"example.com/manuscript-atelier/internal/domain"
	"sort"
	"strings"
)

type Entry struct {
	FolioLabel string
	RevisionID string
	Text       string
	Checksum   string
	Status     domain.RevisionStatus
}

func BuildEntries(revisions []domain.Revision, folioLookup func(domain.Revision) (domain.Folio, error)) ([]Entry, error) {
	entries := make([]Entry, 0, len(revisions))
	for _, revision := range revisions {
		folio, err := folioLookup(revision)
		if err != nil {
			return nil, err
		}
		entries = append(entries, Entry{FolioLabel: folio.Label, RevisionID: revision.ID, Text: revision.Text, Checksum: revision.Checksum, Status: revision.Status})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].FolioLabel < entries[j].FolioLabel })
	return entries, nil
}
func Render(session domain.Session, entries []Entry) string {
	lines := []string{"# " + session.Title, "", "Source: " + session.Source, ""}
	for _, entry := range entries {
		lines = append(lines, "## "+entry.FolioLabel, entry.Text, "")
	}
	return strings.Join(lines, "\n")
}
func RevisionIDs(entries []Entry) []string {
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.RevisionID)
	}
	return ids
}

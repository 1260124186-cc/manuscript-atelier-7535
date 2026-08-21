package publication

import (
	"example.com/manuscript-atelier/internal/domain"
	"strings"
)

type Snapshot struct {
	EditionID  string `json:"edition_id"`
	Lines      int    `json:"lines"`
	Characters int    `json:"characters"`
	Digest     string `json:"digest"`
}

func Describe(edition domain.Edition) Snapshot {
	return Snapshot{EditionID: edition.ID, Lines: lineCount(edition.Body), Characters: len([]rune(edition.Body)), Digest: edition.Digest}
}
func lineCount(value string) int {
	if value == "" {
		return 0
	}
	return len(strings.Split(value, "\n"))
}
func HasContent(snapshot Snapshot) bool { return snapshot.Lines > 4 && snapshot.Characters > 0 }

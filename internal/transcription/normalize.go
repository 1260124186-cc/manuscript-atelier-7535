package transcription

import (
	"strings"
	"unicode"
)

func NormalizeText(value string) string {
	fields := strings.FieldsFunc(value, func(r rune) bool { return unicode.IsSpace(r) })
	return strings.Join(fields, " ")
}
func normalizeLabel(value string) string { return strings.ToUpper(strings.TrimSpace(value)) }
func normalizeFolio(input FolioInput) FolioInput {
	return FolioInput{Label: normalizeLabel(input.Label), Excerpt: normalizeExcerpt(input.Excerpt)}
}
func normalizeExcerpt(value string) string { return strings.TrimSpace(value) }
func cleanTitle(value string) string       { return strings.TrimSpace(value) }
func cleanSource(value string) string      { return strings.TrimSpace(value) }
func VisibleLength(value string) int       { return len([]rune(strings.TrimSpace(value))) }

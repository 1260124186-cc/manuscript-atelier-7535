package transcription

import (
	"example.com/manuscript-atelier/internal/domain"
	"strings"
	"unicode"
)

type QualityReport struct {
	Normalized       string `json:"normalized"`
	RuneCount        int    `json:"rune_count"`
	WordCount        int    `json:"word_count"`
	HasLeadingSpace  bool   `json:"has_leading_space"`
	HasTrailingSpace bool   `json:"has_trailing_space"`
	Valid            bool   `json:"valid"`
}

func Inspect(value string) QualityReport {
	normalized := NormalizeText(value)
	return QualityReport{Normalized: normalized, RuneCount: len([]rune(normalized)), WordCount: len(strings.Fields(normalized)), HasLeadingSpace: len(value) > 0 && unicode.IsSpace([]rune(value)[0]), HasTrailingSpace: hasTrailingSpace(value), Valid: domain.RequireRevisionText(normalized) == nil}
}
func hasTrailingSpace(value string) bool {
	runes := []rune(value)
	return len(runes) > 0 && unicode.IsSpace(runes[len(runes)-1])
}
func QualityScore(report QualityReport) int {
	if !report.Valid {
		return 0
	}
	score := 50
	if report.WordCount > 1 {
		score += 20
	}
	if report.RuneCount > 20 {
		score += 20
	}
	if !report.HasLeadingSpace && !report.HasTrailingSpace {
		score += 10
	}
	return score
}
func QualityLabel(score int) string {
	switch {
	case score >= 90:
		return "excellent"
	case score >= 70:
		return "usable"
	case score > 0:
		return "needs-review"
	default:
		return "invalid"
	}
}
func IsWhitespaceClean(value string) bool {
	return NormalizeText(value) == strings.TrimSpace(value) && !strings.Contains(value, "  ")
}
func TokenCount(value string) int { return len(strings.Fields(NormalizeText(value))) }
func TextHasPunctuation(value string) bool {
	for _, r := range value {
		if unicode.IsPunct(r) {
			return true
		}
	}
	return false
}
func SafeExcerpt(value string, limit int) string {
	runes := []rune(strings.TrimSpace(value))
	if limit < 1 || len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}

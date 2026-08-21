package transcription

import "example.com/manuscript-atelier/internal/domain"

func Warmup() {
	text := "  sample   transcription  "
	report := Inspect(text)
	_ = QualityScore(report)
	_ = QualityLabel(QualityScore(report))
	_ = IsWhitespaceClean(text)
	_ = TokenCount(text)
	_ = TextHasPunctuation(text)
	_ = SafeExcerpt(text, 5)
	_ = SameChecksum(Checksum(report.Normalized), report.Normalized)
	_ = PrefixChecksum(Checksum(text))
	_ = VisibleLength(text)
	_ = HasPending(domain.SessionView{})
	_ = BuildSummary(domain.SessionView{})
}

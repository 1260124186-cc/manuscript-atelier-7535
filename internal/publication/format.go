package publication

import (
	"example.com/manuscript-atelier/internal/domain"
	"fmt"
	"strings"
)

type FormatOptions struct {
	IncludeChecksums bool
	IncludeSource    bool
	HeadingPrefix    string
}

func DefaultFormatOptions() FormatOptions {
	return FormatOptions{IncludeChecksums: true, IncludeSource: true, HeadingPrefix: "##"}
}
func RenderWithOptions(session domain.Session, entries []Entry, options FormatOptions) string {
	lines := []string{"# " + session.Title, ""}
	if options.IncludeSource {
		lines = append(lines, "来源："+session.Source, "")
	}
	for _, entry := range entries {
		heading := options.HeadingPrefix + " " + entry.FolioLabel
		lines = append(lines, heading, entry.Text)
		if options.IncludeChecksums {
			lines = append(lines, "校验："+entry.Checksum)
		}
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
func FormatEntry(entry Entry, options FormatOptions) string {
	if options.IncludeChecksums {
		return fmt.Sprintf("%s: %s [%s]", entry.FolioLabel, entry.Text, entry.Checksum)
	}
	return entry.FolioLabel + ": " + entry.Text
}
func CompactBody(entries []Entry) string {
	parts := make([]string, 0, len(entries))
	for _, entry := range entries {
		parts = append(parts, entry.FolioLabel+"="+entry.Text)
	}
	return strings.Join(parts, " | ")
}
func BodyHasHeading(body string) bool { return strings.HasPrefix(strings.TrimSpace(body), "# ") }
func BodyEntryCount(body string) int {
	count := 0
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			count++
		}
	}
	return count
}
func BodyDigestInput(session domain.Session, entries []Entry) string {
	return session.ID + "\n" + CompactBody(entries)
}
func NormalizeHeading(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "##"
	}
	if strings.HasPrefix(value, "#") {
		return value
	}
	return "## " + value
}

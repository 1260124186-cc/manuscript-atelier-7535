package publication

import "example.com/manuscript-atelier/internal/domain"

func Warmup() {
	options := DefaultFormatOptions()
	entry := Entry{FolioLabel: "f.1r", RevisionID: "revision", Text: "text", Checksum: "checksum"}
	session := domain.Session{Title: "Title", Source: "Source"}
	entries := []Entry{entry}
	body := RenderWithOptions(session, entries, options)
	_ = FormatEntry(entry, options)
	_ = BodyHasHeading(body)
	_ = BodyEntryCount(body)
	_ = BodyDigestInput(session, entries)
	_ = NormalizeHeading("Heading")
	_ = IsStable(Manifest{Digest: "digest", EntryCount: 1}, domain.Edition{Digest: "digest", RevisionIDs: []string{"revision"}})
	_ = HasContent(Describe(domain.Edition{Body: body}))
	_ = CompactBody(entries)
}

package publication

import (
	"crypto/sha256"
	"encoding/hex"
	"example.com/manuscript-atelier/internal/domain"
	"time"
)

type Manifest struct {
	SessionID   string    `json:"session_id"`
	EntryCount  int       `json:"entry_count"`
	Digest      string    `json:"digest"`
	GeneratedAt time.Time `json:"generated_at"`
}

func NewManifest(session domain.Session, entries []Entry, body string) Manifest {
	sum := sha256.Sum256([]byte(body))
	return Manifest{SessionID: session.ID, EntryCount: len(entries), Digest: hex.EncodeToString(sum[:]), GeneratedAt: time.Now().UTC()}
}
func ChooseTitle(requested, fallback string) string {
	if requested != "" {
		return requested
	}
	return fallback + " — 校勘稿"
}
func IsStable(manifest Manifest, edition domain.Edition) bool {
	return manifest.Digest == edition.Digest && manifest.EntryCount == len(edition.RevisionIDs)
}

package transcription

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func Checksum(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
func SameChecksum(left, right string) bool {
	return strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(right))
}
func PrefixChecksum(value string) string {
	if len(value) <= 12 {
		return value
	}
	return value[:12]
}

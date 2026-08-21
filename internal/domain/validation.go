package domain

import (
	"strings"
	"unicode/utf8"
)

func RequireSessionFields(title, source string) error {
	if strings.TrimSpace(title) == "" || strings.TrimSpace(source) == "" {
		return ErrInvalidSession
	}
	return nil
}

func RequireFolioFields(label, excerpt string) error {
	if strings.TrimSpace(label) == "" || strings.TrimSpace(excerpt) == "" {
		return ErrInvalidFolio
	}
	return nil
}

func RequireRevisionText(text string) error {
	if utf8.RuneCountInString(strings.TrimSpace(text)) < 3 {
		return ErrInvalidRevision
	}
	return nil
}

func RequireReviewFields(reviewer, reason string) error {
	if strings.TrimSpace(reviewer) == "" || strings.TrimSpace(reason) == "" {
		return ErrInvalidReviewer
	}
	return nil
}

func SameSession(left, right string) bool {
	return strings.TrimSpace(left) != "" && left == right
}

package domain

import "errors"

var (
	ErrNotFound           = errors.New("requested manuscript resource was not found")
	ErrSessionPublished   = errors.New("published sessions are immutable")
	ErrDuplicateFolio     = errors.New("folio label already exists in this session")
	ErrInvalidSession     = errors.New("session title and source are required")
	ErrInvalidFolio       = errors.New("folio label and excerpt are required")
	ErrInvalidRevision    = errors.New("normalized transcription must contain at least three characters")
	ErrRevisionFinal      = errors.New("review decision already exists for this revision")
	ErrInvalidDecision    = errors.New("review decision must be approved or returned")
	ErrNoApprovedRevision = errors.New("an edition needs at least one approved transcription")
	ErrInvalidReviewer    = errors.New("reviewer name and reason are required")
)

type ConflictError struct{ Message string }

func (e ConflictError) Error() string { return e.Message }

func IsNotFound(err error) bool       { return errors.Is(err, ErrNotFound) }
func IsDuplicateFolio(err error) bool { return errors.Is(err, ErrDuplicateFolio) }

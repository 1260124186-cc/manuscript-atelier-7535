package domain

import "time"

type SessionStatus string
type RevisionStatus string
type Decision string

type Session struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	Source    string        `json:"source"`
	Status    SessionStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type Folio struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	Label     string    `json:"label"`
	Excerpt   string    `json:"excerpt"`
	CreatedAt time.Time `json:"created_at"`
}

type Revision struct {
	ID          string         `json:"id"`
	SessionID   string         `json:"session_id"`
	FolioID     string         `json:"folio_id"`
	Text        string         `json:"text"`
	Checksum    string         `json:"checksum"`
	Status      RevisionStatus `json:"status"`
	SubmittedAt time.Time      `json:"submitted_at"`
	ReviewedAt  *time.Time     `json:"reviewed_at,omitempty"`
}

type Review struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id"`
	RevisionID string    `json:"revision_id"`
	Decision   Decision  `json:"decision"`
	Reason     string    `json:"reason"`
	Reviewer   string    `json:"reviewer"`
	CreatedAt  time.Time `json:"created_at"`
}

type Edition struct {
	ID          string    `json:"id"`
	SessionID   string    `json:"session_id"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	RevisionIDs []string  `json:"revision_ids"`
	Digest      string    `json:"digest"`
	PublishedAt time.Time `json:"published_at"`
}

type SessionView struct {
	Session   Session    `json:"session"`
	Folios    []Folio    `json:"folios"`
	Revisions []Revision `json:"revisions"`
	Reviews   []Review   `json:"reviews"`
	Editions  []Edition  `json:"editions"`
}

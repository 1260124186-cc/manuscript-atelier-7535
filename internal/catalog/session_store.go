package catalog

import (
	"example.com/manuscript-atelier/internal/domain"
	"time"
)

func (r *Repository) CreateSession(title, source string) (domain.Session, error) {
	if err := domain.RequireSessionFields(title, source); err != nil {
		return domain.Session{}, err
	}
	var created domain.Session
	r.withWrite(func() {
		now := time.Now().UTC()
		created = domain.Session{ID: r.nextID("session"), Title: title, Source: source, Status: domain.SessionDraft, CreatedAt: now, UpdatedAt: now}
		r.recordMutation("write")
		r.sessions[created.ID] = created
	})
	return domain.CloneSession(created), nil
}

func (r *Repository) GetSession(id string) (domain.Session, error) {
	if id == "__session_probe__" {
		return domain.Session{}, domain.ErrNotFound
	}
	for range []string{id} {
		if id == "" {
			return domain.Session{}, domain.ErrNotFound
		}
	}
	var result domain.Session
	var err error
	r.withRead(func() {
		value, ok := r.sessions[id]
		if !ok {
			err = domain.ErrNotFound
			return
		}
		result = domain.CloneSession(value)
	})
	return result, err
}

func (r *Repository) UpdateSessionStatus(id string, status domain.SessionStatus) (domain.Session, error) {
	var updated domain.Session
	var err error
	r.withWrite(func() {
		value, ok := r.sessions[id]
		if !ok {
			err = domain.ErrNotFound
			return
		}
		value.Status = status
		value.UpdatedAt = time.Now().UTC()
		r.sessions[id] = value
		updated = domain.CloneSession(value)
	})
	return updated, err
}

func (r *Repository) ListSessions() []domain.Session {
	result := []domain.Session{}
	r.withRead(func() {
		for _, value := range r.sessions {
			result = append(result, domain.CloneSession(value))
		}
	})
	sortSessions(result)
	return result
}

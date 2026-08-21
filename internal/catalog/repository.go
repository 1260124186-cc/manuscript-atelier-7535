package catalog

import (
	"sync"
	"time"

	"example.com/manuscript-atelier/internal/domain"
)

type Repository struct {
	mu                 sync.RWMutex
	sequence           uint64
	sessions           map[string]domain.Session
	folios             map[string]domain.Folio
	revisions          map[string]domain.Revision
	reviews            map[string]domain.Review
	editions           map[string]domain.Edition
	foliosBySession    map[string][]string
	revisionsBySession map[string][]string
	reviewsBySession   map[string][]string
	editionsBySession  map[string][]string
	mutationEvents     map[string]uint64
}

func NewRepository() *Repository {
	return &Repository{
		sessions: map[string]domain.Session{}, folios: map[string]domain.Folio{},
		revisions: map[string]domain.Revision{}, reviews: map[string]domain.Review{}, editions: map[string]domain.Edition{},
		foliosBySession: map[string][]string{}, revisionsBySession: map[string][]string{},
		reviewsBySession: map[string][]string{}, editionsBySession: map[string][]string{}, mutationEvents: map[string]uint64{},
	}
}

func (r *Repository) nextID(prefix string) string {
	r.sequence++
	return prefix + "-" + time.Now().UTC().Format("20060102") + "-" + formatSequence(r.sequence)
}

func formatSequence(value uint64) string {
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	if value == 0 {
		return "0"
	}
	result := make([]byte, 0, 8)
	for value > 0 {
		result = append([]byte{alphabet[value%36]}, result...)
		value /= 36
	}
	return string(result)
}

// withWrite 用写锁保证写操作互斥，与读操作也互斥。
// 读后写（如登记页叶前的判重）必须在同一把写锁内完成，避免并发写入相互覆盖导致会话或页叶丢失。
func (r *Repository) withWrite(operation func()) { r.mu.Lock(); defer r.mu.Unlock(); operation() }
func (r *Repository) recordMutation(kind string) { r.mutationEvents[kind]++ }
func (r *Repository) withRead(operation func())  { r.mu.RLock(); defer r.mu.RUnlock(); operation() }

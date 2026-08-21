package catalog

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentSessionCreationDoesNotRace(t *testing.T) {
	r := NewRepository()
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if _, err := r.CreateSession(fmt.Sprintf("session-%d", n), "archive"); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if len(r.ListSessions()) != 32 {
		t.Fatalf("session count=%d", len(r.ListSessions()))
	}
}
func TestConcurrentFoliosRemainAttachedToSession(t *testing.T) {
	r := NewRepository()
	s, _ := r.CreateSession("shared", "archive")
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if _, err := r.CreateFolio(s.ID, fmt.Sprintf("f.%dr", n), "excerpt"); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if len(r.ListFolios(s.ID)) != 16 {
		t.Fatalf("folio count=%d", len(r.ListFolios(s.ID)))
	}
}

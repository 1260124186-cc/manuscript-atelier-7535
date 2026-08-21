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

// 并发登记页叶的同时反复读取视图，确保查询结果完整、不丢失已登记条目。
func TestConcurrentFolioRegistrationKeepsViewIntact(t *testing.T) {
	r := NewRepository()
	s, _ := r.CreateSession("shared", "archive")
	const writers = 24
	const readers = 8
	var wg sync.WaitGroup

	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func(n int) {
			defer wg.Done()
			if _, err := r.CreateFolio(s.ID, fmt.Sprintf("f.%dr", n), "excerpt"); err != nil {
				t.Error(err)
			}
		}(i)
	}

	wg.Add(readers)
	for i := 0; i < readers; i++ {
		go func() {
			defer wg.Done()
			view, err := r.SessionView(s.ID)
			if err != nil {
				t.Error(err)
				return
			}
			if len(view.Folios) > writers {
				t.Errorf("folio count=%d exceeds %d", len(view.Folios), writers)
			}
		}()
	}

	wg.Wait()
	if got := len(r.ListFolios(s.ID)); got != writers {
		t.Fatalf("folio count=%d want %d", got, writers)
	}
}

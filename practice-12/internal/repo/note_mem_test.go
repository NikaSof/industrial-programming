package repo

import (
	"borovskaya/pr12/internal/core"
	"sync"
	"testing"
	"time"
)

func TestConcurrentCreateAndIsolation(t *testing.T) {
	r := NewNoteRepoMem()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = r.Create(core.Note{Title: "Test"}) }()
	}
	wg.Wait()
	items, _ := r.List()
	if len(items) != 50 {
		t.Fatal("lost notes")
	}
	for i, n := range items {
		if n.ID != int64(i+1) {
			t.Fatal("duplicate or unordered IDs")
		}
	}
	now := time.Now().UTC()
	content := "text"
	n, _ := r.Update(1, nil, &content, now)
	*n.UpdatedAt = time.Time{}
	stored, _ := r.ByID(1)
	if stored.UpdatedAt.IsZero() {
		t.Fatal("external mutation")
	}
}

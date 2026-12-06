package repo

import (
	"sort"
	"sync"
	"time"

	"borovskaya/pr12/internal/core"
)

type NoteRepoMem struct {
	mu    sync.RWMutex
	notes map[int64]core.Note
	next  int64
}

func NewNoteRepoMem() *NoteRepoMem {
	return &NoteRepoMem{notes: make(map[int64]core.Note)}
}

// Копируем указатель на дату: вызывающий код не должен менять данные map.
func clone(n core.Note) core.Note {
	if n.UpdatedAt != nil {
		updated := *n.UpdatedAt
		n.UpdatedAt = &updated
	}
	return n
}

func (r *NoteRepoMem) Create(n core.Note) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	n.ID = r.next
	r.notes[n.ID] = clone(n)
	return clone(n), nil
}

func (r *NoteRepoMem) List() ([]core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		items = append(items, clone(n))
	}
	// Итерация map не гарантирует порядок; список возвращаем по возрастанию ID.
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items, nil
}

func (r *NoteRepoMem) ByID(id int64) (core.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	return clone(n), nil
}

func (r *NoteRepoMem) Update(id int64, title, content *string, updated time.Time) (core.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	// Чтение и изменение выполняются под одной блокировкой.
	if title != nil {
		n.Title = *title
	}
	if content != nil {
		n.Content = *content
	}
	n.UpdatedAt = &updated
	r.notes[id] = clone(n)
	return clone(n), nil
}

func (r *NoteRepoMem) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return core.ErrNotFound
	}
	delete(r.notes, id)
	return nil
}

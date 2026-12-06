package service

import (
	"strings"
	"time"

	"borovskaya/pr11/internal/core"
)

type NoteRepository interface {
	Create(core.Note) (core.Note, error)
	List() ([]core.Note, error)
	ByID(int64) (core.Note, error)
	Update(int64, *string, *string, time.Time) (core.Note, error)
	Delete(int64) error
}

type NoteService struct{ repo NoteRepository }

func NewNoteService(repo NoteRepository) *NoteService { return &NoteService{repo: repo} }

func (s *NoteService) Create(title, content string) (core.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return core.Note{}, core.ErrInvalid
	}
	return s.repo.Create(core.Note{Title: title, Content: content, CreatedAt: time.Now().UTC()})
}

func (s *NoteService) List() ([]core.Note, error)       { return s.repo.List() }
func (s *NoteService) ByID(id int64) (core.Note, error) { return s.repo.ByID(id) }
func (s *NoteService) Delete(id int64) error            { return s.repo.Delete(id) }

func (s *NoteService) Update(id int64, title, content *string) (core.Note, error) {
	if title == nil && content == nil {
		return core.Note{}, core.ErrInvalid
	}
	if title != nil {
		trimmed := strings.TrimSpace(*title)
		if trimmed == "" {
			return core.Note{}, core.ErrInvalid
		}
		title = &trimmed
	}
	return s.repo.Update(id, title, content, time.Now().UTC())
}

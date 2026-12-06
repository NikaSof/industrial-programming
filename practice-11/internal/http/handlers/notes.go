package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"borovskaya/pr11/internal/core"
	"borovskaya/pr11/internal/core/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct{ Service *service.NoteService }

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Error(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, core.ErrNotFound):
		Error(w, 404, "not_found")
	case errors.Is(err, core.ErrInvalid):
		Error(w, 400, "invalid_note_data")
	default:
		Error(w, 500, "internal_server_error")
	}
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		Error(w, 415, "json_required")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		Error(w, 400, "invalid_json")
		return false
	}
	if err := d.Decode(new(any)); !errors.Is(err, io.EOF) {
		Error(w, 400, "invalid_json")
		return false
	}
	return true
}

func noteID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		Error(w, 400, "invalid_id")
		return 0, false
	}
	return id, true
}

func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if !decode(w, r, &in) {
		return
	}
	n, err := h.Service.Create(in.Title, in.Content)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Location", "/api/v1/notes/"+strconv.FormatInt(n.ID, 10))
	writeJSON(w, 201, n)
}

func (h *Handler) ListNotes(w http.ResponseWriter, r *http.Request) {
	items, err := h.Service.List()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, items)
}

func (h *Handler) GetNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	n, err := h.Service.ByID(id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, n)
}

func (h *Handler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	var in struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
	}
	if !decode(w, r, &in) {
		return
	}
	n, err := h.Service.Update(id, in.Title, in.Content)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, n)
}

func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	if err := h.Service.Delete(id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(204)
}

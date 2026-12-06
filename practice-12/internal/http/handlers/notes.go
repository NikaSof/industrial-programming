package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"borovskaya/pr12/internal/core"
	"borovskaya/pr12/internal/core/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct{ Service *service.NoteService }

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Error(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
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

// CreateNote godoc
// @Summary Создать заметку
// @Description Заголовок обязателен и не может состоять из пробелов. ID и даты задаёт сервер. Неизвестные поля запрещены. JSON не более 1 МиБ.
// @Tags notes
// @Accept json
// @Produce json
// @Param input body NoteCreate true "Новая заметка"
// @Success 201 {object} core.Note
// @Header 201 {string} Location "Адрес созданной заметки"
// @Failure 400 {object} ErrorResponse "invalid_json или invalid_note_data"
// @Failure 415 {object} ErrorResponse "json_required"
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes [post]
func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
	var in NoteCreate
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

// ListNotes godoc
// @Summary Список заметок
// @Description Все заметки по возрастанию ID. Пустой результат — []. Поиск и пагинация не реализованы.
// @Tags notes
// @Produce json
// @Success 200 {array} core.Note
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes [get]
func (h *Handler) ListNotes(w http.ResponseWriter, r *http.Request) {
	items, err := h.Service.List()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, items)
}

// GetNote godoc
// @Summary Получить заметку
// @Tags notes
// @Produce json
// @Param id path int true "Положительный ID" minimum(1)
// @Success 200 {object} core.Note
// @Failure 400 {object} ErrorResponse "invalid_id"
// @Failure 404 {object} ErrorResponse "not_found"
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes/{id} [get]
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

// UpdateNote godoc
// @Summary Частично обновить заметку
// @Description Хотя бы одно строковое поле. Пустой title запрещён; пустой content очищает текст. null не меняет поле; только null или пустой объект дают 400. ID и createdAt сохраняются.
// @Tags notes
// @Accept json
// @Produce json
// @Param id path int true "Положительный ID" minimum(1)
// @Param input body NoteUpdate true "Изменяемые поля"
// @Success 200 {object} core.Note
// @Failure 400 {object} ErrorResponse "invalid_json, invalid_id или invalid_note_data"
// @Failure 404 {object} ErrorResponse "not_found"
// @Failure 415 {object} ErrorResponse "json_required"
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes/{id} [patch]
func (h *Handler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	var in NoteUpdate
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

// DeleteNote godoc
// @Summary Удалить заметку
// @Tags notes
// @Produce json
// @Param id path int true "Положительный ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 {object} ErrorResponse "invalid_id"
// @Failure 404 {object} ErrorResponse "not_found"
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes/{id} [delete]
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

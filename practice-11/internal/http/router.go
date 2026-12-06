package httpx

import (
	"borovskaya/pr11/internal/http/handlers"
	"github.com/go-chi/chi/v5"
	"net/http"
)

func NewRouter(h *handlers.Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/api/v1/notes", h.ListNotes)
	r.Post("/api/v1/notes", h.CreateNote)
	r.Get("/api/v1/notes/{id}", h.GetNote)
	r.Patch("/api/v1/notes/{id}", h.UpdateNote)
	r.Delete("/api/v1/notes/{id}", h.DeleteNote)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { handlers.Error(w, 404, "not_found") })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) { handlers.Error(w, 405, "method_not_allowed") })
	return r
}

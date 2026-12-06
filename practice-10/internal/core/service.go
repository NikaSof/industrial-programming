package core

import (
	"borovskaya/pr10/internal/http/middleware"
	token "borovskaya/pr10/internal/platform/jwt"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

type userRepo interface {
	CheckPassword(string, string) (User, error)
	ByID(int64) (User, error)
}
type Service struct {
	repo userRepo
	jwt  *token.HS256
}

func NewService(r userRepo, j *token.HS256) *Service { return &Service{repo: r, jwt: j} }
func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		middleware.Error(w, 415, "json_required")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		middleware.Error(w, 400, "invalid_json")
		return false
	}
	if err := d.Decode(new(any)); !errors.Is(err, io.EOF) {
		middleware.Error(w, 400, "invalid_json")
		return false
	}
	return true
}
func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Email == "" || in.Password == "" {
		middleware.Error(w, 400, "invalid_credentials")
		return
	}
	u, err := s.repo.CheckPassword(in.Email, in.Password)
	if err != nil {
		middleware.Error(w, 401, "unauthorized")
		return
	}
	pair, err := s.jwt.Issue(u.ID, u.Email, u.Role)
	if err != nil {
		middleware.Error(w, 500, "token_error")
		return
	}
	jsonOK(w, pair)
}
func (s *Service) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Refresh string `json:"refresh"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Refresh == "" {
		middleware.Error(w, 400, "refresh_required")
		return
	}
	pair, err := s.jwt.Rotate(in.Refresh)
	if errors.Is(err, token.ErrInvalid) {
		middleware.Error(w, 401, "unauthorized")
		return
	}
	if err != nil {
		middleware.Error(w, 500, "token_error")
		return
	}
	jsonOK(w, pair)
}
func (s *Service) MeHandler(w http.ResponseWriter, r *http.Request) {
	c, ok := middleware.ClaimsFrom(r.Context())
	if !ok {
		middleware.Error(w, 401, "unauthorized")
		return
	}
	id, _ := strconv.ParseInt(c.Subject, 10, 64)
	jsonOK(w, User{ID: id, Email: c.Email, Role: c.Role})
}
func (s *Service) UserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		middleware.Error(w, 404, "not_found")
		return
	}
	u, err := s.repo.ByID(id)
	if err != nil {
		middleware.Error(w, 404, "not_found")
		return
	}
	jsonOK(w, u)
}
func (s *Service) AdminStats(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"users": 2, "version": "1.0"})
}

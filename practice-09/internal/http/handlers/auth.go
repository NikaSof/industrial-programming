package handlers

import (
	"borovskaya/pr9/internal/core"
	"borovskaya/pr9/internal/repo"
	"context"
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type AuthHandler struct {
	Users      *repo.UserRepo
	BcryptCost int
}
type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type authResp struct {
	Status string `json:"status"`
	User   any    `json:"user,omitempty"`
}

func decode(w http.ResponseWriter, r *http.Request, in *credentials) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(in); err != nil {
		writeErr(w, 400, "invalid_json")
		return false
	}
	if err := d.Decode(new(any)); !errors.Is(err, io.EOF) {
		writeErr(w, 400, "invalid_json")
		return false
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	return true
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	address, err := mail.ParseAddress(in.Email)
	if err != nil || address.Address != in.Email || len(in.Email) > 255 {
		writeErr(w, 400, "invalid_email")
		return
	}
	// Минимум считаем в Unicode-символах, предел bcrypt — именно в байтах.
	if utf8.RuneCountInString(in.Password) < 8 || len(in.Password) > 72 {
		writeErr(w, 400, "password_min_8_chars_max_72_bytes")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), h.BcryptCost)
	if err != nil {
		writeErr(w, 500, "hash_failed")
		return
	}
	u := core.User{Email: in.Email, PasswordHash: string(hash)}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.Users.Create(ctx, &u); err != nil {
		if errors.Is(err, repo.ErrEmailTaken) {
			writeErr(w, 409, "email_taken")
			return
		}
		writeErr(w, 500, "db_error")
		return
	}
	writeJSON(w, 201, authResp{Status: "ok", User: map[string]any{"id": u.ID, "email": u.Email}})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	if in.Email == "" || in.Password == "" {
		writeErr(w, 400, "email_and_password_required")
		return
	}
	if len(in.Password) > 72 {
		writeErr(w, 401, "invalid_credentials")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, err := h.Users.ByEmail(ctx, in.Email)
	if errors.Is(err, repo.ErrUserNotFound) {
		writeErr(w, 401, "invalid_credentials")
		return
	}
	if err != nil {
		writeErr(w, 500, "db_error")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		writeErr(w, 401, "invalid_credentials")
		return
	}
	writeJSON(w, 200, authResp{Status: "ok", User: map[string]any{"id": u.ID, "email": u.Email}})
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
func writeErr(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

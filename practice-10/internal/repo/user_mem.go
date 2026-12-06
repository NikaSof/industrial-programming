package repo

import (
	"borovskaya/pr10/internal/core"
	"errors"
	"golang.org/x/crypto/bcrypt"
)

var ErrNotFound = errors.New("user not found")
var ErrBadCreds = errors.New("bad credentials")

type record struct {
	user core.User
	hash []byte
}
type UserMem struct{ users map[string]record }

func NewUserMem() (*UserMem, error) {
	r := &UserMem{users: make(map[string]record)}
	for _, u := range []core.User{{ID: 1, Email: "admin@example.com", Role: "admin"}, {ID: 2, Email: "user@example.com", Role: "user"}} {
		hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		r.users[u.Email] = record{user: u, hash: hash}
	}
	return r, nil
}
func (r *UserMem) CheckPassword(email, pass string) (core.User, error) {
	rec, ok := r.users[email]
	if !ok || len(pass) > 72 {
		return core.User{}, ErrBadCreds
	}
	if bcrypt.CompareHashAndPassword(rec.hash, []byte(pass)) != nil {
		return core.User{}, ErrBadCreds
	}
	return rec.user, nil
}
func (r *UserMem) ByID(id int64) (core.User, error) {
	for _, rec := range r.users {
		if rec.user.ID == id {
			return rec.user, nil
		}
	}
	return core.User{}, ErrNotFound
}

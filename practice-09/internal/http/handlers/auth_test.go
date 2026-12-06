package handlers

import (
	"borovskaya/pr9/internal/core"
	"borovskaya/pr9/internal/repo"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAuth(t *testing.T) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("set TEST_DB_DSN to run PostgreSQL integration test")
	}
	db, err := repo.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	t.Cleanup(func() { _ = pool.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	users := repo.NewUserRepo(db)
	if err := users.AutoMigrate(ctx); err != nil {
		t.Fatal(err)
	}
	email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
	email2 := "second-" + email
	t.Cleanup(func() {
		if err := db.Where("email IN ?", []string{email, email2}).Delete(&core.User{}).Error; err != nil {
			t.Error(err)
		}
	})
	h := &AuthHandler{Users: users, BcryptCost: 12}
	call := func(login bool, email, password string, status int) []byte {
		t.Helper()
		body, _ := json.Marshal(credentials{Email: email, Password: password})
		r := httptest.NewRequest("POST", "/", bytes.NewReader(body))
		w := httptest.NewRecorder()
		if login {
			h.Login(w, r)
		} else {
			h.Register(w, r)
		}
		if w.Code != status {
			t.Fatalf("status=%d want=%d body=%s", w.Code, status, w.Body.String())
		}
		if bytes.Contains(w.Body.Bytes(), []byte("password")) && status < 300 {
			t.Fatal("password field exposed")
		}
		if bytes.Contains(w.Body.Bytes(), []byte("$2")) {
			t.Fatal("hash exposed")
		}
		return w.Body.Bytes()
	}
	call(false, " "+strings.ToUpper(email)+" ", "Secret123!", 201)
	call(false, email, "AnotherPass", 409)
	call(true, email, "Secret123!", 200)
	wrong := call(true, email, "wrong", 401)
	missing := call(true, "missing-"+email, "wrong", 401)
	if !bytes.Equal(wrong, missing) {
		t.Fatal("credential errors differ")
	}
	call(false, "invalid", "Secret123!", 400)
	call(false, email2, "short", 400)
	call(false, email2, strings.Repeat("a", 73), 400)
	call(true, email, "", 400)
	call(false, email2, "Secret123!", 201)
	u, err := users.ByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	u2, err := users.ByEmail(ctx, email2)
	if err != nil {
		t.Fatal(err)
	}
	if u.PasswordHash == u2.PasswordHash {
		t.Fatal("identical salted hashes")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("Secret123!")) != nil {
		t.Fatal("invalid stored hash")
	}
	if cost, err := bcrypt.Cost([]byte(u.PasswordHash)); err != nil || cost != 12 {
		t.Fatal("wrong cost")
	}
	for _, raw := range []string{`{`, `{"email":"x","unknown":1}`, `{} {}`} {
		w := httptest.NewRecorder()
		h.Register(w, httptest.NewRequest("POST", "/", strings.NewReader(raw)))
		if w.Code != 400 {
			t.Fatal("invalid JSON accepted")
		}
	}
}

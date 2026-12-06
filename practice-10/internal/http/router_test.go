package router

import (
	"borovskaya/pr10/internal/platform/config"
	token "borovskaya/pr10/internal/platform/jwt"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAuthFlow(t *testing.T) {
	r, err := Build(config.Config{JWTSecret: []byte(strings.Repeat("test", 8)), JWTTTL: 15 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body, bearer string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d", method, path, w.Code, status)
		}
		return w.Body.Bytes()
	}
	login := func(email string) token.Pair {
		t.Helper()
		raw := request("POST", "/api/v1/login", `{"email":"`+email+`","password":"secret123"}`, "", 200)
		var p token.Pair
		if err := json.Unmarshal(raw, &p); err != nil {
			t.Fatal(err)
		}
		if p.Access == "" || p.Refresh == "" {
			t.Fatal("missing pair")
		}
		return p
	}
	a := login("admin@example.com")
	u := login("user@example.com")
	request("GET", "/api/v1/me", "", a.Access, 200)
	request("GET", "/api/v1/admin/stats", "", a.Access, 200)
	request("GET", "/api/v1/admin/stats", "", u.Access, 403)
	body := request("GET", "/api/v1/users/2", "", u.Access, 200)
	if !strings.Contains(string(body), "user@example.com") {
		t.Fatal("wrong profile")
	}
	request("GET", "/api/v1/users/1", "", u.Access, 403)
	request("GET", "/api/v1/users/2", "", a.Access, 200)
	request("GET", "/api/v1/me", "", "", 401)
	request("GET", "/api/v1/me", "", u.Refresh, 401)
	request("GET", "/api/v1/me", "", "broken", 401)
	request("POST", "/api/v1/login", `{"email":"admin@example.com","password":"wrong"}`, "", 401)
	request("POST", "/api/v1/login", `{}`, "", 400)
	request("POST", "/api/v1/refresh", `{"refresh":"`+u.Access+`"}`, "", 401)
	raw := request("POST", "/api/v1/refresh", `{"refresh":"`+u.Refresh+`"}`, "", 200)
	var fresh token.Pair
	if err := json.Unmarshal(raw, &fresh); err != nil {
		t.Fatal(err)
	}
	if fresh.Access == u.Access || fresh.Refresh == u.Refresh {
		t.Fatal("tokens not rotated")
	}
	request("POST", "/api/v1/refresh", `{"refresh":"`+u.Refresh+`"}`, "", 401)
	request("GET", "/api/v1/me", "", fresh.Access, 200)
	// Обновление не отзывает старый access: он действует до exp.
	request("GET", "/api/v1/me", "", u.Access, 200)
	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest("POST", "/api/v1/refresh", strings.NewReader(`{"refresh":"`+a.Refresh+`"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			statuses <- w.Code
		}()
	}
	wg.Wait()
	close(statuses)
	counts := map[int]int{}
	for s := range statuses {
		counts[s]++
	}
	if counts[200] != 1 || counts[401] != 1 {
		t.Fatalf("concurrent rotation: %v", counts)
	}
}

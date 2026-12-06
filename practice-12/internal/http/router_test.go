package httpx

import (
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"borovskaya/pr12/internal/core"
	"borovskaya/pr12/internal/core/service"
	"borovskaya/pr12/internal/http/handlers"
	"borovskaya/pr12/internal/repo"
)

func TestCRUD(t *testing.T) {
	r := NewRouter(&handlers.Handler{Service: service.NewNoteService(repo.NewNoteRepoMem())})
	request := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: %d want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		if status != 204 && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Fatal("non-JSON response")
		}
		return w
	}
	decode := func(w *httptest.ResponseRecorder) core.Note {
		t.Helper()
		var n core.Note
		if err := json.Unmarshal(w.Body.Bytes(), &n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const base = "/api/v1/notes"
	if got := strings.TrimSpace(request("GET", base, "", 200).Body.String()); got != "[]" {
		t.Fatal("empty list", got)
	}
	w := request("POST", base, `{"title":"  Первая заметка  ","content":"Текст"}`, 201)
	n := decode(w)
	path := base + "/" + strconv.FormatInt(n.ID, 10)
	if n.ID <= 0 || n.Title != "Первая заметка" || n.CreatedAt.IsZero() || n.UpdatedAt != nil || w.Header().Get("Location") != path {
		t.Fatal("invalid created note")
	}
	if got := decode(request("GET", path, "", 200)); got.Content != "Текст" {
		t.Fatal("read failed")
	}
	second := decode(request("POST", base, `{"title":"Вторая"}`, 201))
	var list []core.Note
	if err := json.Unmarshal(request("GET", base, "", 200).Body.Bytes(), &list); err != nil || len(list) != 2 || list[0].ID != n.ID || list[1].ID != second.ID {
		t.Fatal("list order")
	}
	u := decode(request("PATCH", path, `{"content":"Обновлено"}`, 200))
	if u.Title != n.Title || u.Content != "Обновлено" || u.UpdatedAt == nil || !u.CreatedAt.Equal(n.CreatedAt) {
		t.Fatal("partial update failed")
	}
	if got := decode(request("PATCH", path, `{"content":""}`, 200)); got.Content != "" {
		t.Fatal("cannot clear content")
	}
	for _, body := range []string{`{}`, `{"title":" "}`, `{"content":null}`, `{"unknown":1}`, `{} {}`} {
		request("PATCH", path, body, 400)
	}
	request("POST", base, `{"title":" "}`, 400)
	request("POST", base, `{"id":55,"title":"X"}`, 400)
	request("GET", base+"/abc", "", 400)
	request("GET", base+"/0", "", 400)
	request("GET", base+"/99999", "", 404)
	request("PATCH", base+"/99999", `{"content":"X"}`, 404)
	if body := request("DELETE", path, "", 204).Body.String(); body != "" {
		t.Fatal("204 body")
	}
	request("GET", path, "", 404)
	request("DELETE", path, "", 404)
	request("PUT", base, "", 405)
	request("GET", "/unknown", "", 404)
	req := httptest.NewRequest("POST", base, strings.NewReader(`{}`))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 415 {
		t.Fatal("missing content type")
	}
}

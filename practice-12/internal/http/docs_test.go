package httpx

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"borovskaya/pr12/internal/core/service"
	"borovskaya/pr12/internal/http/handlers"
	"borovskaya/pr12/internal/repo"
)

func TestSwagger(t *testing.T) {
	r := NewRouter(&handlers.Handler{Service: service.NewNoteService(repo.NewNoteRepoMem())})
	get := func(path string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Fatalf("%s: %d want %d", path, w.Code, want)
		}
		return w
	}
	if got := get("/docs", 302).Header().Get("Location"); got != "/docs/index.html" {
		t.Fatal(got)
	}
	if !strings.Contains(get("/docs/index.html", 200).Body.String(), "SwaggerUIBundle") {
		t.Fatal("missing UI")
	}
	get("/docs/swagger-ui.css", 200)
	get("/docs/swagger-ui-bundle.js", 200)
	var doc struct {
		Swagger  string `json:"swagger"`
		BasePath string `json:"basePath"`
		Paths    map[string]map[string]struct {
			Responses  map[string]json.RawMessage `json:"responses"`
			Parameters []struct {
				Name string `json:"name"`
				In   string `json:"in"`
			} `json:"parameters"`
		} `json:"paths"`
		Definitions map[string]json.RawMessage `json:"definitions"`
	}
	if err := json.Unmarshal(get("/docs/doc.json", 200).Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Swagger != "2.0" || doc.BasePath != "/api/v1" {
		t.Fatal("wrong specification format/basePath")
	}
	count := 0
	for _, operations := range doc.Paths {
		count += len(operations)
	}
	if count != 5 {
		t.Fatalf("operations: %d", count)
	}
	for _, op := range []struct{ path, method, status string }{{"/notes", "get", "200"}, {"/notes", "post", "201"}, {"/notes/{id}", "get", "200"}, {"/notes/{id}", "patch", "200"}, {"/notes/{id}", "delete", "204"}} {
		if _, ok := doc.Paths[op.path][op.method].Responses[op.status]; !ok {
			t.Fatalf("missing response: %+v", op)
		}
	}
	for _, param := range doc.Paths["/notes"]["get"].Parameters {
		if param.In == "query" {
			t.Fatal("undocumented functionality in schema")
		}
	}
	for _, name := range []string{"core.Note", "handlers.NoteCreate", "handlers.NoteUpdate"} {
		if _, ok := doc.Definitions[name]; !ok {
			t.Fatal("missing model", name)
		}
	}
}

// Package main запускает учебный Notes API.
//
// @title Notes API
// @version 1.0
// @description CRUD заметок в памяти. Документация генерируется из Go-аннотаций.
// @BasePath /api/v1
package main

import (
	"log"
	"net/http"
	"time"

	"borovskaya/pr12/internal/core/service"
	httpx "borovskaya/pr12/internal/http"
	"borovskaya/pr12/internal/http/handlers"
	"borovskaya/pr12/internal/repo"
)

func main() {
	storage := repo.NewNoteRepoMem()
	notes := service.NewNoteService(storage)
	h := &handlers.Handler{Service: notes}
	r := httpx.NewRouter(h)
	s := &http.Server{Addr: "127.0.0.1:8080", Handler: r, ReadHeaderTimeout: 5 * time.Second}
	log.Println("Server started at http://127.0.0.1:8080")
	log.Fatal(s.ListenAndServe())
}

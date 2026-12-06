package main

import (
	"borovskaya/pr9/internal/http/handlers"
	"borovskaya/pr9/internal/platform/config"
	"borovskaya/pr9/internal/repo"
	"context"
	"errors"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := repo.Open(cfg.DBDSN)
	if err != nil {
		return errors.New("database connection failed: check DB_DSN and PostgreSQL")
	}
	pool, err := db.DB()
	if err != nil {
		return errors.New("database pool unavailable")
	}
	defer pool.Close()
	users := repo.NewUserRepo(db)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := users.AutoMigrate(ctx); err != nil {
		return errors.New("users migration failed")
	}
	auth := &handlers.AuthHandler{Users: users, BcryptCost: cfg.BcryptCost}
	r := chi.NewRouter()
	r.Post("/auth/register", auth.Register)
	r.Post("/auth/login", auth.Login)
	server := &http.Server{Addr: cfg.Addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("AutoMigrate users: OK; bcrypt cost: %d", cfg.BcryptCost)
	log.Printf("Listening on http://%s", cfg.Addr)
	return server.ListenAndServe()
}

package router

import (
	"borovskaya/pr10/internal/core"
	"borovskaya/pr10/internal/http/middleware"
	"borovskaya/pr10/internal/platform/config"
	token "borovskaya/pr10/internal/platform/jwt"
	"borovskaya/pr10/internal/repo"
	"github.com/go-chi/chi/v5"
	"net/http"
)

func Build(cfg config.Config) (http.Handler, error) {
	users, err := repo.NewUserMem()
	if err != nil {
		return nil, err
	}
	jwt := token.NewHS256(cfg.JWTSecret, cfg.JWTTTL)
	svc := core.NewService(users, jwt)
	r := chi.NewRouter()
	r.Post("/api/v1/login", svc.LoginHandler)
	r.Post("/api/v1/refresh", svc.RefreshHandler)
	r.Group(func(p chi.Router) {
		p.Use(middleware.AuthN(jwt), middleware.AuthZRoles("admin", "user"))
		p.Get("/api/v1/me", svc.MeHandler)
		p.With(middleware.OwnProfile).Get("/api/v1/users/{id}", svc.UserHandler)
	})
	r.With(middleware.AuthN(jwt), middleware.AuthZRoles("admin")).Get("/api/v1/admin/stats", svc.AdminStats)
	return r, nil
}

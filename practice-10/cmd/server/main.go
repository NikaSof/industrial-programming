package main

import (
	router "borovskaya/pr10/internal/http"
	"borovskaya/pr10/internal/platform/config"
	"log"
	"net/http"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	mux, err := router.Build(cfg)
	if err != nil {
		log.Fatal("initialize users failed")
	}
	addr := "127.0.0.1:" + cfg.Port
	log.Printf("Listening on http://%s; access TTL=%s; refresh TTL=168h", addr, cfg.JWTTTL)
	s := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}

package config

import (
	"errors"
	"os"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

type Config struct {
	DBDSN      string
	BcryptCost int
	Addr       string
}

func Load() (Config, error) {
	cfg := Config{DBDSN: os.Getenv("DB_DSN"), BcryptCost: 12, Addr: os.Getenv("APP_ADDR")}
	if cfg.DBDSN == "" {
		return Config{}, errors.New("DB_DSN is required")
	}
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8080"
	}
	if raw := os.Getenv("BCRYPT_COST"); raw != "" {
		cost, err := strconv.Atoi(raw)
		if err != nil || cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
			return Config{}, errors.New("BCRYPT_COST must be an integer from 4 to 31")
		}
		cfg.BcryptCost = cost
	}
	return cfg, nil
}

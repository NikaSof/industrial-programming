package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port      string
	JWTSecret []byte
	JWTTTL    time.Duration
}

func Load() (Config, error) {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return Config{}, errors.New("invalid APP_PORT")
	}
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return Config{}, errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	ttl := 15 * time.Minute
	if raw := os.Getenv("JWT_TTL"); raw != "" {
		ttl, err = time.ParseDuration(raw)
		if err != nil || ttl < time.Second {
			return Config{}, errors.New("JWT_TTL must be at least 1s")
		}
	}
	return Config{Port: port, JWTSecret: []byte(secret), JWTTTL: ttl}, nil
}

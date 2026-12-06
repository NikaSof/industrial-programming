package jwt

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	lib "github.com/golang-jwt/jwt/v5"
	"strconv"
	"sync"
	"time"
)

var ErrInvalid = errors.New("invalid token")

type Claims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Kind  string `json:"token_type"`
	lib.RegisteredClaims
}
type Pair struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
}
type HS256 struct {
	secret  []byte
	ttl     time.Duration
	mu      sync.Mutex
	revoked map[string]time.Time
}

func NewHS256(secret []byte, ttl time.Duration) *HS256 {
	return &HS256{secret: append([]byte(nil), secret...), ttl: ttl, revoked: make(map[string]time.Time)}
}
func (h *HS256) sign(id, email, role, kind string, ttl time.Duration) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	now := time.Now()
	claims := Claims{Email: email, Role: role, Kind: kind, RegisteredClaims: lib.RegisteredClaims{
		Subject: id, Issuer: "pz10-auth", Audience: lib.ClaimStrings{"pz10-clients"}, ID: hex.EncodeToString(b),
		IssuedAt: lib.NewNumericDate(now), ExpiresAt: lib.NewNumericDate(now.Add(ttl)),
	}}
	return lib.NewWithClaims(lib.SigningMethodHS256, claims).SignedString(h.secret)
}
func (h *HS256) Issue(id int64, email, role string) (Pair, error) {
	sub := strconv.FormatInt(id, 10)
	access, err := h.sign(sub, email, role, "access", h.ttl)
	if err != nil {
		return Pair{}, err
	}
	refresh, err := h.sign(sub, email, role, "refresh", 7*24*time.Hour)
	if err != nil {
		return Pair{}, err
	}
	return Pair{Access: access, Refresh: refresh}, nil
}
func (h *HS256) Parse(raw, kind string) (*Claims, error) {
	c := new(Claims)
	token, err := lib.ParseWithClaims(raw, c, func(t *lib.Token) (any, error) { return h.secret, nil },
		lib.WithValidMethods([]string{"HS256"}), lib.WithIssuer("pz10-auth"), lib.WithAudience("pz10-clients"), lib.WithExpirationRequired(), lib.WithIssuedAt())
	if err != nil || token == nil || !token.Valid {
		return nil, ErrInvalid
	}
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil || id <= 0 || c.ID == "" || c.IssuedAt == nil || c.Email == "" || c.Role == "" || c.Kind != kind {
		return nil, ErrInvalid
	}
	return c, nil
}
func (h *HS256) Rotate(raw string) (Pair, error) {
	c, err := h.Parse(raw, "refresh")
	if err != nil {
		return Pair{}, ErrInvalid
	}
	// Проверка и отзыв атомарны: два одновременных запроса не используют refresh дважды.
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	for id, exp := range h.revoked {
		if !now.Before(exp) {
			delete(h.revoked, id)
		}
	}
	if !now.Before(c.ExpiresAt.Time) {
		return Pair{}, ErrInvalid
	}
	if _, ok := h.revoked[c.ID]; ok {
		return Pair{}, ErrInvalid
	}
	id, _ := strconv.ParseInt(c.Subject, 10, 64)
	pair, err := h.Issue(id, c.Email, c.Role)
	if err != nil {
		return Pair{}, err
	}
	h.revoked[c.ID] = c.ExpiresAt.Time
	return pair, nil
}

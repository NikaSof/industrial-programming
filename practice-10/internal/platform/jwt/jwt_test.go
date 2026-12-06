package jwt

import (
	lib "github.com/golang-jwt/jwt/v5"
	"strings"
	"testing"
	"time"
)

func TestValidation(t *testing.T) {
	secret := []byte(strings.Repeat("x", 32))
	h := NewHS256(secret, 15*time.Minute)
	p, err := h.Issue(1, "admin@example.com", "admin")
	if err != nil {
		t.Fatal(err)
	}
	a, err := h.Parse(p.Access, "access")
	if err != nil {
		t.Fatal(err)
	}
	r, err := h.Parse(p.Refresh, "refresh")
	if err != nil {
		t.Fatal(err)
	}
	if a.ExpiresAt.Sub(a.IssuedAt.Time) != 15*time.Minute || r.ExpiresAt.Sub(r.IssuedAt.Time) != 7*24*time.Hour {
		t.Fatal("wrong TTL")
	}
	cases := []string{"expired", "no-exp", "issuer", "audience", "kind", "signature", "algorithm"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			c := *a
			method := lib.SigningMethodHS256
			key := secret
			switch name {
			case "expired":
				c.ExpiresAt = lib.NewNumericDate(time.Now().Add(-time.Minute))
			case "no-exp":
				c.ExpiresAt = nil
			case "issuer":
				c.Issuer = "other"
			case "audience":
				c.Audience = lib.ClaimStrings{"other"}
			case "kind":
				c.Kind = "refresh"
			case "signature":
				key = []byte(strings.Repeat("z", 32))
			case "algorithm":
				method = lib.SigningMethodHS384
			}
			raw, err := lib.NewWithClaims(method, c).SignedString(key)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.Parse(raw, "access"); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}

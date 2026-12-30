package kit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Person is who sends a request.
type Person struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Photo string `json:"photo"`
	Host  bool   `json:"host"`
}

type whoKey struct{}

func As(ctx context.Context, p Person) context.Context { return context.WithValue(ctx, whoKey{}, p) }
func Who(ctx context.Context) Person                   { p, _ := ctx.Value(whoKey{}).(Person); return p }

// ---- The pass in the cookie of the browser: signed, so nobody can write their own ----

const passDays = 14

func SignPass(secret string, p Person) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": p.ID, "name": p.Name, "photo": p.Photo, "host": p.Host, "iat": now.Unix(), "exp": now.AddDate(0, 0, passDays).Unix()}).SignedString([]byte(secret))
}

func ReadPass(secret, text string) (Person, error) {
	c := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(text, c, func(*jwt.Token) (any, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired()); err != nil {
		return Person{}, err
	}
	s := func(k string) string { v, _ := c[k].(string); return v }
	host, _ := c["host"].(bool)
	if s("sub") == "" {
		return Person{}, errors.New("a pass without a person")
	}
	return Person{ID: s("sub"), Name: s("name"), Photo: s("photo"), Host: host}, nil
}

// ---- The note the gateway gives a service, so the service knows who asks ----

const NoteHeader = "X-Latchkey-Person"

func WriteNote(secret string, p Person) string {
	raw, _ := json.Marshal(p)
	body := base64.RawURLEncoding.EncodeToString(raw)
	return body + "." + seal(secret, body)
}

func readNote(secret, note string) (Person, bool) {
	var p Person
	for i := range note {
		if note[i] != '.' {
			continue
		}
		if !hmac.Equal([]byte(note[i+1:]), []byte(seal(secret, note[:i]))) {
			return p, false
		}
		raw, err := base64.RawURLEncoding.DecodeString(note[:i])
		return p, err == nil && json.Unmarshal(raw, &p) == nil
	}
	return p, false
}

func seal(secret, body string) string {
	m := hmac.New(sha256.New, []byte("note:"+secret))
	m.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

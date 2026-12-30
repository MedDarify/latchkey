package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"latchkey/internal/contract"
	"latchkey/internal/kit"
)

// echo is a service that says who asked.
func echo(t *testing.T) string {
	e := http.NewServeMux()
	e.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ready") })
	e.HandleFunc("/api/session", func(w http.ResponseWriter, r *http.Request) {
		pass, _ := kit.SignPass("s", kit.Person{ID: "per_1", Name: "Sara"})
		_ = json.NewEncoder(w).Encode(map[string]any{"pass": pass, "me": contract.Me{Email: "sara@latchkey.test"}})
	})
	e.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"note": r.Header.Get(kit.NoteHeader), "cookie": r.Header.Get("Cookie"), "pass": r.Header.Get("X-Pass")})
	})
	s := httptest.NewServer(e)
	t.Cleanup(s.Close)
	return s.URL
}

func open(t *testing.T, rate int) *httptest.Server {
	where, at := map[string]string{}, echo(t)
	for _, n := range Names {
		where[n] = at
	}
	h, err := New(Config{Secret: "s", Where: where, Rate: rate}).Handler(func(context.Context) error { return nil })
	require.NoError(t, err)
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s
}

func do(t *testing.T, method, url, body string, headers ...string) (*http.Response, string) {
	r, err := http.NewRequest(method, url, strings.NewReader(body))
	require.NoError(t, err)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultClient.Do(r)
	require.NoError(t, err)
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return res, string(raw)
}

func TestSignIn(t *testing.T) {
	s := open(t, 0)
	res, body := do(t, "POST", s.URL+"/api/session", `{}`)
	assert.Equal(t, 200, res.StatusCode)
	assert.NotContains(t, body, "pass", "the page never sees the pass")
	require.Len(t, res.Cookies(), 1)
	c := res.Cookies()[0]
	assert.True(t, c.HttpOnly)

	_, body = do(t, "GET", s.URL+"/api/trips", "", "Cookie", "latchkey="+c.Value)
	assert.NotContains(t, body, c.Value, "the services do not get the cookie")
	assert.Contains(t, body, `"note":"ey`)

	res, _ = do(t, "GET", s.URL+"/api/trips", "")
	assert.Equal(t, 401, res.StatusCode)
	res, _ = do(t, "GET", s.URL+"/api/trips", "", "Cookie", "latchkey="+c.Value+"x")
	assert.Equal(t, 401, res.StatusCode, "a false pass")
	res, _ = do(t, "GET", s.URL+"/api/host/trips", "", "Cookie", "latchkey="+c.Value)
	assert.Equal(t, 403, res.StatusCode, "Sara is not a host")
}

func TestOtherWebsites(t *testing.T) {
	s := open(t, 0)
	res, _ := do(t, "POST", s.URL+"/api/session", `{}`, "Sec-Fetch-Site", "cross-site")
	assert.Equal(t, 403, res.StatusCode)
	res, _ = do(t, "POST", s.URL+"/api/session", `{}`, "Origin", "https://example.com")
	assert.Equal(t, 403, res.StatusCode)
	_, body := do(t, "GET", s.URL+"/api/towns", "", "X-Pass", "1", kit.NoteHeader, "false.note")
	assert.NotContains(t, body, "false.note", "a visitor cannot write a note")
	assert.Contains(t, body, `"pass":""`)
}

func TestLimit(t *testing.T) {
	l, now := newLimiter(10), time.Now()
	for range 40 {
		assert.True(t, l.take("a", 1, now))
	}
	assert.False(t, l.take("a", 1, now), "the bucket is empty")
	assert.True(t, l.take("b", 1, now), "somebody else")
	assert.True(t, l.take("a", 1, now.Add(time.Second)), "it fills up again")

	s := open(t, 10)
	last := 0
	for range 14 {
		res, _ := do(t, "POST", s.URL+"/api/session", `{}`)
		last = res.StatusCode
	}
	assert.Equal(t, 429, last, "guessing passwords is slow")
}

func TestHealth(t *testing.T) {
	_, body := do(t, "GET", open(t, 0).URL+"/api/health", "")
	var h Health
	require.NoError(t, json.Unmarshal([]byte(body), &h))
	assert.Len(t, h.Services, 6)
	assert.True(t, h.Services[0].Up)
}

func TestNews(t *testing.T) {
	raw, _ := json.Marshal(contract.Trip{ID: "trp_1", GuestID: "per_g", HostID: "per_h"})
	n, to := news(kit.Event{Name: contract.TripHeld, Body: raw})
	assert.Equal(t, []string{"per_g", "per_h"}, to, "only the two people of a trip hear about it")
	assert.Equal(t, "trp_1", n.ID)
	_, to = news(kit.Event{Name: contract.SearchMade})
	assert.Empty(t, to)
}

func TestSpec(t *testing.T) {
	s := spec()
	paths := s["paths"].(object)
	assert.Contains(t, paths, "/api/trips/{id}/cancel")
	assert.Contains(t, paths["/api/session"], "delete")
	all := s["components"].(object)["schemas"].(object)
	for _, n := range []string{"Trip", "TripPage", "Offer", "Start", "PostStart", "Bill"} {
		assert.Contains(t, all, n)
	}
	assert.Contains(t, all["TripPage"].(object)["properties"], "code", "the fields of the trip inside")
	for _, r := range described() {
		assert.NotEmpty(t, r.Text)
		assert.NotEmpty(t, r.Tag)
	}
}

func TestTypes(t *testing.T) {
	assert.Contains(t, Types(), `export type TripState = "ASKED" | "HELD"`)
	old, err := os.ReadFile("../../../frontend/src/lib/types.ts")
	if err != nil {
		t.Skip("the web app is not here")
	}
	assert.Equal(t, string(old), Types(), "run: go run ./cmd/types ../frontend/src/lib/types.ts")
}

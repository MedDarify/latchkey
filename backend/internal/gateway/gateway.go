package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"reflect"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"latchkey/internal/kit"
	"latchkey/internal/people"
)

type Config struct {
	Secret  string            // signs the cookie and the note for the services
	Secure  bool              // cookies only over HTTPS
	Where   map[string]string // name of a service to its address
	Traces  string            // link for the health page
	Version string            // of the image that runs
	Rate    int               // requests a second for one visitor; 0 means no limit
}

type Gateway struct {
	conf  Config
	live  *hub
	limit *limiter
	ask   http.Client
}

const (
	cookie  = "latchkey"
	biggest = 8 << 20 // a photo of 5 MB in base64
)

func New(conf Config) *Gateway {
	return &Gateway{conf: conf, live: newHub(), limit: newLimiter(conf.Rate), ask: http.Client{Timeout: 2 * time.Second}}
}

func (w *Gateway) Handler(ready func(context.Context) error) (http.Handler, error) {
	e := kit.Engine("gateway", ready)
	api := e.Group("/api", headers, w.limit.check, sameSite)
	for name, routes := range table() {
		proxy, err := w.proxy(name)
		if err != nil {
			return nil, err
		}
		for _, r := range routes {
			api.Handle(r.Method, r.Path, func(g *gin.Context) {
				p := w.who(g)
				if err := kit.Allowed(r.Right, p); err != nil {
					kit.Fail(g, err)
					return
				}
				g.Request.Header.Set(kit.NoteHeader, kit.WriteNote(w.conf.Secret, p))
				g.Request.Header.Del("Cookie")
				if r.Out == reflect.TypeFor[people.Pass]() {
					g.Request.Header.Set("X-Pass", "1")
				}
				proxy.ServeHTTP(g.Writer, g.Request)
			})
		}
	}
	api.DELETE("/session", func(g *gin.Context) {
		http.SetCookie(g.Writer, w.cookie("", -1))
		g.JSON(http.StatusOK, kit.OK)
	})
	api.GET("/live", func(g *gin.Context) { w.live.stream(g, w.who(g).ID) })
	api.GET("/health", w.health)
	docs(api)
	e.NoRoute(func(g *gin.Context) { kit.Fail(g, kit.Missing("This address")) })
	return e, nil
}

func (w *Gateway) who(g *gin.Context) kit.Person {
	text, err := g.Cookie(cookie)
	if err != nil {
		return kit.Person{}
	}
	p, _ := kit.ReadPass(w.conf.Secret, text) // an old or a false pass is the same as none
	return p
}

func (w *Gateway) cookie(value string, age int) *http.Cookie {
	return &http.Cookie{Name: cookie, Value: value, Path: "/", MaxAge: age, HttpOnly: true, Secure: w.conf.Secure, SameSite: http.SameSiteLaxMode}
}

func (w *Gateway) proxy(name string) (http.Handler, error) {
	to, err := url.Parse(w.conf.Where[name])
	if err != nil || to.Host == "" {
		return nil, fmt.Errorf("no address for the service %q", name)
	}
	return &httputil.ReverseProxy{
		Transport: otelhttp.NewTransport(&http.Transport{MaxIdleConnsPerHost: 64, IdleConnTimeout: 60 * time.Second, ResponseHeaderTimeout: 15 * time.Second}),
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(to)
			p.SetXForwarded()
		},
		ModifyResponse: func(r *http.Response) error {
			if r.Request.Header.Get("X-Pass") == "" || r.StatusCode != http.StatusOK {
				return nil
			}
			return w.keep(r)
		},
		ErrorHandler: func(rw http.ResponseWriter, r *http.Request, err error) {
			if !errors.Is(err, context.Canceled) {
				slog.Error("a service does not answer", "service", name, "error", err)
			}
			rw.Header().Set("Content-Type", "application/json")
			rw.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(rw).Encode(kit.Fault{Message: "This part of Latchkey is resting for a moment. Please try again."})
		},
	}, nil
}

// keep moves the pass from the answer into a cookie that no script can read.
func (w *Gateway) keep(r *http.Response) error {
	var p people.Pass
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&p); err != nil {
		return err
	}
	_ = r.Body.Close()
	raw, err := json.Marshal(p.Me)
	if err != nil {
		return err
	}
	r.Header.Add("Set-Cookie", w.cookie(p.Pass, 14*24*3600).String())
	r.Header.Set("Content-Length", fmt.Sprint(len(raw)))
	r.ContentLength, r.Body = int64(len(raw)), io.NopCloser(bytes.NewReader(raw))
	return nil
}

func headers(g *gin.Context) {
	h := g.Writer.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	if g.FullPath() != "/api/photos/:id" {
		h.Set("Cache-Control", "no-store")
	}
	g.Request.Header.Del("X-Pass") // only this gateway may set it
	g.Request.Body = http.MaxBytesReader(g.Writer, g.Request.Body, biggest)
}

// sameSite turns down changes that another website sends with somebody's cookie.
func sameSite(g *gin.Context) {
	if g.Request.Method == http.MethodGet || g.Request.Method == http.MethodHead {
		return
	}
	other := kit.Denied("This request came from another website.")
	if site := g.GetHeader("Sec-Fetch-Site"); site != "" {
		if site != "same-origin" && site != "none" {
			kit.Fail(g, other)
		}
		return
	}
	origin := g.GetHeader("Origin")
	if origin == "" {
		return // not a browser
	}
	if u, err := url.Parse(origin); err != nil || u.Host != g.Request.Host && u.Host != g.GetHeader("X-Forwarded-Host") {
		kit.Fail(g, other)
	}
}

func (w *Gateway) health(g *gin.Context) {
	out := Health{Version: w.conf.Version, Services: make([]ServiceHealth, len(Names)), Traces: w.conf.Traces}
	var wait sync.WaitGroup
	for i, name := range Names {
		wait.Go(func() {
			at := time.Now()
			up := false
			if r, err := w.ask.Get(w.conf.Where[name] + "/readyz"); err == nil {
				up = r.StatusCode == http.StatusOK
				_ = r.Body.Close()
			}
			out.Services[i] = ServiceHealth{Name: name, Up: up, Ms: int(time.Since(at).Milliseconds())}
		})
	}
	wait.Wait()
	g.JSON(http.StatusOK, out)
}

// ---- Not too fast ----

// limiter gives every visitor a bucket that fills up again with time.
type limiter struct {
	rate, size float64
	mu         sync.Mutex
	open       map[string]*bucket
}
type bucket struct {
	left float64
	at   time.Time
}

func newLimiter(rate int) *limiter {
	return &limiter{rate: float64(rate), size: float64(rate * 4), open: map[string]*bucket{}}
}

func (l *limiter) take(who string, cost float64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.open) > 20000 {
		clear(l.open)
	}
	b := l.open[who]
	if b == nil {
		b = &bucket{left: l.size, at: now}
		l.open[who] = b
	}
	b.left, b.at = min(l.size, b.left+now.Sub(b.at).Seconds()*l.rate), now
	if b.left < cost {
		return false
	}
	b.left -= cost
	return true
}

func (l *limiter) check(g *gin.Context) {
	if l.rate <= 0 {
		return
	}
	cost := 1.
	switch p := g.FullPath(); {
	case g.Request.Method != http.MethodPost:
	case p == "/api/session", p == "/api/people", p == "/api/pay/:token":
		cost = l.size / 12 // guessing passwords or cards has to be slow
	}
	if !l.take(g.ClientIP(), cost, time.Now()) {
		g.Header("Retry-After", "2")
		kit.Fail(g, &kit.Fault{Code: http.StatusTooManyRequests, Message: "That was a bit fast. Please wait a moment."})
	}
}

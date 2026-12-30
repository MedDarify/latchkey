package kit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

var took = promauto.NewHistogramVec(prometheus.HistogramOpts{Name: "latchkey_http_seconds", Help: "How long requests take.", Buckets: []float64{.002, .005, .01, .025, .05, .1, .25, .5, 1, 2.5}}, []string{"method", "path", "code"})

// Engine is the Gin server every service uses: crash guard, traces, numbers, and two health checks.
// /healthz says that the process lives, /readyz that it can work.
func Engine(service string, ready func(context.Context) error) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	e := gin.New()
	_ = e.SetTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"})
	e.Use(gin.CustomRecovery(func(g *gin.Context, v any) {
		slog.Error("a request crashed", "path", g.Request.URL.Path, "error", fmt.Sprint(v), "stack", string(debug.Stack()))
		Fail(g, errors.New("crash"))
	}), func(g *gin.Context) {
		at := time.Now()
		g.Next()
		if p := g.FullPath(); p != "" && p != "/healthz" && p != "/readyz" && p != "/metrics" && p != "/api/live" {
			took.WithLabelValues(g.Request.Method, p, fmt.Sprint(g.Writer.Status())).Observe(time.Since(at).Seconds())
		}
	}, otelgin.Middleware(service, otelgin.WithFilter(func(r *http.Request) bool {
		return r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && r.URL.Path != "/metrics" && r.URL.Path != "/api/live"
	})))
	e.GET("/healthz", func(g *gin.Context) { g.String(http.StatusOK, "ok") })
	e.GET("/readyz", func(g *gin.Context) {
		ctx, stop := context.WithTimeout(g.Request.Context(), 2*time.Second)
		defer stop()
		if err := ready(ctx); err != nil {
			g.String(http.StatusServiceUnavailable, err.Error())
			return
		}
		g.String(http.StatusOK, "ready")
	})
	e.GET("/metrics", gin.WrapH(promhttp.Handler()))
	return e
}

// Serve puts the routes of one service behind the note of the gateway.
func Serve(e *gin.Engine, secret string, routes []Route) {
	for _, r := range routes {
		e.Handle(r.Method, "/api"+r.Path, func(g *gin.Context) {
			p, ok := readNote(secret, g.GetHeader(NoteHeader))
			if !ok {
				Fail(g, &Fault{Code: http.StatusUnauthorized, Message: "Only the gateway may ask here."})
				return
			}
			if err := Allowed(r.Right, p); err != nil {
				Fail(g, err)
				return
			}
			g.Request = g.Request.WithContext(As(g.Request.Context(), p))
			g.Next()
		}, r.Run)
	}
}

func Allowed(r Right, p Person) error {
	switch {
	case r == Public:
		return nil
	case p.ID == "":
		return &Fault{Code: http.StatusUnauthorized, Message: "Please sign in first."}
	case r == Host && !p.Host:
		return Denied("This part is for hosts.")
	}
	return nil
}

// Run answers requests until the context ends, then lets open ones finish.
func Run(ctx context.Context, port string, h http.Handler) error {
	s := &http.Server{Addr: ":" + port, Handler: h, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	fault := make(chan error, 1)
	go func() { fault <- s.ListenAndServe() }()
	slog.Info("ready", "port", port)
	select {
	case err := <-fault:
		return err
	case <-ctx.Done():
	}
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
	defer stop()
	_ = s.Shutdown(ctx)
	return nil
}

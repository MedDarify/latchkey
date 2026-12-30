// Command latchkey runs one service. SERVICE says which one:
// people, homes, trips, money, post, demand or gateway.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"latchkey/internal/gateway"
	"latchkey/internal/kit"
	"latchkey/internal/start"
)

func main() {
	port := kit.Env("PORT", "5100")
	if len(os.Args) > 1 && os.Args[1] == "check" {
		os.Exit(check(port))
	}
	name := kit.Must("SERVICE")
	kit.Logs(name)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, name, port); err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, name, port string) error {
	defer kit.Traces(ctx, name)()
	c := start.Config{
		Service: name, Brokers: kit.Must("KAFKA_BROKERS"), Space: kit.Env("KAFKA_SPACE", "latchkey"), Secret: kit.Must("SECRET"),
		Sample: kit.Env("SAMPLE", "false") == "true", Clock: time.Duration(kit.Number("CLOCK_SECONDS", 20)) * time.Second,
	}
	if name == "gateway" {
		where := map[string]string{}
		for _, n := range gateway.Names {
			where[n] = kit.Env(strings.ToUpper(n)+"_URL", "http://"+n+":5100")
		}
		c.Gateway = gateway.Config{Secret: c.Secret, Secure: kit.Env("COOKIE_SECURE", "false") == "true", Where: where, Traces: kit.Env("TRACES_URL", ""), Rate: kit.Number("RATE", 40), Version: kit.Env("VERSION", "dev")}
	} else {
		c.Database = kit.Env("DATABASE_URL", "")
		if c.Database == "" {
			// One server, one database for each service: DATABASE_BASE ends where the name of the service goes.
			c.Database = kit.Must("DATABASE_BASE") + name
		}
		if c.Sample && name == "people" {
			c.Password = kit.Must("SAMPLE_PASSWORD")
		}
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	h, wait, err := start.Handler(ctx, c)
	if err != nil {
		return err
	}
	err = kit.Run(ctx, port, h)
	stop()
	wait()
	return err
}

// check is what Docker runs to see if this service is well.
func check(port string) int {
	c := http.Client{Timeout: 2 * time.Second}
	r, err := c.Get("http://127.0.0.1:" + port + "/readyz")
	if err != nil {
		return 1
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

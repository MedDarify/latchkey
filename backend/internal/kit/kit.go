// Package kit is the ground every service stands on: settings, logs, traces,
// the database, Kafka, and the HTTP side.
package kit

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

func Env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Must(key string) string {
	v := os.Getenv(key)
	if v == "" {
		slog.Error("a setting is missing", "name", key)
		os.Exit(1)
	}
	return v
}

func Number(key string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return fallback
}

func Logs(service string) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.String("time", a.Value.Time().UTC().Format("2006-01-02T15:04:05.000Z"))
		}
		return a
	}})).With("service", service))
}

// Traces sends what every request did to Jaeger. Without an address it stays quiet.
func Traces(ctx context.Context, service string) func() {
	otel.SetTextMapPropagator(propagation.TraceContext{})
	url := os.Getenv("OTLP_ENDPOINT")
	if url == "" {
		return func() {}
	}
	exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(url+"/v1/traces"))
	if err != nil {
		slog.Warn("no traces", "error", err)
		return func() {}
	}
	p := trace.NewTracerProvider(trace.WithBatcher(exporter), trace.WithResource(resource.NewSchemaless(semconv.ServiceName(service))))
	otel.SetTracerProvider(p)
	return func() {
		ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		_ = p.Shutdown(ctx)
	}
}

// Sleep waits, or stops early when the service stops.
func Sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

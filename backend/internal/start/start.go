// Package start puts one service together and runs it.
package start

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"latchkey/internal/demand"
	"latchkey/internal/gateway"
	"latchkey/internal/homes"
	"latchkey/internal/kit"
	"latchkey/internal/money"
	"latchkey/internal/people"
	"latchkey/internal/post"
	"latchkey/internal/trips"
)

type Config struct {
	Service  string
	Brokers  string
	Space    string // the first word of every Kafka topic
	Database string
	Secret   string
	Sample   bool   // fill an empty database with a made-up world
	Password string // of the made-up people
	Clock    time.Duration
	Gateway  gateway.Config
}

type service interface {
	Routes() []kit.Route
	Listen(context.Context) error
}

type part struct {
	service
	seed func(context.Context) error
	tick func(context.Context) error
}

var migrations = map[string]func() fs.FS{"people": people.SQL, "homes": homes.SQL, "trips": trips.SQL, "money": money.SQL, "post": post.SQL, "demand": demand.SQL}

func build(c Config, db *pgxpool.Pool, bus *kit.Bus) part {
	switch c.Service {
	case "people":
		s := people.New(db, bus, c.Secret)
		return part{s, func(ctx context.Context) error { return s.Seed(ctx, c.Password) }, nil}
	case "homes":
		s := homes.New(db, bus)
		return part{s, s.Seed, nil}
	case "trips":
		s := trips.New(db, bus, c.Secret)
		return part{s, s.Seed, s.Tick}
	case "money":
		s := money.New(db, bus)
		return part{s, s.Seed, s.Tick}
	case "post":
		s := post.New(db, bus)
		return part{s, s.Seed, nil}
	}
	s := demand.New(db, bus)
	return part{s, s.Seed, s.Tick}
}

// Handler makes one service ready and gives back its HTTP side. Its background work ends with the context,
// and "wait" returns when it has ended.
func Handler(ctx context.Context, c Config) (h http.Handler, wait func(), err error) {
	bus, err := kit.NewBus(ctx, c.Brokers, c.Space, c.Service)
	if err != nil {
		return nil, nil, err
	}
	context.AfterFunc(ctx, bus.Close)
	if c.Service == "gateway" {
		w := gateway.New(c.Gateway)
		if err := bus.Tail(ctx, w.Hear); err != nil {
			return nil, nil, err
		}
		h, err := w.Handler(func(context.Context) error { return nil })
		return h, bus.Wait, err
	}
	sql := migrations[c.Service]
	if sql == nil {
		return nil, nil, fmt.Errorf("there is no service called %q", c.Service)
	}
	db, err := kit.Open(ctx, c.Database, sql())
	if err != nil {
		return nil, nil, fmt.Errorf("the database does not answer: %w", err)
	}
	s := build(c, db, bus)
	if c.Sample {
		// Two copies may start together; only one fills the tables.
		if err := kit.Alone(ctx, db, "seed", s.seed); err != nil {
			return nil, nil, fmt.Errorf("could not write the sample: %w", err)
		}
	}
	if err := s.Listen(ctx); err != nil {
		return nil, nil, err
	}
	go bus.Relay(ctx, db)
	if s.tick != nil {
		go kit.Clock(ctx, db, c.Service, c.Clock, s.tick)
	}
	e := kit.Engine(c.Service, func(ctx context.Context) error {
		if !bus.Ready() {
			return fmt.Errorf("waiting for Kafka")
		}
		return db.Ping(ctx)
	})
	kit.Serve(e, c.Secret, s.Routes())
	return e, bus.Wait, nil
}

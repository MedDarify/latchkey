package kit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// Event is one thing that happened. Key says what it is about: events with the
// same key stay in order, because Kafka puts them in the same partition.
type Event struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Key  string          `json:"key"`
	At   time.Time       `json:"at"`
	Body json.RawMessage `json:"body"`
}

func Read[T any](e Event) (T, error) {
	var v T
	err := json.Unmarshal(e.Body, &v)
	return v, err
}

// Topics: one for each service that speaks. The first word of an event says who owns it.
var owner = map[string]string{
	"person": "people",
	"home":   "homes", "search": "homes", "review": "homes",
	"trip": "trips", "nights": "trips", "place": "trips", "door": "trips",
	"bill": "money", "share": "money", "payout": "money",
	"message": "post", "notice": "post",
	"advice": "demand",
}

const (
	partitions = 3
	tries      = 5 // how often an event is tried before it goes to the dead topic
	dead       = "dead"
)

// Bus is the line to Kafka of one service.
type Bus struct {
	brokers []string
	space   string // the first word of every topic; tests use their own
	service string
	out     *kgo.Client
	tracer  trace.Tracer
	hear    map[string]func(context.Context, Event) error
	alive   atomic.Bool
	poke    chan struct{}
	readers sync.WaitGroup
}

func NewBus(ctx context.Context, brokers, space, service string) (*Bus, error) {
	b := &Bus{brokers: strings.Split(brokers, ","), space: space, service: service, tracer: otel.Tracer("latchkey/bus"), hear: map[string]func(context.Context, Event) error{}, poke: make(chan struct{}, 1)}
	out, err := kgo.NewClient(kgo.SeedBrokers(b.brokers...), kgo.ClientID("latchkey-"+service), kgo.ProducerLinger(2*time.Millisecond), kgo.RecordDeliveryTimeout(20*time.Second))
	if err != nil {
		return nil, err
	}
	b.out = out
	for i := 0; ; i++ {
		if err = b.topics(ctx); err == nil {
			b.alive.Store(true)
			return b, nil
		}
		if i == 40 || !Sleep(ctx, time.Second) {
			return nil, fmt.Errorf("kafka does not answer: %w", err)
		}
	}
}

func (b *Bus) Close() { b.out.Close() }

// Wait returns when this service has said goodbye to Kafka. Without the goodbye, Kafka keeps its share of the events
// for a while, and nobody reads them.
func (b *Bus) Wait() { b.readers.Wait() }

func (b *Bus) Ready() bool           { return b.alive.Load() }
func (b *Bus) topic(s string) string { return b.space + "." + s }

// topics makes the topics that are missing. Kafka itself makes none, so a typing mistake shows at once.
func (b *Bus) topics(ctx context.Context) error {
	ctx, stop := context.WithTimeout(ctx, 8*time.Second)
	defer stop()
	names := map[string]bool{b.topic(dead): true}
	for _, t := range owner {
		names[b.topic(t)] = true
	}
	list := make([]string, 0, len(names))
	for n := range names {
		list = append(list, n)
	}
	res, err := kadm.NewClient(b.out).CreateTopics(ctx, partitions, -1, nil, list...)
	if err != nil {
		return err
	}
	for _, r := range res {
		if r.Err != nil && !errors.Is(r.Err, kerr.TopicAlreadyExists) {
			return r.Err
		}
	}
	return nil
}

func (b *Bus) record(name, key string, value []byte, way string) *kgo.Record {
	word, _, _ := strings.Cut(name, ".")
	t, ok := owner[word]
	if !ok {
		panic("nobody owns the event " + name)
	}
	return &kgo.Record{Topic: b.topic(t), Key: []byte(key), Value: value, Headers: []kgo.RecordHeader{{Key: "name", Value: []byte(name)}, {Key: "traceparent", Value: []byte(way)}}}
}

func wayOf(ctx context.Context) string {
	c := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, c)
	return c["traceparent"]
}

// Tell sends an event straight away, without the outbox. For things that may get lost: somebody looked at a home.
func (b *Bus) Tell(ctx context.Context, name, key string, body any) {
	raw, err := json.Marshal(body)
	if err != nil {
		return
	}
	value, _ := json.Marshal(Event{ID: ID("evt"), Name: name, Key: key, At: time.Now().UTC(), Body: raw})
	b.out.TryProduce(context.WithoutCancel(ctx), b.record(name, key, value, wayOf(ctx)), nil)
}

// Emit writes an event into the outbox. Call it with the transaction that makes the change.
func (b *Bus) Emit(ctx context.Context, tx pgx.Tx, name, key string, body any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO outbox (id, name, key, trace, body) VALUES ($1, $2, $3, $4, $5)`, ID("evt"), name, key, wayOf(ctx), json.RawMessage(raw)); err != nil {
		return err
	}
	select {
	case b.poke <- struct{}{}:
	default:
	}
	return nil
}

// Relay sends what waits in the outbox, in order. A row is deleted once Kafka has it.
func (b *Bus) Relay(ctx context.Context, pool *pgxpool.Pool) {
	clean := time.Now()
	for ctx.Err() == nil {
		n, err := b.relay(ctx, pool)
		if err != nil && ctx.Err() == nil {
			slog.Warn("events are waiting", "error", err)
			b.alive.Store(false)
			Sleep(ctx, time.Second)
			continue
		}
		b.alive.Store(true)
		if n > 0 {
			continue
		}
		if time.Since(clean) > time.Hour {
			clean = time.Now()
			_, _ = pool.Exec(ctx, `DELETE FROM seen WHERE at < now() - interval '8 days'`)
		}
		select {
		case <-ctx.Done():
		case <-b.poke: // the change commits a moment after Emit; the next round finds what this one misses
			Sleep(ctx, 4*time.Millisecond)
		case <-time.After(400 * time.Millisecond):
		}
	}
}

func (b *Bus) relay(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	sent := 0
	err := Tx(ctx, pool, func(tx pgx.Tx) error {
		// Only one copy of a service sends at a time, otherwise the order could change.
		if mine, err := Value[bool](ctx, tx, `SELECT pg_try_advisory_xact_lock(hashtext('outbox'))`); err != nil || !mine {
			return err
		}
		type row struct {
			Seq      int64
			ID, Name string
			Key      string
			At       time.Time
			Trace    string
			Body     json.RawMessage
		}
		rows, err := All[row](ctx, tx, `SELECT * FROM outbox ORDER BY seq LIMIT 200`)
		if err != nil || len(rows) == 0 {
			return err
		}
		records := make([]*kgo.Record, len(rows))
		for i, r := range rows {
			value, err := json.Marshal(Event{ID: r.ID, Name: r.Name, Key: r.Key, At: r.At, Body: r.Body})
			if err != nil {
				return err
			}
			records[i] = b.record(r.Name, r.Key, value, r.Trace)
		}
		if err := b.out.ProduceSync(ctx, records...).FirstErr(); err != nil {
			return err
		}
		sent = len(rows)
		_, err = tx.Exec(ctx, `DELETE FROM outbox WHERE seq <= $1`, rows[len(rows)-1].Seq)
		return err
	})
	return sent, err
}

// On says what to do when something happens. Call it before Listen.
func On[T any](b *Bus, name string, f func(context.Context, Event, T) error) {
	b.hear[name] = func(ctx context.Context, e Event) error {
		v, err := Read[T](e)
		if err != nil {
			return err
		}
		return f(ctx, e, v)
	}
}

// Listen reads events as a group: every copy of a service gets a part of them.
func (b *Bus) Listen(ctx context.Context) error {
	want := map[string]bool{}
	for name := range b.hear {
		word, _, _ := strings.Cut(name, ".")
		want[b.topic(owner[word])] = true
	}
	if len(want) == 0 {
		return nil
	}
	topics := make([]string, 0, len(want))
	for t := range want {
		topics = append(topics, t)
	}
	in, err := kgo.NewClient(kgo.SeedBrokers(b.brokers...), kgo.ClientID("latchkey-"+b.service), kgo.ConsumerGroup(b.topic(b.service)), kgo.ConsumeTopics(topics...),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), kgo.AutoCommitMarks(), kgo.AutoCommitInterval(time.Second), kgo.BlockRebalanceOnPoll(),
		kgo.FetchMaxWait(500*time.Millisecond), kgo.SessionTimeout(15*time.Second)) // how long Kafka waits for one that crashed
	if err != nil {
		return err
	}
	b.readers.Go(func() {
		defer in.CloseAllowingRebalance()
		for ctx.Err() == nil {
			got := in.PollRecords(ctx, 200)
			if got.IsClientClosed() {
				return
			}
			got.EachError(func(t string, _ int32, err error) {
				if ctx.Err() == nil && !errors.Is(err, context.DeadlineExceeded) {
					slog.Warn("cannot read from Kafka", "topic", t, "error", err)
				}
			})
			// Each partition on its own, so one slow home does not hold up the others.
			var wait sync.WaitGroup
			got.EachPartition(func(p kgo.FetchTopicPartition) {
				wait.Go(func() {
					for _, r := range p.Records {
						if !b.handle(ctx, r) {
							return // the service stops; the next start reads this one again
						}
						in.MarkCommitRecords(r)
					}
				})
			})
			wait.Wait()
			in.AllowRebalance()
		}
		ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = in.CommitMarkedOffsets(ctx)
	})
	return nil
}

func header(r *kgo.Record, key string) string {
	for _, h := range r.Headers {
		if h.Key == key {
			return string(h.Value)
		}
	}
	return ""
}

func (b *Bus) handle(ctx context.Context, r *kgo.Record) bool {
	f := b.hear[header(r, "name")]
	if f == nil {
		return true
	}
	var e Event
	if err := json.Unmarshal(r.Value, &e); err != nil {
		b.bury(ctx, r, err)
		return true
	}
	ctx = propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": header(r, "traceparent")})
	ctx, span := b.tracer.Start(ctx, "hears "+e.Name, trace.WithSpanKind(trace.SpanKindConsumer), trace.WithAttributes(attribute.String("event.key", e.Key), attribute.Int("kafka.partition", int(r.Partition))))
	defer span.End()
	wait := 200 * time.Millisecond
	for try := 1; ; try++ {
		err := safely(func() error { return f(ctx, e) })
		if err == nil {
			return true
		}
		if ctx.Err() != nil {
			return false
		}
		span.RecordError(err)
		if try == tries {
			slog.Error("an event could not be handled", "name", e.Name, "id", e.ID, "error", err)
			b.bury(ctx, r, err)
			return true
		}
		if !Sleep(ctx, wait) {
			return false
		}
		wait *= 2
	}
}

func safely(f func() error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			slog.Error("a listener crashed", "error", fmt.Sprint(v), "stack", string(debug.Stack()))
			err = fmt.Errorf("crash: %v", v)
		}
	}()
	return f()
}

// bury puts an event that nobody can handle into the dead topic, so the rest can go on.
func (b *Bus) bury(ctx context.Context, r *kgo.Record, err error) {
	copied := &kgo.Record{Topic: b.topic(dead), Key: r.Key, Value: r.Value, Headers: append(r.Headers, kgo.RecordHeader{Key: "service", Value: []byte(b.service)}, kgo.RecordHeader{Key: "error", Value: []byte(err.Error())})}
	if err := b.out.ProduceSync(ctx, copied).FirstErr(); err != nil {
		slog.Error("the dead topic does not answer", "error", err)
	}
}

// Tail hears everything from now on, without a group: every copy of the gateway needs all news for its own browsers.
func (b *Bus) Tail(ctx context.Context, f func(Event)) error {
	names := map[string]bool{}
	for _, t := range owner {
		names[b.topic(t)] = true
	}
	topics := make([]string, 0, len(names))
	for t := range names {
		topics = append(topics, t)
	}
	in, err := kgo.NewClient(kgo.SeedBrokers(b.brokers...), kgo.ClientID("latchkey-live"), kgo.ConsumeTopics(topics...), kgo.ConsumeResetOffset(kgo.NewOffset().AtEnd()), kgo.FetchMaxWait(250*time.Millisecond))
	if err != nil {
		return err
	}
	go func() {
		defer in.Close()
		for ctx.Err() == nil {
			got := in.PollFetches(ctx)
			if got.IsClientClosed() {
				return
			}
			got.EachRecord(func(r *kgo.Record) {
				var e Event
				if json.Unmarshal(r.Value, &e) == nil {
					f(e)
				}
			})
		}
	}()
	return nil
}

// Once runs f in a transaction, and only the first time an event is seen.
func Once(ctx context.Context, pool *pgxpool.Pool, e Event, f func(pgx.Tx) error) error {
	return Tx(ctx, pool, func(tx pgx.Tx) error {
		done, err := tx.Exec(ctx, `INSERT INTO seen (id) VALUES ($1) ON CONFLICT DO NOTHING`, e.ID)
		if err != nil || done.RowsAffected() == 0 {
			return err
		}
		return f(tx)
	})
}

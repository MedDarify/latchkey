package kit

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Q is what a question to the database can go through: the pool, or an open transaction.
type Q interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Open connects to the database of one service and brings its tables up to date.
func Open(ctx context.Context, url string, migrations fs.FS) (*pgxpool.Pool, error) {
	conf, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	conf.MaxConns, conf.MinConns = 12, 1
	conf.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return nil, err
	}
	// In a cluster the database may start later than the service.
	for i := 0; ; i++ {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		if i == 40 || !Sleep(ctx, time.Second) {
			return nil, err
		}
	}
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	for _, set := range []struct {
		files fs.FS
		table string
	}{{shared(), "goose_shared"}, {migrations, "goose_db_version"}} {
		p, err := goose.NewProvider(goose.DialectPostgres, db, set.files, goose.WithTableName(set.table))
		if err != nil {
			return nil, err
		}
		done, err := p.Up(ctx)
		if err != nil {
			return nil, err
		}
		for _, m := range done {
			slog.Info("changed the database", "file", m.Source.Path)
		}
	}
	return pool, nil
}

// Tx runs f in one transaction: everything in it happens, or nothing. When two transactions wait for each other,
// Postgres stops one of them, and that one simply starts again.
func Tx(ctx context.Context, pool *pgxpool.Pool, f func(pgx.Tx) error) error {
	for try := 1; ; try++ {
		err := pgx.BeginFunc(ctx, pool, f)
		if pg := (*pgconn.PgError)(nil); try < 4 && errors.As(err, &pg) && pg.Code == "40P01" {
			continue
		}
		return err
	}
}

func All[T any](ctx context.Context, q Q, sql string, args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[T])
	if out == nil {
		out = []T{}
	}
	return out, err
}

// One reads one row. "what" names it in the message when it is not there.
func One[T any](ctx context.Context, q Q, what, sql string, args ...any) (T, error) {
	var none T
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return none, err
	}
	out, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[T])
	if errors.Is(err, pgx.ErrNoRows) {
		return none, Missing(what)
	}
	return out, err
}

// Value reads one column of one row, or the zero value when there is none.
func Value[T any](ctx context.Context, q Q, sql string, args ...any) (T, error) {
	var v T
	err := q.QueryRow(ctx, sql, args...).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return v, err
}

func Values[T any](ctx context.Context, q Q, sql string, args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[T])
	if out == nil {
		out = []T{}
	}
	return out, err
}

// ID makes a short name for a row, for example trp_7k2m9qx4hd. No letters that look alike.
func ID(kind string) string { return kind + "_" + Token(10) }

func Token(n int) string {
	const letters = "23456789abcdefghjkmnpqrstvwxyz"
	b := strings.Builder{}
	for range n {
		b.WriteByte(letters[rand.IntN(len(letters))])
	}
	return b.String()
}

// Clock runs f again and again, in one copy of the service only.
func Clock(ctx context.Context, pool *pgxpool.Pool, name string, every time.Duration, f func(context.Context) error) {
	for ctx.Err() == nil {
		_ = lead(ctx, pool, name, every, f)
		if !Sleep(ctx, 3*time.Second) {
			return
		}
	}
}

func lead(ctx context.Context, pool *pgxpool.Pool, name string, every time.Duration, f func(context.Context) error) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	var mine bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtext($1))`, name).Scan(&mine); err != nil || !mine {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext($1))`, name) //nolint:errcheck
	for {
		if err := conn.Ping(ctx); err != nil {
			return err
		}
		if err := f(ctx); err != nil && ctx.Err() == nil {
			slog.Error("the clock work failed", "name", name, "error", err)
		}
		if !Sleep(ctx, every) {
			return nil
		}
	}
}

// Alone runs f while no other copy of the service does the same.
func Alone(ctx context.Context, pool *pgxpool.Pool, name string, f func(context.Context) error) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtext($1))`, name); err != nil {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext($1))`, name) //nolint:errcheck
	return f(ctx)
}

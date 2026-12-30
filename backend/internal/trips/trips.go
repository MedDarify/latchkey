// Package trips owns the nights: who has a home when. It sells every night
// once, holds nights until they are paid, and gives them to the next in line
// when somebody cancels.
package trips

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"latchkey/internal/contract"
	"latchkey/internal/core/refund"
	"latchkey/internal/day"
	"latchkey/internal/kit"
	"latchkey/internal/sample"
)

//go:embed sql/*.sql
var files embed.FS

func SQL() fs.FS { f, _ := fs.Sub(files, "sql"); return f }

// How long nights are held.
const (
	holdOne   = 30 * time.Minute // one person pays
	holdGroup = 24 * time.Hour   // friends share the price
	holdAsk   = 24 * time.Hour   // the host has to answer
	holdNext  = 2 * time.Hour    // the next in line has to decide

	arrive = 15 // o'clock
	leave  = 11
)

type Service struct {
	db     *pgxpool.Pool
	bus    *kit.Bus
	secret string // for the codes of the doors
}

func New(db *pgxpool.Pool, bus *kit.Bus, secret string) *Service { return &Service{db, bus, secret} }

func (s *Service) Routes() []kit.Route {
	return []kit.Route{
		kit.Get("/homes/:id/calendar", kit.Public, "Booking", "Free nights and their prices", s.calendar),
		kit.Get("/homes/:id/offer", kit.Public, "Booking", "The whole price for some nights, and cheaper days near them", s.offer),
		kit.Post("/trips", kit.Any, "Booking", "Reserve nights. They are held until they are paid", s.book),
		kit.Get("/trips", kit.Any, "Trips", "My trips", s.mine),
		kit.Get("/trips/:id", kit.Any, "Trips", "One trip, for its guest and its host", s.trip),
		kit.Post("/trips/:id/cancel", kit.Any, "Trips", "Cancel a trip", s.cancel),

		kit.Get("/waiting", kit.Any, "Waiting list", "Where I stand in line", s.waiting),
		kit.Post("/waiting", kit.Any, "Waiting list", "Get in line for nights that are taken", s.wait),
		kit.Delete("/waiting/:id", kit.Any, "Waiting list", "Leave the line", s.leaveLine),

		kit.Get("/trips/:id/key", kit.Any, "Key", "The key of a trip, with the way to the door", s.key),
		kit.Post("/trips/:id/key/open", kit.Any, "Key", "Open the door", s.open),
		kit.Post("/trips/:id/key/shares", kit.Any, "Key", "Give a friend a key", s.share),
		kit.Delete("/trips/:id/key/shares/:token", kit.Any, "Key", "Take a key back", s.unshare),
		kit.Get("/keys/:token", kit.Public, "Key", "The key a friend got", s.friendKey),
		kit.Post("/keys/:token/open", kit.Public, "Key", "Open the door as a friend", s.friendOpen),

		kit.Get("/host/trips", kit.Host, "Hosting", "Trips in my homes", s.hosted),
		kit.Post("/trips/:id/answer", kit.Host, "Hosting", "Say yes or no to a guest who asks", s.answer),
		kit.Post("/host/homes/:id/blocks", kit.Host, "Hosting", "Keep nights for myself", s.block),
		kit.Delete("/host/blocks/:id", kit.Host, "Hosting", "Open nights again", s.unblock),
		kit.Get("/host/homes/:id/guide", kit.Host, "Hosting", "The way to the door, for guests", s.guide),
		kit.Put("/host/homes/:id/guide", kit.Host, "Hosting", "Change the way to the door", s.setGuide),
	}
}

func (s *Service) Listen(ctx context.Context) error {
	kit.On(s.bus, contract.PersonSaved, func(ctx context.Context, e kit.Event, p contract.Person) error {
		_, err := s.db.Exec(ctx, `INSERT INTO people (id, body) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET body = excluded.body`, p.ID, p)
		return err
	})
	kit.On(s.bus, contract.HomeSaved, func(ctx context.Context, e kit.Event, h contract.Home) error {
		_, err := s.db.Exec(ctx, `INSERT INTO homes (id, body) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET body = excluded.body`, h.ID, h)
		return err
	})
	kit.On(s.bus, contract.ReviewMade, func(ctx context.Context, e kit.Event, r contract.Review) error {
		_, err := s.db.Exec(ctx, `UPDATE trips SET reviewed = true WHERE id = $1`, r.TripID)
		return err
	})
	kit.On(s.bus, contract.SharePaid, func(ctx context.Context, e kit.Event, b contract.Bill) error {
		if len(b.Shares) < 2 {
			return nil
		}
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error { return s.step(ctx, tx, b.TripID, b.Latest+" paid a part") })
	})
	kit.On(s.bus, contract.BillPaid, s.paid)
	return s.bus.Listen(ctx)
}

const columns = `id, code, home_id, host_id, guest_id, guest, home, place, photo, from_day AS "from", to_day AS "to", guests, state, price, policy, friends, until, refund, why, made, reviewed`

func homeOf(ctx context.Context, q kit.Q, id string) (contract.Home, error) {
	return copyOf[contract.Home](ctx, q, "homes", id, "This home")
}

func copyOf[T any](ctx context.Context, q kit.Q, table, id, what string) (T, error) {
	var out T
	raw, err := kit.Value[json.RawMessage](ctx, q, `SELECT body FROM `+table+` WHERE id = $1`, id)
	if err != nil {
		return out, err
	}
	if raw == nil {
		return out, kit.Missing(what)
	}
	return out, json.Unmarshal(raw, &out)
}

func (s *Service) step(ctx context.Context, tx pgx.Tx, trip, text string) error {
	_, err := tx.Exec(ctx, `INSERT INTO steps (trip_id, text) VALUES ($1, $2)`, trip, text)
	return err
}

// set changes the state of a trip that is in one of the given states, writes it
// down, and tells the others. It says nothing when the trip has moved on.
func (s *Service) set(ctx context.Context, tx pgx.Tx, id string, from []contract.TripState, to contract.TripState, event, note string, more ...func(*contract.Trip)) (contract.Trip, bool, error) {
	t, err := kit.One[contract.Trip](ctx, tx, "This trip", `SELECT `+columns+` FROM trips WHERE id = $1 FOR UPDATE`, id)
	if err != nil {
		return t, false, err
	}
	fits := false
	for _, f := range from {
		fits = fits || t.State == f
	}
	if !fits {
		return t, false, nil
	}
	t.State = to
	if to != contract.Held && to != contract.Asked {
		t.Until = nil
	}
	for _, f := range more {
		f(&t)
	}
	if _, err := tx.Exec(ctx, `UPDATE trips SET state = $2, until = $3, refund = $4, why = $5 WHERE id = $1`, id, t.State, t.Until, t.Refund, t.Why); err != nil {
		return t, false, err
	}
	if err := s.step(ctx, tx, id, note); err != nil {
		return t, false, err
	}
	return t, true, s.bus.Emit(ctx, tx, event, t.ID, t)
}

// ---- Seen from both sides ----

type ByID struct {
	ID string `json:"id"`
}

func (s *Service) mine(ctx context.Context, _ kit.None) ([]contract.Trip, error) {
	return kit.All[contract.Trip](ctx, s.db, `SELECT `+columns+` FROM trips WHERE guest_id = $1 ORDER BY from_day DESC LIMIT 200`, kit.Who(ctx).ID)
}

func (s *Service) hosted(ctx context.Context, _ kit.None) ([]contract.Trip, error) {
	return kit.All[contract.Trip](ctx, s.db, `SELECT `+columns+` FROM trips WHERE host_id = $1 AND to_day > $2 AND state NOT IN ('EXPIRED', 'DECLINED') ORDER BY from_day LIMIT 500`, kit.Who(ctx).ID, day.Today().Add(-60))
}

// mineOrHosted finds a trip for its guest or its host. For everybody else it does not exist.
func (s *Service) mineOrHosted(ctx context.Context, id string) (contract.Trip, error) {
	return kit.One[contract.Trip](ctx, s.db, "This trip", `SELECT `+columns+` FROM trips WHERE id = $1 AND $2 IN (guest_id, host_id) AND state <> 'BLOCKED'`, id, kit.Who(ctx).ID)
}

func (s *Service) trip(ctx context.Context, in ByID) (contract.TripPage, error) {
	t, err := s.mineOrHosted(ctx, in.ID)
	if err != nil {
		return contract.TripPage{}, err
	}
	h, err := homeOf(ctx, s.db, t.HomeID)
	if err != nil {
		return contract.TripPage{}, err
	}
	host, err := copyOf[contract.Person](ctx, s.db, "people", t.HostID, "The host")
	if err != nil {
		return contract.TripPage{}, err
	}
	out := contract.TripPage{Trip: t, Host: host, Lat: h.Lat, Lng: h.Lng, Area: h.Area, Mine: t.GuestID == kit.Who(ctx).ID}
	if t.State == contract.Confirmed {
		out.RefundNow = refund.Of(t.Policy, t.Price.Total, day.Today().Until(t.From), !out.Mine)
	}
	out.Steps, err = kit.All[contract.Step](ctx, s.db, `SELECT at, text FROM steps WHERE trip_id = $1 ORDER BY at`, t.ID)
	return out, err
}

// ---- Clock ----

// Tick lets go of nights nobody paid for, ends stays, and sends a reminder the day before.
func (s *Service) Tick(ctx context.Context) error {
	late, err := kit.Values[string](ctx, s.db, `SELECT id FROM trips WHERE state IN ('ASKED', 'HELD') AND until < now() ORDER BY until LIMIT 100`)
	if err != nil {
		return err
	}
	for _, id := range late {
		if err := s.freeing(ctx, id, func(tx pgx.Tx) (contract.Trip, bool, error) {
			return s.set(ctx, tx, id, []contract.TripState{contract.Asked, contract.Held}, contract.Expired, contract.TripExpired, "Nobody finished this in time, so the nights are free again")
		}); err != nil {
			return err
		}
	}
	now := time.Now()
	over := day.Today()
	if now.In(day.Zone).Hour() < leave {
		over = over.Add(-1)
	}
	done, err := kit.Values[string](ctx, s.db, `SELECT id FROM trips WHERE state = 'CONFIRMED' AND to_day <= $1 LIMIT 200`, over)
	if err != nil {
		return err
	}
	for _, id := range done {
		if err := kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
			_, _, err := s.set(ctx, tx, id, []contract.TripState{contract.Confirmed}, contract.Finished, contract.TripDone, "The stay is over")
			return err
		}); err != nil {
			return err
		}
	}
	soon, err := kit.All[contract.Trip](ctx, s.db, `SELECT `+columns+` FROM trips WHERE state = 'CONFIRMED' AND NOT reminded AND from_day <= $1 LIMIT 200`, day.Today().Add(1))
	if err != nil {
		return err
	}
	for _, t := range soon {
		if err := kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE trips SET reminded = true WHERE id = $1`, t.ID); err != nil {
				return err
			}
			return s.bus.Emit(ctx, tx, contract.TripSoon, t.ID, t)
		}); err != nil {
			return err
		}
	}
	return nil
}

func code(place string) string {
	return strings.ToUpper(place[:3]) + "-" + strings.ToUpper(kit.Token(4))
}

// Seed writes the made-up trips, once.
func (s *Service) Seed(ctx context.Context) error {
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM trips`); err != nil || n > 0 {
		return err
	}
	w := sample.Now()
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		put := func(sql string, args ...any) error { _, err := tx.Exec(ctx, sql, args...); return err }
		for _, h := range sample.Homes(w.Today) {
			if err := put(`INSERT INTO homes (id, body) VALUES ($1, $2) ON CONFLICT DO NOTHING`, h.ID, h); err != nil {
				return err
			}
			if err := put(`INSERT INTO guides (home_id, body) VALUES ($1, $2)`, h.ID, sample.Guide(h)); err != nil {
				return err
			}
		}
		for _, p := range sample.People() {
			if err := put(`INSERT INTO people (id, body) VALUES ($1, $2) ON CONFLICT DO NOTHING`, p.ID, p.Person); err != nil {
				return err
			}
		}
		for _, t := range w.Trips {
			if err := put(`INSERT INTO trips (id, code, home_id, host_id, guest_id, guest, home, place, photo, from_day, to_day, guests, state, price, policy, friends, until, refund, why, made, reminded, reviewed)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)`,
				t.ID, t.Code, t.HomeID, t.HostID, t.GuestID, t.Guest, t.Home, t.Place, t.Photo, t.From, t.To, t.Guests, t.State, t.Price, t.Policy, t.Friends, t.Until, t.Refund, t.Why, t.Made, t.From <= w.Today.Add(1), t.Reviewed); err != nil {
				return err
			}
			if t.State == contract.Blocked {
				continue
			}
			if err := put(`INSERT INTO steps (trip_id, at, text) VALUES ($1, $2, 'Reserved')`, t.ID, t.Made); err != nil {
				return err
			}
			if t.State == contract.Confirmed || t.State == contract.Finished {
				if err := put(`INSERT INTO steps (trip_id, at, text) VALUES ($1, $2, 'Paid, the home is yours')`, t.ID, t.Made.Add(3*time.Minute)); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

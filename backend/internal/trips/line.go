package trips

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"latchkey/internal/contract"
	"latchkey/internal/day"
	"latchkey/internal/kit"
)

func itoa(n int) string { return strconv.Itoa(n) }

// freeing runs a change that may free nights, and then offers them to the first in line who can use them.
func (s *Service) freeing(ctx context.Context, id string, f func(pgx.Tx) (contract.Trip, bool, error)) error {
	var t contract.Trip
	var ok bool
	if err := kit.Tx(ctx, s.db, func(tx pgx.Tx) (err error) { t, ok, err = f(tx); return err }); err != nil || !ok {
		return err
	}
	// On its own, so a problem in the line never undoes the change itself.
	if err := s.next(ctx, t.HomeID, t.From, t.To); err != nil {
		slog.Error("the line did not move", "trip", id, "error", err)
	}
	return nil
}

const waitColumns = `w.id, w.home_id, w.person, w.from_day AS "from", w.to_day AS "to", w.guests, w.trip_id, w.made`

type waiter struct {
	ID, HomeID, Person, Name string
	From, To                 day.Day
	Guests                   int
	TripID                   string
	Made                     time.Time
}

// next holds the nights for the first people in line. Somebody behind them may still
// fit into what is left, so it goes on until the end of the line.
func (s *Service) next(ctx context.Context, home string, from, to day.Day) error {
	line, err := kit.All[waiter](ctx, s.db, `SELECT `+waitColumns+`, w.name FROM waiting w WHERE w.home_id = $1 AND w.trip_id = '' AND w.from_day < $3 AND w.to_day > $2 AND w.from_day >= $4 ORDER BY w.made, w.id`, home, from, to, day.Today())
	if err != nil || len(line) == 0 {
		return err
	}
	h, err := homeOf(ctx, s.db, home)
	if err != nil {
		return err
	}
	for _, w := range line {
		if check(h, w.From, w.To, w.Guests) != nil {
			continue
		}
		t := draft(h, w.From, w.To, w.Guests)
		t.GuestID, t.Guest, t.Friends, t.Until = w.Person, w.Name, []string{w.Name}, in30(holdNext)
		err := kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
			got, err := tx.Exec(ctx, `UPDATE waiting SET trip_id = $2 WHERE id = $1 AND trip_id = ''`, w.ID, t.ID)
			if err != nil || got.RowsAffected() == 0 {
				return err
			}
			if err := s.insert(ctx, tx, &t); err != nil {
				return err
			}
			if err := s.step(ctx, tx, t.ID, "The nights became free and you were next. They are held for you for 2 hours"); err != nil {
				return err
			}
			if err := s.bus.Emit(ctx, tx, contract.TripHeld, t.ID, t); err != nil {
				return err
			}
			return s.bus.Emit(ctx, tx, contract.PlaceFree, t.ID, t)
		})
		if err != nil && !kit.Clash(err) {
			return err
		}
	}
	return nil
}

type InLine struct {
	HomeID string  `json:"homeId"`
	From   day.Day `json:"from"`
	To     day.Day `json:"to"`
	Guests int     `json:"guests"`
}

func (s *Service) wait(ctx context.Context, in InLine) ([]contract.Waiting, error) {
	h, err := homeOf(ctx, s.db, in.HomeID)
	if err != nil {
		return nil, err
	}
	if err := check(h, in.From, in.To, in.Guests); err != nil {
		return nil, err
	}
	taken, err := gone(ctx, s.db, h.ID, in.From, in.To)
	if err != nil {
		return nil, err
	}
	free := true
	for _, d := range in.From.Nights(in.To) {
		free = free && !taken[d]
	}
	if free {
		return nil, kit.Taken("These nights are free. You can book them now.")
	}
	me := kit.Who(ctx)
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM waiting WHERE person = $1 AND trip_id = '' AND from_day >= $2`, me.ID, day.Today()); err != nil || n >= 10 {
		if err == nil {
			err = kit.Taken("You can wait in 10 lines at once.")
		}
		return nil, err
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO waiting (id, home_id, person, name, from_day, to_day, guests) SELECT $1, $2, $3, $4, $5, $6, $7
		WHERE NOT EXISTS (SELECT 1 FROM waiting WHERE home_id = $2 AND person = $3 AND from_day = $5 AND to_day = $6 AND trip_id = '')`, kit.ID("wai"), h.ID, me.ID, me.Name, in.From, in.To, in.Guests); err != nil {
		return nil, err
	}
	return s.waiting(ctx, kit.None{})
}

func (s *Service) waiting(ctx context.Context, _ kit.None) ([]contract.Waiting, error) {
	return kit.All[contract.Waiting](ctx, s.db, `SELECT `+waitColumns+`, h.body->>'title' AS home, h.body->>'place' AS place, coalesce(h.body->'photos'->0->>'url', '') AS photo,
			(SELECT count(*)::int FROM waiting o WHERE o.home_id = w.home_id AND o.trip_id = '' AND o.from_day < w.to_day AND o.to_day > w.from_day AND (o.made, o.id) <= (w.made, w.id)) AS line
		FROM waiting w JOIN homes h ON h.id = w.home_id WHERE w.person = $1 AND w.trip_id = '' AND w.from_day >= $2 ORDER BY w.from_day`, kit.Who(ctx).ID, day.Today())
}

func (s *Service) leaveLine(ctx context.Context, in ByID) (kit.Done, error) {
	_, err := s.db.Exec(ctx, `DELETE FROM waiting WHERE id = $1 AND person = $2 AND trip_id = ''`, in.ID, kit.Who(ctx).ID)
	return kit.OK, err
}

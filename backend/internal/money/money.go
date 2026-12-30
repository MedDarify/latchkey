// Package money takes payments, shares a price between friends, gives money
// back, and pays the hosts. The cards are a sandbox: nothing real is charged.
package money

import (
	"context"
	"embed"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"latchkey/internal/contract"
	"latchkey/internal/core/split"
	"latchkey/internal/day"
	"latchkey/internal/kit"
	"latchkey/internal/sample"
)

//go:embed sql/*.sql
var files embed.FS

func SQL() fs.FS { f, _ := fs.Sub(files, "sql"); return f }

type Service struct {
	db  *pgxpool.Pool
	bus *kit.Bus
}

func New(db *pgxpool.Pool, bus *kit.Bus) *Service { return &Service{db, bus} }

func (s *Service) Routes() []kit.Route {
	return []kit.Route{
		kit.Get("/bills/:id", kit.Any, "Money", "The bill of a trip, with everybody who pays", s.bill),
		kit.Put("/bills/:id/shares", kit.Any, "Money", "Change who pays how much, before the first payment", s.divide),
		kit.Get("/pay/:token", kit.Public, "Money", "One part of a bill, for the friend who got the link", s.open),
		kit.Post("/pay/:token", kit.Public, "Money", "Pay this part. Sandbox: no real money", s.pay),
		kit.Get("/host/earnings", kit.Host, "Hosting", "What came in and what is coming", s.earnings),
	}
}

func (s *Service) Listen(ctx context.Context) error {
	kit.On(s.bus, contract.TripHeld, func(ctx context.Context, e kit.Event, t contract.Trip) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error { return s.start(ctx, tx, t) })
	})
	kit.On(s.bus, contract.TripConfirmed, func(ctx context.Context, e kit.Event, t contract.Trip) error {
		_, err := s.db.Exec(ctx, `INSERT INTO payouts (trip_id, host_id, guest, home, amount, due) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`, t.ID, t.HostID, t.Guest, t.Home, t.Price.Host(), t.From.Add(1))
		return err
	})
	kit.On(s.bus, contract.TripExpired, func(ctx context.Context, e kit.Event, t contract.Trip) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error { return s.release(ctx, tx, t.ID) })
	})
	kit.On(s.bus, contract.TripCancelled, func(ctx context.Context, e kit.Event, t contract.Trip) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error { return s.refund(ctx, tx, t.ID, t.Refund) })
	})
	return s.bus.Listen(ctx)
}

const billSQL = `SELECT b.trip_id, b.guest_id, b.host_id, b.guest, b.home, b.place, b.photo, b.from_day AS "from", b.to_day AS "to", b.total, b.state, b.until, b.latest,
	(SELECT coalesce(sum(amount), 0)::int FROM shares s WHERE s.trip_id = b.trip_id AND s.state IN ('PAID', 'BACK')) AS paid,
	(SELECT coalesce(sum(back), 0)::int FROM shares s WHERE s.trip_id = b.trip_id) AS back FROM bills b WHERE b.trip_id = $1`

func read(ctx context.Context, q kit.Q, trip string, lock bool) (contract.Bill, error) {
	if lock {
		// First the lock, then the sums: in one question the sums would be as old as the moment before the wait.
		if _, err := q.Exec(ctx, `SELECT 1 FROM bills WHERE trip_id = $1 FOR UPDATE`, trip); err != nil {
			return contract.Bill{}, err
		}
	}
	b, err := kit.One[contract.Bill](ctx, q, "This bill", billSQL, trip)
	if err != nil {
		return b, err
	}
	b.Shares, err = kit.All[contract.Share](ctx, q, `SELECT token, name, amount, state, card, back, paid_at FROM shares WHERE trip_id = $1 ORDER BY pos`, trip)
	return b, err
}

func (s *Service) start(ctx context.Context, tx pgx.Tx, t contract.Trip) error {
	made, err := tx.Exec(ctx, `INSERT INTO bills (trip_id, guest_id, host_id, guest, home, place, photo, from_day, to_day, total, host_get, until)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) ON CONFLICT DO NOTHING`, t.ID, t.GuestID, t.HostID, t.Guest, t.Home, t.Place, t.Photo, t.From, t.To, t.Price.Total, t.Price.Host(), t.Until)
	if err != nil || made.RowsAffected() == 0 {
		return err
	}
	names := t.Friends
	if len(names) == 0 {
		names = []string{t.Guest}
	}
	for i, part := range split.Even(t.Price.Total, len(names)) {
		if err := addShare(ctx, tx, t.ID, i, names[i], part); err != nil {
			return err
		}
	}
	return s.tell(ctx, tx, contract.BillOpened, t.ID)
}

func addShare(ctx context.Context, tx pgx.Tx, trip string, pos int, name string, amount int) error {
	_, err := tx.Exec(ctx, `INSERT INTO shares (token, trip_id, pos, name, amount) VALUES ($1, $2, $3, $4, $5)`, kit.Token(20), trip, pos, name, amount)
	return err
}

// tell sends the bill without the links: whoever reads the topic must not be able to open them.
func (s *Service) tell(ctx context.Context, tx pgx.Tx, event, trip string) error {
	b, err := read(ctx, tx, trip, false)
	if err != nil {
		return err
	}
	return s.bus.Emit(ctx, tx, event, trip, quiet(b))
}

func quiet(b contract.Bill) contract.Bill {
	b.Shares = slices.Clone(b.Shares)
	for i := range b.Shares {
		b.Shares[i].Token, b.Shares[i].Card = "", ""
	}
	return b
}

type ByID struct {
	ID string `json:"id"`
}

func (s *Service) bill(ctx context.Context, in ByID) (contract.Bill, error) {
	b, err := read(ctx, s.db, in.ID, false)
	if err == nil && b.GuestID != kit.Who(ctx).ID {
		return contract.Bill{}, kit.Missing("This bill")
	}
	return b, err
}

type Part struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}
type Divide struct {
	ID    string `json:"id"`
	Parts []Part `json:"parts"`
}

func (s *Service) divide(ctx context.Context, in Divide) (contract.Bill, error) {
	var out contract.Bill
	if len(in.Parts) < 1 || len(in.Parts) > 16 {
		return out, kit.Wrong("parts", "1 to 16 people can pay.")
	}
	err := kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		b, err := read(ctx, tx, in.ID, true)
		if err != nil {
			return err
		}
		if b.GuestID != kit.Who(ctx).ID {
			return kit.Missing("This bill")
		}
		if b.State != "OPEN" || b.Paid > 0 {
			return kit.Taken("Somebody has paid already, so the parts stay as they are.")
		}
		amounts := []int{}
		for i, p := range in.Parts {
			in.Parts[i].Name = strings.TrimSpace(p.Name)
			if in.Parts[i].Name == "" || len(p.Name) > 60 {
				return kit.Wrong("parts", "Everybody needs a name.")
			}
			amounts = append(amounts, p.Amount)
		}
		if err := split.Check(b.Total, amounts); err != nil {
			return kit.Wrong("parts", "T"+err.Error()[1:]+".")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM shares WHERE trip_id = $1`, in.ID); err != nil {
			return err
		}
		for i, p := range in.Parts {
			if err := addShare(ctx, tx, in.ID, i, p.Name, p.Amount); err != nil {
				return err
			}
		}
		out, err = read(ctx, tx, in.ID, false)
		return err
	})
	return out, err
}

type ByToken struct {
	Token string `json:"token"`
}

// PayPage is what a friend sees behind the link.
type PayPage struct {
	Bill  contract.Bill  `json:"bill"`
	Share contract.Share `json:"share"`
}

func (s *Service) page(ctx context.Context, q kit.Q, token string, lock bool) (PayPage, error) {
	trip, err := kit.Value[string](ctx, q, `SELECT trip_id FROM shares WHERE token = $1`, token)
	if err != nil {
		return PayPage{}, err
	}
	if trip == "" {
		return PayPage{}, kit.Missing("This link")
	}
	b, err := read(ctx, q, trip, lock)
	if err != nil {
		return PayPage{}, err
	}
	i := slices.IndexFunc(b.Shares, func(p contract.Share) bool { return p.Token == token })
	if i < 0 {
		return PayPage{}, kit.Missing("This link")
	}
	return PayPage{Bill: quiet(b), Share: b.Shares[i]}, nil
}

func (s *Service) open(ctx context.Context, in ByToken) (PayPage, error) {
	return s.page(ctx, s.db, in.Token, false)
}

type Card struct {
	Token  string `json:"token"`
	Number string `json:"number"`
	Month  int    `json:"month"`
	Year   int    `json:"year"` // 2028
	Code   string `json:"code"`
}

func (s *Service) pay(ctx context.Context, in Card) (PayPage, error) {
	last, err := charge(in, time.Now())
	if err != nil {
		return PayPage{}, err
	}
	var out PayPage
	err = kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		p, err := s.page(ctx, tx, in.Token, true) // the bill is locked: the last two friends cannot both be the last
		if err != nil {
			return err
		}
		switch {
		case p.Share.State == contract.Paid || p.Share.State == contract.Back:
			return kit.Taken("This part is paid already.")
		case p.Bill.State != "OPEN":
			return kit.Taken("The time to pay is over, and the nights are free again.")
		}
		if _, err := tx.Exec(ctx, `UPDATE shares SET state = 'PAID', card = $2, paid_at = now() WHERE token = $1`, in.Token, last); err != nil {
			return err
		}
		full := p.Bill.Paid+p.Share.Amount == p.Bill.Total
		if _, err := tx.Exec(ctx, `UPDATE bills SET latest = $2, state = CASE WHEN $3 THEN 'PAID' ELSE state END WHERE trip_id = $1`, p.Bill.TripID, p.Share.Name, full); err != nil {
			return err
		}
		if err := s.tell(ctx, tx, contract.SharePaid, p.Bill.TripID); err != nil {
			return err
		}
		if full {
			if err := s.tell(ctx, tx, contract.BillPaid, p.Bill.TripID); err != nil {
				return err
			}
		}
		out, err = s.page(ctx, tx, in.Token, false)
		return err
	})
	return out, err
}

// release gives everybody their part back when the time was over before the price was complete.
func (s *Service) release(ctx context.Context, tx pgx.Tx, trip string) error {
	b, err := read(ctx, tx, trip, true)
	if err != nil {
		return none(err)
	}
	if b.State != "OPEN" {
		return nil // paid at the last moment: the trips service decides what happens now
	}
	if _, err := tx.Exec(ctx, `UPDATE shares SET back = CASE WHEN state = 'PAID' THEN amount ELSE 0 END, state = CASE WHEN state = 'PAID' THEN 'BACK' ELSE 'RELEASED' END WHERE trip_id = $1`, trip); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE bills SET state = 'RELEASED' WHERE trip_id = $1`, trip); err != nil {
		return err
	}
	if b.Paid == 0 {
		return nil
	}
	return s.tell(ctx, tx, contract.BillRefunded, trip)
}

func (s *Service) refund(ctx context.Context, tx pgx.Tx, trip string, amount int) error {
	b, err := read(ctx, tx, trip, true)
	if err != nil {
		return none(err)
	}
	if b.State == "OPEN" {
		return s.release(ctx, tx, trip)
	}
	if b.State != "PAID" {
		return nil
	}
	paid := make([]int, len(b.Shares))
	for i, p := range b.Shares {
		paid[i] = p.Amount
	}
	for i, back := range split.Back(amount, paid) {
		if back == 0 {
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE shares SET state = 'BACK', back = $2 WHERE token = $1`, b.Shares[i].Token, back); err != nil {
			return err
		}
	}
	// What stays is shared with the host the same way as the whole price.
	if _, err := tx.Exec(ctx, `UPDATE payouts p SET amount = (b.host_get::bigint * (b.total - $2) / b.total)::int, state = CASE WHEN $2 >= b.total THEN 'STOPPED' ELSE p.state END
		FROM bills b WHERE b.trip_id = p.trip_id AND p.trip_id = $1 AND p.state = 'PLANNED'`, trip, amount); err != nil {
		return err
	}
	if amount == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE bills SET state = 'REFUNDED' WHERE trip_id = $1`, trip); err != nil {
		return err
	}
	return s.tell(ctx, tx, contract.BillRefunded, trip)
}

// none turns "there is no bill" into "nothing to do": a trip the host declined never had one.
func none(err error) error {
	if f, ok := err.(*kit.Fault); ok && f.Code == 404 {
		return nil
	}
	return err
}

// ---- Hosts ----

func (s *Service) earnings(ctx context.Context, _ kit.None) (contract.Earnings, error) {
	me, today := kit.Who(ctx).ID, day.Today()
	out := contract.Earnings{Months: []contract.Month{}}
	type sum struct {
		Month        string
		Sent, Coming int
	}
	rows, err := kit.All[sum](ctx, s.db, `SELECT to_char(due, 'YYYY-MM') AS month, coalesce(sum(amount) FILTER (WHERE state = 'SENT'), 0)::int AS sent, coalesce(sum(amount) FILTER (WHERE state = 'PLANNED'), 0)::int AS coming
		FROM payouts WHERE host_id = $1 AND due > $2 GROUP BY 1`, me, today.Add(-365))
	if err != nil {
		return out, err
	}
	first, _ := time.Parse("2006-01", today.Month())
	for i := -5; i <= 3; i++ {
		m := contract.Month{Month: first.AddDate(0, i, 0).Format("2006-01")}
		for _, r := range rows {
			if r.Month == m.Month {
				m.Sent, m.Coming = r.Sent, r.Coming
			}
		}
		out.Months = append(out.Months, m)
	}
	for _, r := range rows {
		out.Year += r.Sent
		out.Coming += r.Coming
	}
	out.Payouts, err = kit.All[contract.Payout](ctx, s.db, `(SELECT trip_id, host_id, guest, home, amount, due, state FROM payouts WHERE host_id = $1 AND state = 'PLANNED' ORDER BY due LIMIT 8)
		UNION ALL (SELECT trip_id, host_id, guest, home, amount, due, state FROM payouts WHERE host_id = $1 AND state = 'SENT' ORDER BY due DESC LIMIT 8) ORDER BY due DESC`, me)
	return out, err
}

// Tick sends money to the hosts, one day after a guest arrived.
func (s *Service) Tick(ctx context.Context) error {
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		sent, err := kit.All[contract.Payout](ctx, tx, `UPDATE payouts SET state = 'SENT' WHERE state = 'PLANNED' AND due <= $1 RETURNING trip_id, host_id, guest, home, amount, due, state`, day.Today())
		for _, p := range sent {
			if err == nil {
				err = s.bus.Emit(ctx, tx, contract.PayoutSent, p.TripID, p)
			}
		}
		return err
	})
}

// Seed writes bills for the made-up trips, once.
func (s *Service) Seed(ctx context.Context) error {
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM bills`); err != nil || n > 0 {
		return err
	}
	w := sample.Now()
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		for _, t := range w.Trips {
			if t.State != contract.Finished && t.State != contract.Confirmed && t.State != contract.Held {
				continue
			}
			state := "PAID"
			if t.State == contract.Held {
				state = "OPEN"
			}
			if _, err := tx.Exec(ctx, `INSERT INTO bills (trip_id, guest_id, host_id, guest, home, place, photo, from_day, to_day, total, host_get, state, until, latest, made) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
				t.ID, t.GuestID, t.HostID, t.Guest, t.Home, t.Place, t.Photo, t.From, t.To, t.Price.Total, t.Price.Host(), state, t.Until, t.Friends[0], t.Made); err != nil {
				return err
			}
			for i, part := range split.Even(t.Price.Total, len(t.Friends)) {
				one, card, at := "PAID", "4242", &t.Made
				if state == "OPEN" && i > 0 {
					one, card, at = "OPEN", "", nil
				}
				if _, err := tx.Exec(ctx, `INSERT INTO shares (token, trip_id, pos, name, amount, state, card, paid_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, kit.Token(20), t.ID, i, t.Friends[i], part, one, card, at); err != nil {
					return err
				}
			}
			if state == "PAID" {
				payout := "PLANNED"
				if t.From < w.Today {
					payout = "SENT"
				}
				if _, err := tx.Exec(ctx, `INSERT INTO payouts (trip_id, host_id, guest, home, amount, due, state) VALUES ($1, $2, $3, $4, $5, $6, $7)`, t.ID, t.HostID, t.Guest, t.Home, t.Price.Host(), t.From.Add(1), payout); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

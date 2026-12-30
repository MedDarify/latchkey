package trips

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"latchkey/internal/contract"
	"latchkey/internal/core/price"
	"latchkey/internal/core/refund"
	"latchkey/internal/day"
	"latchkey/internal/kit"
)

const months = 12 // how far ahead a home can be booked

type span struct{ From, To day.Day }

// gone lists the nights of a home that nobody else can have.
func gone(ctx context.Context, q kit.Q, home string, from, to day.Day) (map[day.Day]bool, error) {
	spans, err := kit.All[span](ctx, q, `SELECT from_day AS "from", to_day AS "to" FROM trips WHERE home_id = $1 AND state IN ('ASKED', 'HELD', 'CONFIRMED', 'BLOCKED') AND to_day > $2 AND from_day < $3`, home, from, to)
	out := map[day.Day]bool{}
	for _, s := range spans {
		for _, d := range s.From.Nights(s.To) {
			out[d] = true
		}
	}
	return out, err
}

func (s *Service) calendar(ctx context.Context, in ByID) (contract.Calendar, error) {
	h, err := homeOf(ctx, s.db, in.ID)
	if err != nil {
		return contract.Calendar{}, err
	}
	today := day.Today()
	end := day.Of(time.Now().AddDate(0, months, 0))
	taken, err := gone(ctx, s.db, h.ID, today, end)
	if err != nil {
		return contract.Calendar{}, err
	}
	out := contract.Calendar{Today: today, MinNights: h.Price.MinNights, Cleaning: h.Price.Cleaning, Days: make([]contract.CalendarDay, 0, 366)}
	for d := today; d < end; d = d.Add(1) {
		_, special := h.Price.Special[d]
		out.Days = append(out.Days, contract.CalendarDay{Day: d, Price: h.Price.Night(d), Free: !taken[d], Special: special})
	}
	return out, nil
}

type Ask struct {
	ID     string  `json:"id"`
	From   day.Day `json:"from"`
	To     day.Day `json:"to"`
	Guests int     `json:"guests"`
}

func check(h contract.Home, from, to day.Day, guests int) error {
	today := day.Today()
	switch n := from.Until(to); {
	case from == "" || to == "" || n < 1:
		return kit.Wrong("from", "Choose the day you arrive and the day you leave.")
	case from < today:
		return kit.Wrong("from", "This day is over.")
	case from == today && time.Now().In(day.Zone).Hour() >= 22:
		return kit.Wrong("from", "It is too late to arrive today.")
	case to > day.Of(time.Now().AddDate(0, months, 0)):
		return kit.Wrong("to", "Homes can be booked up to 12 months ahead.")
	case n < h.Price.MinNights:
		return kit.Wrong("to", "The shortest stay here is "+nights(h.Price.MinNights)+".")
	case n > 90:
		return kit.Wrong("to", "The longest stay is 90 nights.")
	case guests < 1:
		return kit.Wrong("guests", "Somebody has to come.")
	case guests > h.Guests:
		return kit.Wrong("guests", "This home is for up to "+plural(h.Guests, "guest")+".")
	case !h.Live:
		return kit.Taken("This home takes no guests at the moment.")
	}
	return nil
}

func (s *Service) offer(ctx context.Context, in Ask) (contract.Offer, error) {
	h, err := homeOf(ctx, s.db, in.ID)
	if err != nil {
		return contract.Offer{}, err
	}
	if err := check(h, in.From, in.To, max(in.Guests, 1)); err != nil {
		return contract.Offer{}, err
	}
	const around = 7
	taken, err := gone(ctx, s.db, h.ID, in.From.Add(-around), in.To.Add(around))
	if err != nil {
		return contract.Offer{}, err
	}
	busy := func(d day.Day) bool { return taken[d] }
	out := contract.Offer{Price: h.Price.Quote(in.From, in.To), Free: !slices.ContainsFunc(in.From.Nights(in.To), busy), Refunds: promise(h.Policy)}
	out.Cheaper = h.Price.Cheapest(in.From, in.To, day.Today(), around, busy)
	out.Cheaper = out.Cheaper[:min(3, len(out.Cheaper))]
	if before := map[refund.Policy]int{refund.Flexible: 1, refund.Medium: 5, refund.Firm: 14}[h.Policy]; day.Today().Until(in.From) >= before {
		last := in.From.Add(-before)
		out.Until = &last
	}
	return out, nil
}

func promise(p refund.Policy) string {
	return map[refund.Policy]string{
		refund.Flexible: "All money back until 1 day before you arrive.",
		refund.Medium:   "All money back until 5 days before you arrive, then half.",
		refund.Firm:     "All money back until 14 days before you arrive, half until 7 days before.",
	}[p]
}

type Book struct {
	HomeID  string   `json:"homeId"`
	From    day.Day  `json:"from"`
	To      day.Day  `json:"to"`
	Guests  int      `json:"guests"`
	Friends []string `json:"friends"` // names of the others who pay a part
	Note    string   `json:"note"`
}

func (s *Service) book(ctx context.Context, in Book) (contract.Trip, error) {
	me := kit.Who(ctx)
	h, err := homeOf(ctx, s.db, in.HomeID)
	if err != nil {
		return contract.Trip{}, err
	}
	if h.HostID == me.ID {
		return contract.Trip{}, kit.Wrong("", "This is your own home. You can keep nights for yourself in your calendar.")
	}
	if err := check(h, in.From, in.To, in.Guests); err != nil {
		return contract.Trip{}, err
	}
	payers := []string{me.Name}
	for _, f := range in.Friends {
		if f = strings.TrimSpace(f); f != "" && len(f) <= 60 {
			payers = append(payers, f)
		}
	}
	if len(payers) > max(in.Guests, 1) {
		return contract.Trip{}, kit.Wrong("friends", "More people pay than come.")
	}
	t := draft(h, in.From, in.To, in.Guests)
	t.GuestID, t.Guest, t.Friends = me.ID, me.Name, payers
	event := contract.TripHeld
	if h.Ask {
		t.State, event = contract.Asked, contract.TripAsked
		t.Until = in30(holdAsk)
	} else {
		t.Until = in30(hold(payers))
	}
	err = kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		if err := s.insert(ctx, tx, &t); err != nil {
			return err
		}
		note := "Reserved. The nights are yours until " + t.Until.In(day.Zone).Format("2 January, 15:04")
		if h.Ask {
			note = "Asked the host"
		}
		if err := s.step(ctx, tx, t.ID, note); err != nil {
			return err
		}
		return s.bus.Emit(ctx, tx, event, t.ID, t)
	})
	if kit.Clash(err) {
		return t, kit.Taken("Somebody else has just taken these nights. You can get in line for them.")
	}
	return t, err
}

func in30(d time.Duration) *time.Time {
	t := time.Now().UTC().Add(d).Truncate(time.Second)
	return &t
}

func hold(payers []string) time.Duration {
	if len(payers) > 1 {
		return holdGroup
	}
	return holdOne
}

func draft(h contract.Home, from, to day.Day, guests int) contract.Trip {
	t := contract.Trip{ID: kit.ID("trp"), Code: code(h.Place), HomeID: h.ID, HostID: h.HostID, Home: h.Title, Place: h.Place, From: from, To: to, Guests: guests, State: contract.Held, Policy: h.Policy, Price: h.Price.Quote(from, to), Friends: []string{}, Made: time.Now().UTC()}
	if len(h.Photos) > 0 {
		t.Photo = h.Photos[0].URL
	}
	return t
}

func (s *Service) insert(ctx context.Context, tx pgx.Tx, t *contract.Trip) error {
	// One after the other for the same home. Without this, two people on the same nights would wait for each other.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('home'), hashtext($1))`, t.HomeID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO trips (id, code, home_id, host_id, guest_id, guest, home, place, photo, from_day, to_day, guests, state, price, policy, friends, until, why, made)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)`,
		t.ID, t.Code, t.HomeID, t.HostID, t.GuestID, t.Guest, t.Home, t.Place, t.Photo, t.From, t.To, t.Guests, t.State, t.Price, t.Policy, t.Friends, t.Until, t.Why, t.Made)
	return err
}

// paid comes from the money service: everybody has paid.
func (s *Service) paid(ctx context.Context, e kit.Event, b contract.Bill) error {
	return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
		_, ok, err := s.set(ctx, tx, b.TripID, []contract.TripState{contract.Held}, contract.Confirmed, contract.TripConfirmed, "Paid, the home is yours")
		if ok || err != nil {
			return err
		}
		// The money came in the moment after the nights were let go. If they are still free, the trip lives again.
		inner, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		_, ok, err = s.set(ctx, inner, b.TripID, []contract.TripState{contract.Expired}, contract.Confirmed, contract.TripConfirmed, "Paid at the last moment, the home is yours")
		if err == nil {
			if err = inner.Commit(ctx); err != nil || ok {
				return err
			}
			return nil
		}
		_ = inner.Rollback(ctx)
		if !kit.Clash(err) {
			return err
		}
		_, _, err = s.set(ctx, tx, b.TripID, []contract.TripState{contract.Expired}, contract.Cancelled, contract.TripCancelled, "Somebody else took the nights. All money goes back", func(t *contract.Trip) {
			t.Refund, t.Why = t.Price.Total, "The payment came too late."
		})
		return err
	})
}

type Cancel struct {
	ID  string `json:"id"`
	Why string `json:"why"`
}

func (s *Service) cancel(ctx context.Context, in Cancel) (contract.TripPage, error) {
	t, err := s.mineOrHosted(ctx, in.ID)
	if err != nil {
		return contract.TripPage{}, err
	}
	byHost := t.HostID == kit.Who(ctx).ID
	if t.State == contract.Confirmed && time.Now().After(t.To.At(leave)) {
		return contract.TripPage{}, kit.Taken("This stay is over.")
	}
	in.Why = strings.TrimSpace(in.Why)
	if len(in.Why) > 500 {
		return contract.TripPage{}, kit.Wrong("why", "This is too long.")
	}
	err = s.freeing(ctx, t.ID, func(tx pgx.Tx) (contract.Trip, bool, error) {
		note := "Cancelled by the guest"
		if byHost {
			note = "Cancelled by the host"
		}
		t, ok, err := s.set(ctx, tx, in.ID, []contract.TripState{contract.Asked, contract.Held, contract.Confirmed}, contract.Cancelled, contract.TripCancelled, note, func(n *contract.Trip) {
			n.Why = in.Why
			if t.State == contract.Confirmed {
				n.Refund = refund.Of(n.Policy, n.Price.Total, day.Today().Until(n.From), byHost)
			}
		})
		if err == nil && !ok {
			err = kit.Taken("This trip cannot be cancelled any more.")
		}
		return t, ok, err
	})
	if err != nil {
		return contract.TripPage{}, err
	}
	return s.trip(ctx, ByID{in.ID})
}

type Answer struct {
	ID  string `json:"id"`
	Yes bool   `json:"yes"`
	Why string `json:"why"`
}

func (s *Service) answer(ctx context.Context, in Answer) (contract.TripPage, error) {
	t, err := s.mineOrHosted(ctx, in.ID)
	if err != nil {
		return contract.TripPage{}, err
	}
	if t.HostID != kit.Who(ctx).ID {
		return contract.TripPage{}, kit.Denied("Only the host can answer.")
	}
	do := func(tx pgx.Tx) (contract.Trip, bool, error) {
		if in.Yes {
			return s.set(ctx, tx, in.ID, []contract.TripState{contract.Asked}, contract.Held, contract.TripHeld, "The host said yes", func(n *contract.Trip) { n.Until = in30(holdGroup) })
		}
		return s.set(ctx, tx, in.ID, []contract.TripState{contract.Asked}, contract.Declined, contract.TripDeclined, "The host said no", func(n *contract.Trip) { n.Why = strings.TrimSpace(in.Why) })
	}
	said := func(tx pgx.Tx) (contract.Trip, bool, error) {
		t, ok, err := do(tx)
		if err == nil && !ok {
			err = kit.Taken("This question has an answer already.")
		}
		return t, ok, err
	}
	if in.Yes {
		err = kit.Tx(ctx, s.db, func(tx pgx.Tx) error { _, _, err := said(tx); return err })
	} else {
		err = s.freeing(ctx, in.ID, said)
	}
	if err != nil {
		return contract.TripPage{}, err
	}
	return s.trip(ctx, ByID{in.ID})
}

// ---- Nights the host keeps ----

type Block struct {
	ID   string  `json:"id"`
	From day.Day `json:"from"`
	To   day.Day `json:"to"`
	Why  string  `json:"why"`
}

func (s *Service) own(ctx context.Context, id string) (contract.Home, error) {
	h, err := homeOf(ctx, s.db, id)
	if err == nil && h.HostID != kit.Who(ctx).ID {
		return h, kit.Missing("This home")
	}
	return h, err
}

func (s *Service) block(ctx context.Context, in Block) (contract.Trip, error) {
	h, err := s.own(ctx, in.ID)
	if err != nil {
		return contract.Trip{}, err
	}
	if in.From == "" || in.To <= in.From || in.From < day.Today() || in.From.Until(in.To) > 366 {
		return contract.Trip{}, kit.Wrong("from", "Choose nights from today on.")
	}
	t := draft(h, in.From, in.To, 1)
	t.State, t.Price, t.Why = contract.Blocked, price.Quote{Nights: []price.Night{}}, strings.TrimSpace(in.Why)
	err = kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		if err := s.insert(ctx, tx, &t); err != nil {
			return err
		}
		return s.bus.Emit(ctx, tx, contract.NightsBlocked, t.ID, t)
	})
	if kit.Clash(err) {
		return t, kit.Taken("There is a trip on some of these nights.")
	}
	return t, err
}

func (s *Service) unblock(ctx context.Context, in ByID) (kit.Done, error) {
	err := s.freeing(ctx, in.ID, func(tx pgx.Tx) (contract.Trip, bool, error) {
		t, err := kit.One[contract.Trip](ctx, tx, "This block", `DELETE FROM trips WHERE id = $1 AND host_id = $2 AND state = 'BLOCKED' RETURNING `+columns, in.ID, kit.Who(ctx).ID)
		if err != nil {
			return t, false, err
		}
		return t, true, s.bus.Emit(ctx, tx, contract.NightsOpened, t.ID, t)
	})
	return kit.OK, err
}

func nights(n int) string { return plural(n, "night") }
func plural(n int, s string) string {
	if n == 1 {
		return "1 " + s
	}
	return itoa(n) + " " + s + "s"
}

// Package demand counts what people search for, and tells hosts when a night
// is worth more or less than they ask.
package demand

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"latchkey/internal/contract"
	"latchkey/internal/core/advice"
	"latchkey/internal/day"
	"latchkey/internal/kit"
	"latchkey/internal/sample"
)

//go:embed sql/*.sql
var files embed.FS

func SQL() fs.FS { f, _ := fs.Sub(files, "sql"); return f }

const ahead = 60 // nights it looks at

type Service struct {
	db  *pgxpool.Pool
	bus *kit.Bus
}

func New(db *pgxpool.Pool, bus *kit.Bus) *Service { return &Service{db, bus} }

func (s *Service) Routes() []kit.Route {
	return []kit.Route{
		kit.Get("/trends", kit.Public, "Homes", "Where people want to go now", s.trends),
		kit.Get("/host/homes/:id/demand", kit.Host, "Hosting", "How many people look for each night, and what others ask", s.demand),
		kit.Get("/host/advice", kit.Host, "Hosting", "Better prices for my homes", s.list),
		kit.Post("/host/advice/:id", kit.Host, "Hosting", "Take a price, or drop the advice", s.decide),
	}
}

func (s *Service) Listen(ctx context.Context) error {
	kit.On(s.bus, contract.HomeSaved, func(ctx context.Context, e kit.Event, h contract.Home) error {
		_, err := s.db.Exec(ctx, `INSERT INTO homes (id, body) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET body = excluded.body`, h.ID, h)
		return err
	})
	for _, name := range []string{contract.TripAsked, contract.TripHeld, contract.TripConfirmed, contract.NightsBlocked} {
		kit.On(s.bus, name, func(ctx context.Context, e kit.Event, t contract.Trip) error {
			_, err := s.db.Exec(ctx, `INSERT INTO busy (trip_id, home_id, from_day, to_day) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, t.ID, t.HomeID, t.From, t.To)
			return err
		})
	}
	for _, name := range []string{contract.TripDeclined, contract.TripExpired, contract.TripCancelled, contract.NightsOpened} {
		kit.On(s.bus, name, func(ctx context.Context, e kit.Event, t contract.Trip) error {
			_, err := s.db.Exec(ctx, `DELETE FROM busy WHERE trip_id = $1`, t.ID)
			return err
		})
	}
	kit.On(s.bus, contract.SearchMade, func(ctx context.Context, e kit.Event, l contract.Seen) error {
		if l.Place == "" || l.From == "" || l.To <= l.From || l.From.Until(l.To) > 90 {
			return nil
		}
		who := l.Person
		if who == "" {
			who = e.ID
		}
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `WITH new AS (INSERT INTO looks (place, night, person) SELECT $1, n::date, $4 FROM generate_series($2::date, $3::date - 1, interval '1 day') n ON CONFLICT DO NOTHING RETURNING place, night)
				INSERT INTO counts (place, night, people) SELECT place, night, 1 FROM new ON CONFLICT (place, night) DO UPDATE SET people = counts.people + 1`, l.Place, l.From, l.To, who)
			return err
		})
	})
	kit.On(s.bus, contract.HomeViewed, func(ctx context.Context, e kit.Event, l contract.Seen) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO views (home_id, day, n) VALUES ($1, $2, 1) ON CONFLICT (home_id, day) DO UPDATE SET n = views.n + 1`, l.HomeID, day.Of(e.At))
			return err
		})
	})
	return s.bus.Listen(ctx)
}

// market is everything needed to judge the prices of homes.
type market struct {
	today day.Day
	homes []contract.Home
	busy  map[string]map[day.Day]bool
	looks map[string]map[day.Day]int
}

func (s *Service) market(ctx context.Context, q kit.Q) (market, error) {
	m := market{today: day.Today(), busy: map[string]map[day.Day]bool{}, looks: map[string]map[day.Day]int{}}
	raw, err := kit.Values[json.RawMessage](ctx, q, `SELECT body FROM homes ORDER BY id`)
	if err != nil {
		return m, err
	}
	for _, r := range raw {
		var h contract.Home
		if err := json.Unmarshal(r, &h); err != nil {
			return m, err
		}
		if h.Live {
			m.homes = append(m.homes, h)
		}
	}
	type trip struct {
		HomeID   string
		From, To day.Day
	}
	trips, err := kit.All[trip](ctx, q, `SELECT home_id, from_day AS "from", to_day AS "to" FROM busy WHERE to_day > $1`, m.today)
	if err != nil {
		return m, err
	}
	for _, t := range trips {
		if m.busy[t.HomeID] == nil {
			m.busy[t.HomeID] = map[day.Day]bool{}
		}
		for _, d := range t.From.Nights(t.To) {
			m.busy[t.HomeID][d] = true
		}
	}
	type count struct {
		Place  string
		Night  day.Day
		People int
	}
	counts, err := kit.All[count](ctx, q, `SELECT place, night, people FROM counts WHERE night >= $1`, m.today)
	for _, c := range counts {
		if m.looks[c.Place] == nil {
			m.looks[c.Place] = map[day.Day]int{}
		}
		m.looks[c.Place][c.Night] = c.People
	}
	return m, err
}

func (m market) nights(h contract.Home) []contract.DemandDay {
	others := m.like(h)
	out := make([]contract.DemandDay, 0, ahead)
	for _, d := range m.today.Nights(m.today.Add(ahead)) {
		prices := make([]int, len(others))
		for i, o := range others {
			prices[i] = o.Price.Night(d)
		}
		out = append(out, contract.DemandDay{Day: d, Searches: m.looks[h.Place][d], Price: h.Price.Night(d), Others: advice.Middle(prices), Booked: m.busy[h.ID][d]})
	}
	return out
}

// like finds homes in the same town with about the same number of guests, or else all others there.
func (m market) like(h contract.Home) []contract.Home {
	town := slices.DeleteFunc(slices.Clone(m.homes), func(o contract.Home) bool { return o.ID == h.ID || o.Place != h.Place })
	size := slices.DeleteFunc(slices.Clone(town), func(o contract.Home) bool { return o.Guests*2 < h.Guests || o.Guests > h.Guests*2 })
	if len(size) > 0 {
		return size
	}
	return town
}

func (m market) usual(place string) int {
	n := []int{}
	for _, d := range m.today.Nights(m.today.Add(ahead)) {
		n = append(n, m.looks[place][d])
	}
	return advice.Middle(n)
}

func (m market) tips(h contract.Home) []advice.Tip {
	days := m.nights(h)
	nights, prices := make([]advice.Night, len(days)), []int{}
	for i, d := range days {
		nights[i] = advice.Night{Day: d.Day, Price: d.Price, Searches: d.Searches, Booked: d.Booked}
		prices = append(prices, d.Others)
	}
	return advice.Find(nights, m.usual(h.Place), advice.Middle(prices), h.Place)
}

// Tick looks at every home again. A tip that no longer fits goes away, a new one is told to the host.
func (s *Service) Tick(ctx context.Context) error {
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error { return s.think(ctx, tx, true) })
}

const adviceColumns = `id, home_id, host_id, home, photo, from_day AS "from", to_day AS "to", price AS now, better, why, state`

func (s *Service) think(ctx context.Context, tx pgx.Tx, aloud bool) error {
	m, err := s.market(ctx, tx)
	if err != nil {
		return err
	}
	old, err := kit.All[contract.Advice](ctx, tx, `SELECT `+adviceColumns+` FROM advice WHERE to_day > $1`, m.today)
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	for _, h := range m.homes {
		for _, t := range m.tips(h) {
			// Something about these nights was said already: refresh it, or stay quiet when the host has decided.
			i := slices.IndexFunc(old, func(a contract.Advice) bool { return a.HomeID == h.ID && a.From < t.To && a.To > t.From })
			if i >= 0 {
				if a := old[i]; a.State == "OPEN" && !keep[a.ID] {
					keep[a.ID] = true
					if a.From != t.From || a.To != t.To || a.Better != t.Better || a.Now != t.Now || a.Why != t.Why {
						if _, err := tx.Exec(ctx, `UPDATE advice SET from_day = $2, to_day = $3, price = $4, better = $5, why = $6 WHERE id = $1`, a.ID, t.From, t.To, t.Now, t.Better, t.Why); err != nil {
							return err
						}
					}
				}
				continue
			}
			a := contract.Advice{ID: kit.ID("adv"), HomeID: h.ID, HostID: h.HostID, Home: h.Title, From: t.From, To: t.To, Now: t.Now, Better: t.Better, Why: t.Why, State: "OPEN"}
			if len(h.Photos) > 0 {
				a.Photo = h.Photos[0].URL
			}
			if _, err := tx.Exec(ctx, `INSERT INTO advice (id, home_id, host_id, home, photo, from_day, to_day, price, better, why) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, a.ID, a.HomeID, a.HostID, a.Home, a.Photo, a.From, a.To, a.Now, a.Better, a.Why); err != nil {
				return err
			}
			if aloud {
				if err := s.bus.Emit(ctx, tx, contract.AdviceMade, a.HomeID, a); err != nil {
					return err
				}
			}
		}
	}
	for _, a := range old {
		if a.State == "OPEN" && !keep[a.ID] {
			if _, err := tx.Exec(ctx, `DELETE FROM advice WHERE id = $1`, a.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

type ByID struct {
	ID string `json:"id"`
}

func (s *Service) demand(ctx context.Context, in ByID) (contract.Demand, error) {
	m, err := s.market(ctx, s.db)
	if err != nil {
		return contract.Demand{}, err
	}
	i := slices.IndexFunc(m.homes, func(h contract.Home) bool { return h.ID == in.ID && h.HostID == kit.Who(ctx).ID })
	if i < 0 {
		return contract.Demand{}, kit.Missing("This home")
	}
	out := contract.Demand{Days: m.nights(m.homes[i]), Usual: m.usual(m.homes[i].Place)}
	out.Views, err = kit.All[contract.Views](ctx, s.db, `SELECT d::date AS day, coalesce(v.n, 0) AS count FROM generate_series($2::date - 13, $2::date, interval '1 day') d LEFT JOIN views v ON v.home_id = $1 AND v.day = d::date ORDER BY d`, in.ID, m.today)
	return out, err
}

func (s *Service) list(ctx context.Context, _ kit.None) ([]contract.Advice, error) {
	return kit.All[contract.Advice](ctx, s.db, `SELECT `+adviceColumns+` FROM advice WHERE host_id = $1 AND state = 'OPEN' AND from_day >= $2 ORDER BY abs(better - price) * (to_day - from_day) DESC LIMIT 12`, kit.Who(ctx).ID, day.Today())
}

type Decide struct {
	ID  string `json:"id"`
	Yes bool   `json:"yes"`
}

func (s *Service) decide(ctx context.Context, in Decide) (kit.Done, error) {
	state := "DROPPED"
	if in.Yes {
		state = "TAKEN"
	}
	return kit.OK, kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		a, err := kit.One[contract.Advice](ctx, tx, "This advice", `UPDATE advice SET state = $3 WHERE id = $1 AND host_id = $2 AND state = 'OPEN' RETURNING `+adviceColumns, in.ID, kit.Who(ctx).ID, state)
		if err != nil || !in.Yes {
			return err
		}
		return s.bus.Emit(ctx, tx, contract.AdviceTaken, a.HomeID, a)
	})
}

func (s *Service) trends(ctx context.Context, _ kit.None) ([]contract.Trend, error) {
	m, err := s.market(ctx, s.db)
	if err != nil {
		return nil, err
	}
	out := []contract.Trend{}
	for place, looks := range m.looks {
		best := contract.Trend{Place: place}
		for _, d := range m.today.Nights(m.today.Add(30)) {
			if n := (looks[d] + looks[d.Add(1)] + looks[d.Add(2)]) / 3; n > best.Searches {
				best.Searches, best.From, best.To = n, d, d.Add(3)
			}
		}
		if best.Searches > 0 {
			out = append(out, best)
		}
	}
	slices.SortFunc(out, func(a, b contract.Trend) int { return b.Searches - a.Searches })
	return out[:min(6, len(out))], nil
}

// Seed writes the made-up searches, once.
func (s *Service) Seed(ctx context.Context) error {
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM counts`); err != nil || n > 0 {
		return err
	}
	w := sample.Now()
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		put := func(sql string, args ...any) error { _, err := tx.Exec(ctx, sql, args...); return err }
		for i, h := range sample.Homes(w.Today) {
			if err := put(`INSERT INTO homes (id, body) VALUES ($1, $2) ON CONFLICT DO NOTHING`, h.ID, h); err != nil {
				return err
			}
			for d := range 14 {
				if err := put(`INSERT INTO views (home_id, day, n) VALUES ($1, $2, $3)`, h.ID, w.Today.Add(d-13), 9+(i*7+d*5)%17+d/2); err != nil {
					return err
				}
			}
		}
		for _, t := range w.Trips {
			if t.State == contract.Finished {
				continue
			}
			if err := put(`INSERT INTO busy (trip_id, home_id, from_day, to_day) VALUES ($1, $2, $3, $4)`, t.ID, t.HomeID, t.From, t.To); err != nil {
				return err
			}
		}
		for _, l := range w.Looks {
			if err := put(`INSERT INTO counts (place, night, people) VALUES ($1, $2, $3)`, l.Place, l.Night, l.People); err != nil {
				return err
			}
		}
		return s.think(ctx, tx, false)
	})
}

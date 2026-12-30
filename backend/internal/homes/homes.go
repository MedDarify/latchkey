// Package homes keeps the homes: what they are like, what they cost, what
// guests say about them, and the lists people save them in.
package homes

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"latchkey/internal/contract"
	"latchkey/internal/kit"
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
		kit.Get("/towns", kit.Public, "Homes", "The towns with homes", s.towns),
		kit.Get("/homes", kit.Public, "Homes", "Search homes. With dates, only free ones and their whole price", s.search),
		kit.Get("/wish", kit.Public, "Homes", "Turn a sentence into filters", s.wish),
		kit.Get("/homes/:id", kit.Public, "Homes", "One home with its host", s.home),
		kit.Get("/homes/:id/reviews", kit.Public, "Homes", "What guests say", s.reviews),
		kit.Post("/homes/:id/reviews", kit.Any, "Homes", "Write a review after a stay", s.review),
		kit.Get("/photos/:id", kit.Public, "Homes", "A photo a host sent", s.photo),

		kit.Get("/lists", kit.Any, "Lists", "My lists and the ones friends share with me", s.lists),
		kit.Post("/lists", kit.Any, "Lists", "Start a list", s.addList),
		kit.Get("/lists/:id", kit.Any, "Lists", "One list with all votes", s.list),
		kit.Delete("/lists/:id", kit.Any, "Lists", "Delete my list, or leave the list of a friend", s.dropList),
		kit.Post("/lists/:id/homes", kit.Any, "Lists", "Save a home, or take it out", s.keep),
		kit.Post("/lists/:id/votes", kit.Any, "Lists", "Vote for a home, against it, or take the vote back", s.vote),
		kit.Get("/invites/:token", kit.Public, "Lists", "What is behind an invitation", s.invite),
		kit.Post("/invites/:token", kit.Any, "Lists", "Join the list of a friend", s.join),

		kit.Get("/host/homes", kit.Host, "Hosting", "My homes", s.mine),
		kit.Post("/host/homes", kit.Host, "Hosting", "Add a home", s.add),
		kit.Put("/host/homes/:id", kit.Host, "Hosting", "Change a home", s.save),
		kit.Put("/host/homes/:id/price", kit.Host, "Hosting", "Set the price of some nights, or clear it with 0", s.setPrice),
		kit.Post("/photos", kit.Host, "Hosting", "Send a photo", s.addPhoto),
	}
}

// Listen keeps the copies up to date that this service needs from the others.
func (s *Service) Listen(ctx context.Context) error {
	kit.On(s.bus, contract.PersonSaved, func(ctx context.Context, e kit.Event, p contract.Person) error {
		_, err := s.db.Exec(ctx, `INSERT INTO people (id, body) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET body = excluded.body`, p.ID, p)
		return err
	})
	take := func(ctx context.Context, e kit.Event, t contract.Trip) error {
		_, err := s.db.Exec(ctx, `INSERT INTO busy (trip_id, home_id, from_day, to_day) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, t.ID, t.HomeID, t.From, t.To)
		return err
	}
	free := func(ctx context.Context, e kit.Event, t contract.Trip) error {
		_, err := s.db.Exec(ctx, `DELETE FROM busy WHERE trip_id = $1`, t.ID)
		return err
	}
	for _, name := range []string{contract.TripAsked, contract.TripHeld, contract.TripConfirmed, contract.NightsBlocked} {
		kit.On(s.bus, name, take)
	}
	for _, name := range []string{contract.TripDeclined, contract.TripExpired, contract.TripCancelled, contract.NightsOpened} {
		kit.On(s.bus, name, free)
	}
	kit.On(s.bus, contract.TripDone, func(ctx context.Context, e kit.Event, t contract.Trip) error {
		_, err := s.db.Exec(ctx, `INSERT INTO stays (trip_id, home_id, guest_id, until) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, t.ID, t.HomeID, t.GuestID, t.To)
		return err
	})
	kit.On(s.bus, contract.AdviceTaken, func(ctx context.Context, e kit.Event, a contract.Advice) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			_, err := s.price(ctx, tx, a.HomeID, a.HostID, a.From, a.To, a.Better)
			return err
		})
	})
	return s.bus.Listen(ctx)
}

const homeColumns = `id, host_id, title, kind, place, area, lat, lng, guests, bedrooms, beds, baths, about, photos, perks, facts, price, policy, ask, live, rating, reviews`

func (s *Service) one(ctx context.Context, q kit.Q, id string) (contract.Home, error) {
	return kit.One[contract.Home](ctx, q, "This home", `SELECT `+homeColumns+` FROM homes WHERE id = $1`, id)
}

func (s *Service) many(ctx context.Context, where string, args ...any) ([]contract.Home, error) {
	return kit.All[contract.Home](ctx, s.db, `SELECT `+homeColumns+` FROM homes `+where, args...)
}

func (s *Service) someone(ctx context.Context, id string) (contract.Person, error) {
	raw, err := kit.Value[json.RawMessage](ctx, s.db, `SELECT body FROM people WHERE id = $1`, id)
	p := contract.Person{ID: id, Name: "Host", Languages: []string{}}
	if err == nil && raw != nil {
		err = json.Unmarshal(raw, &p)
	}
	return p, err
}

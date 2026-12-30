package homes

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"latchkey/internal/contract"
	"latchkey/internal/core/price"
	"latchkey/internal/core/refund"
	"latchkey/internal/core/words"
	"latchkey/internal/day"
	"latchkey/internal/kit"
	"latchkey/internal/sample"
)

func (s *Service) mine(ctx context.Context, _ kit.None) ([]contract.Home, error) {
	return s.many(ctx, `WHERE host_id = $1 ORDER BY live DESC, made`, kit.Who(ctx).ID)
}

// Draft is what a host writes about a home.
type Draft struct {
	ID       string           `json:"id"`
	Title    string           `json:"title"`
	Kind     string           `json:"kind"`
	Place    string           `json:"place"`
	Area     string           `json:"area"`
	Lat      float64          `json:"lat"`
	Lng      float64          `json:"lng"`
	Guests   int              `json:"guests"`
	Bedrooms int              `json:"bedrooms"`
	Beds     int              `json:"beds"`
	Baths    int              `json:"baths"`
	About    string           `json:"about"`
	Photos   []contract.Photo `json:"photos"`
	Perks    []string         `json:"perks"`
	Facts    contract.Facts   `json:"facts"`
	Base     int              `json:"base"`
	Weekend  int              `json:"weekend"`
	Cleaning int              `json:"cleaning"`
	Min      int              `json:"min"`
	Policy   refund.Policy    `json:"policy"`
	Ask      bool             `json:"ask"`
	Live     bool             `json:"live"`
}

var kinds = []string{"RIAD", "HOUSE", "FLAT", "CAMP", "CABIN"}

func (d *Draft) check() error {
	d.Title, d.About, d.Area = strings.TrimSpace(d.Title), strings.TrimSpace(d.About), strings.TrimSpace(d.Area)
	town := slices.IndexFunc(Towns, func(t contract.Town) bool { return t.Name == d.Place })
	switch n := utf8.RuneCountInString(d.Title); {
	case n < 5 || n > 70:
		return kit.Wrong("title", "Write a title with 5 to 70 letters.")
	case !slices.Contains(kinds, d.Kind):
		return kit.Wrong("kind", "Choose what kind of home it is.")
	case town < 0:
		return kit.Wrong("place", "Choose a town.")
	case d.Guests < 1 || d.Guests > 16:
		return kit.Wrong("guests", "A home is for 1 to 16 guests.")
	case d.Bedrooms < 0 || d.Bedrooms > 12 || d.Beds < 1 || d.Beds > 20 || d.Baths < 0 || d.Baths > 12:
		return kit.Wrong("beds", "Check the number of rooms and beds.")
	case utf8.RuneCountInString(d.About) > 3000:
		return kit.Wrong("about", "This is longer than 3,000 letters.")
	case d.Base < 50_00 || d.Base > 100_000_00:
		return kit.Wrong("base", "A night costs 50 to 100,000 MAD.")
	case d.Weekend < 0 || d.Weekend > 100_000_00 || d.Cleaning < 0 || d.Cleaning > 10_000_00:
		return kit.Wrong("cleaning", "Check the other prices.")
	case d.Min < 1 || d.Min > 30:
		return kit.Wrong("min", "The shortest stay is 1 to 30 nights.")
	case !d.Policy.Valid():
		return kit.Wrong("policy", "Choose when guests get their money back.")
	case d.Facts.Wifi < 0 || d.Facts.Wifi > 10000 || d.Facts.Noise < 0 || d.Facts.Noise > 120 || d.Facts.Steps < 0 || d.Facts.Steps > 1000:
		return kit.Wrong("facts", "Check the measured numbers.")
	case d.Live && len(d.Photos) == 0:
		return kit.Wrong("photos", "Add a photo before guests can see the home.")
	case len(d.Photos) > 20:
		return kit.Wrong("photos", "Up to 20 photos.")
	}
	for _, p := range d.Photos {
		if !strings.HasPrefix(p.URL, "/homes/") && !strings.HasPrefix(p.URL, "/api/photos/") {
			return kit.Wrong("photos", "Send the photo here first.")
		}
	}
	if d.Lat == 0 && d.Lng == 0 {
		d.Lat, d.Lng = Towns[town].Lat, Towns[town].Lng
	}
	if d.Lat < 21 || d.Lat > 36.2 || d.Lng < -17.5 || d.Lng > -0.9 {
		return kit.Wrong("place", "This point is not in Morocco.")
	}
	d.Perks = slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(d.Perks))), func(p string) bool { return !words.Known(p) })
	if d.Perks == nil {
		d.Perks = []string{}
	}
	if d.Photos == nil {
		d.Photos = []contract.Photo{}
	}
	if d.Facts.Walks == nil {
		d.Facts.Walks = []contract.Walk{}
	}
	return nil
}

func (s *Service) add(ctx context.Context, in Draft) (contract.Home, error) {
	in.ID = kit.ID("hom")
	return s.write(ctx, in, `INSERT INTO homes (id, host_id, title, kind, place, area, lat, lng, guests, bedrooms, beds, baths, about, photos, perks, facts, price, policy, ask, live)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)`, price.Rule{})
}

func (s *Service) save(ctx context.Context, in Draft) (contract.Home, error) {
	old, err := s.owned(ctx, s.db, in.ID, kit.Who(ctx).ID)
	if err != nil {
		return old, err
	}
	in.Facts.Checked, in.Facts.Wrong = old.Facts.Checked, old.Facts.Wrong
	if in.Facts.Wifi != old.Facts.Wifi || in.Facts.Noise != old.Facts.Noise || in.Facts.Steps != old.Facts.Steps {
		in.Facts.Checked, in.Facts.Wrong = 0, 0 // new numbers: guests have to confirm them again
	}
	return s.write(ctx, in, `UPDATE homes SET title = $3, kind = $4, place = $5, area = $6, lat = $7, lng = $8, guests = $9, bedrooms = $10, beds = $11, baths = $12, about = $13, photos = $14, perks = $15, facts = $16, price = $17, policy = $18, ask = $19, live = $20
		WHERE id = $1 AND host_id = $2`, old.Price)
}

func (s *Service) write(ctx context.Context, d Draft, sql string, old price.Rule) (contract.Home, error) {
	if err := d.check(); err != nil {
		return contract.Home{}, err
	}
	rule := price.Rule{Base: d.Base, Weekend: d.Weekend, Cleaning: d.Cleaning, MinNights: d.Min, Special: old.Special}
	var out contract.Home
	err := kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, sql, d.ID, kit.Who(ctx).ID, d.Title, d.Kind, d.Place, d.Area, d.Lat, d.Lng, d.Guests, d.Bedrooms, d.Beds, d.Baths, d.About, d.Photos, d.Perks, d.Facts, rule, d.Policy, d.Ask, d.Live); err != nil {
			return err
		}
		return s.tell(ctx, tx, d.ID, &out)
	})
	return out, err
}

// tell sends the whole home, so the other services never have to ask.
func (s *Service) tell(ctx context.Context, tx pgx.Tx, id string, out *contract.Home) (err error) {
	if *out, err = s.one(ctx, tx, id); err != nil {
		return err
	}
	return s.bus.Emit(ctx, tx, contract.HomeSaved, id, *out)
}

func (s *Service) owned(ctx context.Context, q kit.Q, id, host string) (contract.Home, error) {
	h, err := s.one(ctx, q, id)
	if err == nil && h.HostID != host {
		return h, kit.Missing("This home")
	}
	return h, err
}

type SetPrice struct {
	ID    string  `json:"id"`
	From  day.Day `json:"from"`
	To    day.Day `json:"to"` // the morning after the last night
	Price int     `json:"price"`
}

func (s *Service) setPrice(ctx context.Context, in SetPrice) (contract.Home, error) {
	if in.Price != 0 && (in.Price < 50_00 || in.Price > 100_000_00) {
		return contract.Home{}, kit.Wrong("price", "A night costs 50 to 100,000 MAD.")
	}
	var out contract.Home
	err := kit.Tx(ctx, s.db, func(tx pgx.Tx) (err error) {
		out, err = s.price(ctx, tx, in.ID, kit.Who(ctx).ID, in.From, in.To, in.Price)
		return err
	})
	return out, err
}

func (s *Service) price(ctx context.Context, tx pgx.Tx, id, host string, from, to day.Day, p int) (contract.Home, error) {
	if from == "" || to <= from || from.Until(to) > 366 {
		return contract.Home{}, kit.Wrong("from", "Choose the nights first.")
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM homes WHERE id = $1 FOR UPDATE`, id); err != nil {
		return contract.Home{}, err
	}
	h, err := s.owned(ctx, tx, id, host)
	if err != nil {
		return h, err
	}
	special, today := map[day.Day]int{}, day.Today()
	for d, v := range h.Price.Special {
		if d >= today {
			special[d] = v
		}
	}
	for _, d := range from.Nights(to) {
		if p == 0 {
			delete(special, d)
		} else {
			special[d] = p
		}
	}
	h.Price.Special = special
	if _, err := tx.Exec(ctx, `UPDATE homes SET price = $2 WHERE id = $1`, id, h.Price); err != nil {
		return h, err
	}
	return h, s.bus.Emit(ctx, tx, contract.HomeSaved, id, h)
}

// ---- Photos ----

type NewPhoto struct {
	Data []byte `json:"data"` // base64
}

const biggest = 5 << 20

func (s *Service) addPhoto(ctx context.Context, in NewPhoto) (contract.Photo, error) {
	kind := http.DetectContentType(in.Data)
	if kind != "image/jpeg" && kind != "image/png" && kind != "image/webp" {
		return contract.Photo{}, kit.Wrong("photo", "Send a JPG, PNG or WebP photo.")
	}
	if len(in.Data) > biggest {
		return contract.Photo{}, kit.Wrong("photo", "This photo is larger than 5 MB.")
	}
	id := kit.ID("pho")
	_, err := s.db.Exec(ctx, `INSERT INTO photos (id, owner, type, bytes) VALUES ($1, $2, $3, $4)`, id, kit.Who(ctx).ID, kind, in.Data)
	return contract.Photo{URL: "/api/photos/" + id}, err
}

func (s *Service) photo(ctx context.Context, in ByID) (kit.File, error) {
	return kit.One[kit.File](ctx, s.db, "This photo", `SELECT type, bytes FROM photos WHERE id = $1`, in.ID)
}

// Seed writes the made-up homes, reviews and lists, once.
func (s *Service) Seed(ctx context.Context) error {
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM homes`); err != nil || n > 0 {
		return err
	}
	w := sample.Now()
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		put := func(sql string, args ...any) error { _, err := tx.Exec(ctx, sql, args...); return err }
		for _, p := range sample.People() {
			raw, _ := json.Marshal(p.Person)
			if err := put(`INSERT INTO people (id, body) VALUES ($1, $2) ON CONFLICT DO NOTHING`, p.ID, json.RawMessage(raw)); err != nil {
				return err
			}
		}
		for i, h := range sample.Homes(w.Today) {
			if err := put(`INSERT INTO homes (`+homeColumns+`, made) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, 0, 0, now() + $21 * interval '1 ms')`,
				h.ID, h.HostID, h.Title, h.Kind, h.Place, h.Area, h.Lat, h.Lng, h.Guests, h.Bedrooms, h.Beds, h.Baths, h.About, h.Photos, h.Perks, h.Facts, h.Price, h.Policy, h.Ask, h.Live, i); err != nil {
				return err
			}
		}
		for _, t := range w.Trips {
			switch t.State {
			case contract.Held, contract.Asked, contract.Confirmed, contract.Blocked:
				if err := put(`INSERT INTO busy (trip_id, home_id, from_day, to_day) VALUES ($1, $2, $3, $4)`, t.ID, t.HomeID, t.From, t.To); err != nil {
					return err
				}
			case contract.Finished:
				if err := put(`INSERT INTO stays (trip_id, home_id, guest_id, until) VALUES ($1, $2, $3, $4)`, t.ID, t.HomeID, t.GuestID, t.To); err != nil {
					return err
				}
			}
		}
		for _, r := range w.Reviews {
			if err := put(`INSERT INTO reviews (id, home_id, trip_id, person_id, stars, text, facts_ok, at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, r.ID, r.HomeID, r.TripID, r.Person, r.Stars, r.Text, r.Right, r.At); err != nil {
				return err
			}
		}
		for _, l := range w.Lists {
			if err := put(`INSERT INTO lists (id, owner, name, token) VALUES ($1, $2, $3, $4)`, l.ID, l.Owner, l.Name, l.Token); err != nil {
				return err
			}
			for _, p := range l.People {
				if err := put(`INSERT INTO list_people (list_id, person_id) VALUES ($1, $2)`, l.ID, p); err != nil {
					return err
				}
			}
			for _, h := range l.Homes {
				if err := put(`INSERT INTO list_homes (list_id, home_id) VALUES ($1, $2)`, l.ID, h.Home); err != nil {
					return err
				}
				for p, yes := range h.Votes {
					if err := put(`INSERT INTO votes (list_id, home_id, person_id, yes) VALUES ($1, $2, $3, $4)`, l.ID, h.Home, p, yes); err != nil {
						return err
					}
				}
			}
		}
		ids, err := kit.Values[string](ctx, tx, `SELECT id FROM homes ORDER BY made`)
		if err != nil {
			return err
		}
		for _, id := range ids {
			var h contract.Home
			if err := s.count(ctx, tx, id); err != nil {
				return err
			}
			if err := s.tell(ctx, tx, id, &h); err != nil {
				return err
			}
		}
		return nil
	})
}

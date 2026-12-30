package homes

import (
	"context"
	"math"
	"slices"
	"strings"

	"latchkey/internal/contract"
	"latchkey/internal/core/words"
	"latchkey/internal/day"
	"latchkey/internal/kit"
)

type Search struct {
	Place  string   `json:"place"`
	From   day.Day  `json:"from"`
	To     day.Day  `json:"to"`
	Guests int      `json:"guests"`
	Kind   string   `json:"kind"`
	Theme  string   `json:"theme"` // SEA, DESERT, MOUNTAINS, OLD_TOWN, POOL, WORK
	Perks  []string `json:"perks"`
	Min    int      `json:"min"` // price of a night, in centimes
	Max    int      `json:"max"`
	Rooms  int      `json:"rooms"`
	Wifi   int      `json:"wifi"`  // at least
	Noise  int      `json:"noise"` // at most
	Steps  bool     `json:"steps"` // no steps at all
	Loved  bool     `json:"loved"`
	Sort   string   `json:"sort"` // BEST, PRICE, RATING, QUIET
	North  float64  `json:"north"`
	South  float64  `json:"south"`
	East   float64  `json:"east"`
	West   float64  `json:"west"`
}

const (
	lovedStars   = 4.85
	lovedReviews = 5
)

func loved(h contract.Home) bool { return h.Rating >= lovedStars && h.Reviews >= lovedReviews }

func card(h contract.Home, from, to day.Day) contract.Card {
	c := contract.Card{ID: h.ID, Title: h.Title, Kind: h.Kind, Place: h.Place, Area: h.Area, Lat: h.Lat, Lng: h.Lng, Photos: h.Photos, Guests: h.Guests, Bedrooms: h.Bedrooms, Perks: h.Perks, Facts: h.Facts, Rating: h.Rating, Reviews: h.Reviews, Night: h.Price.Base, Loved: loved(h), Ask: h.Ask}
	if from != "" && to > from {
		q := h.Price.Quote(from, to)
		c.Total, c.Nights = q.Total, len(q.Nights)
		c.Night = (q.Stay - q.Discount) / len(q.Nights)
	}
	return c
}

var themes = map[string]string{
	"SEA":       `(place IN ('Essaouira', 'Taghazout') OR 'SEA_VIEW' = ANY(perks))`,
	"DESERT":    `place = 'Merzouga'`,
	"MOUNTAINS": `place IN ('Imlil', 'Ifrane', 'Chefchaouen')`,
	"OLD_TOWN":  `kind = 'RIAD'`,
	"POOL":      `'POOL' = ANY(perks)`,
	"WORK":      `(facts->>'wifi')::int >= 50 AND (facts->>'desk')::boolean`,
}

func (s *Service) search(ctx context.Context, in Search) (contract.Results, error) {
	none := contract.Results{Homes: []contract.Card{}, Bars: []int{}}
	dates := in.From != "" && in.To > in.From
	if dates && (in.From < day.Today() || in.From.Until(in.To) > 90) {
		return none, kit.Wrong("from", "Choose dates from today on, for up to 90 nights.")
	}
	where, args := []string{"live"}, []any{}
	and := func(sql string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(sql, "?", "$"+itoa(len(args))))
	}
	if in.Place != "" {
		and("place = ?", in.Place)
	}
	if in.Kind != "" {
		and("kind = ANY(string_to_array(?, ','))", in.Kind)
	}
	if t := themes[in.Theme]; t != "" {
		where = append(where, t)
	}
	if in.Guests > 0 {
		and("guests >= ?", in.Guests)
	}
	if in.Rooms > 0 {
		and("bedrooms >= ?", in.Rooms)
	}
	if len(in.Perks) > 0 {
		and("perks @> ?", in.Perks)
	}
	if in.Wifi > 0 {
		and("(facts->>'wifi')::int >= ?", in.Wifi)
	}
	if in.Noise > 0 {
		and("(facts->>'noise')::int <= ?", in.Noise)
	}
	if in.Steps {
		where = append(where, "(facts->>'steps')::int = 0")
	}
	if in.Loved {
		and("rating >= ?", lovedStars)
		and("reviews >= ?", lovedReviews)
	}
	if in.North > in.South {
		and("lat <= ?", in.North)
		and("lat >= ?", in.South)
		and("lng <= ?", in.East)
		and("lng >= ?", in.West)
	}
	if dates {
		and("(price->>'minNights')::int <= ?", in.From.Until(in.To))
		args = append(args, in.From, in.To)
		n := len(args)
		where = append(where, "NOT EXISTS (SELECT 1 FROM busy b WHERE b.home_id = homes.id AND b.to_day > $"+itoa(n-1)+" AND b.from_day < $"+itoa(n)+")")
	}
	// Special and weekend prices need the calendar, so the price is worked out here and not in SQL.
	found, err := s.many(ctx, "WHERE "+strings.Join(where, " AND ")+" ORDER BY rating DESC, reviews DESC LIMIT 400", args...)
	if err != nil {
		return none, err
	}
	cards := make([]contract.Card, 0, len(found))
	for _, h := range found {
		cards = append(cards, card(h, in.From, in.To))
	}
	out := contract.Results{}
	out.Low, out.High, out.Bars = bars(cards)
	cards = slices.DeleteFunc(cards, func(c contract.Card) bool { return c.Night < in.Min || in.Max > 0 && c.Night > in.Max })
	switch in.Sort {
	case "PRICE":
		slices.SortStableFunc(cards, func(a, b contract.Card) int { return a.Night - b.Night })
	case "QUIET":
		slices.SortStableFunc(cards, func(a, b contract.Card) int { return a.Facts.Noise - b.Facts.Noise })
	case "RATING": // as it comes
	default:
		slices.SortStableFunc(cards, func(a, b contract.Card) int { return int(1000 * (score(b) - score(a))) })
	}
	out.Homes, out.Count = cards, len(cards)
	if in.Place != "" || dates {
		s.bus.Tell(ctx, contract.SearchMade, in.Place, contract.Seen{Person: kit.Who(ctx).ID, Place: in.Place, From: in.From, To: in.To, Guests: in.Guests})
	}
	return out, nil
}

// score mixes stars, how many people gave them, and how many facts were confirmed. New homes start in the middle.
func score(c contract.Card) float64 {
	n := float64(c.Reviews)
	stars := (c.Rating*n + 4.6*4) / (n + 4)
	return stars + math.Min(float64(c.Facts.Checked), 20)/100
}

func bars(cards []contract.Card) (low, high int, out []int) {
	out = make([]int, 24)
	if len(cards) == 0 {
		return 0, 0, out
	}
	low, high = cards[0].Night, cards[0].Night
	for _, c := range cards {
		low, high = min(low, c.Night), max(high, c.Night)
	}
	low, high = low/100_00*100_00, (high+99_99)/100_00*100_00
	for _, c := range cards {
		out[min((c.Night-low)*len(out)/max(high-low, 1), len(out)-1)]++
	}
	return low, high, out
}

type Wish struct {
	Text string `json:"text"`
}

func (s *Service) wish(_ context.Context, in Wish) (words.Wish, error) {
	return words.Read(in.Text, day.Today()), nil
}

// Towns, from the north to the desert. The lines are about the place, not about us.
var Towns = []contract.Town{
	{Name: "Marrakech", Local: "مراكش", Line: "Courtyards behind plain red walls", Photo: "/homes/green-door-1.webp", Lat: 31.6295, Lng: -7.9811},
	{Name: "Chefchaouen", Local: "شفشاون", Line: "A blue town on a hill", Photo: "/homes/blue-steps-1.webp", Lat: 35.1688, Lng: -5.2636},
	{Name: "Essaouira", Local: "الصويرة", Line: "White walls, wind and gulls", Photo: "/homes/blue-shutters-1.webp", Lat: 31.5085, Lng: -9.7595},
	{Name: "Fes", Local: "فاس", Line: "The oldest lanes of the country", Photo: "/homes/blue-tiles-1.webp", Lat: 34.0646, Lng: -4.9735},
	{Name: "Merzouga", Local: "مرزوكة", Line: "Tents at the foot of the dunes", Photo: "/homes/dune-camp-1.webp", Lat: 31.0802, Lng: -4.0134},
	{Name: "Taghazout", Local: "تغازوت", Line: "Boats, boards and long waves", Photo: "/homes/boat-beach-1.webp", Lat: 30.5449, Lng: -9.7110},
	{Name: "Imlil", Local: "إمليل", Line: "Walnut trees below Toubkal", Photo: "/homes/valley-house-1.webp", Lat: 31.1367, Lng: -7.9192},
	{Name: "Ifrane", Local: "إفران", Line: "Cedar forest, and snow in winter", Photo: "/homes/fire-cabin-1.webp", Lat: 33.5333, Lng: -5.1167},
	{Name: "Casablanca", Local: "الدار البيضاء", Line: "Art Deco streets by the ocean", Photo: "/homes/morning-flat-1.webp", Lat: 33.5731, Lng: -7.5898},
}

func (s *Service) towns(ctx context.Context, _ kit.None) ([]contract.Town, error) {
	type count struct {
		Place string
		Homes int
		Low   int
	}
	rows, err := kit.All[count](ctx, s.db, `SELECT place, count(*) AS homes, min((price->>'base')::int) AS low FROM homes WHERE live GROUP BY place`)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(Towns)
	for i := range out {
		for _, r := range rows {
			if r.Place == out[i].Name {
				out[i].Homes, out[i].From = r.Homes, r.Low
			}
		}
	}
	return slices.DeleteFunc(out, func(t contract.Town) bool { return t.Homes == 0 }), nil
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

type ByID struct {
	ID string `json:"id"`
}

func (s *Service) home(ctx context.Context, in ByID) (contract.HomePage, error) {
	h, err := s.one(ctx, s.db, in.ID)
	if err != nil {
		return contract.HomePage{}, err
	}
	me := kit.Who(ctx).ID
	if !h.Live && h.HostID != me {
		return contract.HomePage{}, kit.Missing("This home")
	}
	host, err := s.someone(ctx, h.HostID)
	if err != nil {
		return contract.HomePage{}, err
	}
	near, err := s.many(ctx, `WHERE live AND id <> $1 AND (place = $2 OR kind = $3) ORDER BY (place = $2) DESC, rating DESC LIMIT 4`, h.ID, h.Place, h.Kind)
	if err != nil {
		return contract.HomePage{}, err
	}
	out := contract.HomePage{Home: h, Host: host, Loved: loved(h), Similar: []contract.Card{}}
	for _, n := range near {
		out.Similar = append(out.Similar, card(n, "", ""))
	}
	if h.HostID != me {
		s.bus.Tell(ctx, contract.HomeViewed, h.ID, contract.Seen{Person: me, HomeID: h.ID, Place: h.Place})
	}
	return out, nil
}

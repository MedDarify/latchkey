package sample

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"latchkey/internal/contract"
	"latchkey/internal/core/price"
	"latchkey/internal/day"
)

type Review struct {
	ID, HomeID, TripID, Person string
	Stars                      int
	Text                       string
	Right                      bool
	At                         time.Time
}

type List struct {
	ID, Owner, Name, Token string
	People                 []string
	Homes                  []ListHome
}
type ListHome struct {
	Home  string
	Votes map[string]bool
}

type Thread struct {
	Guest, Home string
	Messages    []Message
}
type Message struct {
	From, Text string
	Auto       bool
	Ago        time.Duration
}

// Look is how many people searched for one night in one town.
type Look struct {
	Place  string
	Night  day.Day
	People int
}

type World struct {
	Now     time.Time
	Today   day.Day
	Trips   []contract.Trip
	Reviews []Review
	Lists   []List
	Threads []Thread
	Looks   []Look
}

const (
	Sara    = "per_sara"
	Youssef = "per_youssef"
	Adam    = "per_adam"
)

// Now makes the world as it looks today.
func Now() World { return At(time.Now()) }

func At(now time.Time) World {
	now = now.UTC().Truncate(time.Hour)
	w := World{Now: now, Today: day.Of(now)}
	names := map[string]string{}
	guests := []string{}
	for _, p := range People() {
		names[p.ID] = p.Name
		if !p.Host && p.ID != Sara && p.ID != Adam {
			guests = append(guests, p.ID)
		}
	}
	homes := map[string]contract.Home{}
	for _, h := range Homes(w.Today) {
		homes[h.ID] = h
	}

	// The trips the first two people see when they sign in.
	own := func(id, home, guest string, from, nights, people int, state contract.TripState, ago int, friends ...string) {
		h := homes[find(home).id()]
		t := trip(id, h, w.Today.Add(from), w.Today.Add(from+nights), people, state, now.AddDate(0, 0, -ago))
		if state != contract.Blocked {
			t.GuestID, t.Guest = guest, names[guest]
			t.Friends = append([]string{names[guest]}, friends...)
		}
		w.Trips = append(w.Trips, t)
	}
	own("trp_sara_past", "blue-steps", Sara, -34, 3, 2, contract.Finished, 60)
	own("trp_sara_now", "green-door", Sara, -1, 4, 3, contract.Confirmed, 20)
	own("trp_sara_dunes", "dune-camp", Sara, 31, 3, 4, contract.Confirmed, 6, names[Adam])
	own("trp_sara_split", "sea-loft", Sara, 52, 4, 4, contract.Held, 0, names[Adam], "Lina")
	until := now.Add(23 * time.Hour)
	w.Trips[len(w.Trips)-1].Until = &until
	own("trp_marta_ask", "sea-wall", "per_marta", 18, 3, 2, contract.Asked, 0)
	w.Trips[len(w.Trips)-1].Until = &until
	own("trp_adam_wave", "surf-house", Adam, -20, 4, 5, contract.Finished, 40)
	own("trp_block", "pink-door", "", 12, 4, 1, contract.Blocked, 3)
	w.Trips[len(w.Trips)-1].Why = "New paint on the roof"

	for i, h := range Homes(w.Today) {
		r := rand.New(rand.NewPCG(uint64(i+1), 2027))
		busy := func(from, to day.Day) bool {
			return slices.ContainsFunc(w.Trips, func(t contract.Trip) bool { return t.HomeID == h.ID && t.From < to && t.To > from })
		}
		for d, n := w.Today.Add(-170+r.IntN(9)), 0; d < w.Today.Add(95); n++ {
			gap := r.IntN(5)
			if d > w.Today {
				gap = 1 + r.IntN(4+w.Today.Until(d)/7) // the further away, the emptier
			}
			from := d.Add(gap)
			to := from.Add(h.Price.MinNights + r.IntN(4))
			d = to
			if busy(from, to) {
				continue
			}
			state := contract.Confirmed
			if to <= w.Today {
				state = contract.Finished
			}
			made := from.At(10).AddDate(0, 0, -5-r.IntN(40)).UTC()
			if made.After(now) {
				made = now.Add(-time.Duration(3+r.IntN(200)) * time.Hour)
			}
			t := trip(fmt.Sprintf("trp_%s_%02d", strings.TrimPrefix(h.ID, "hom_"), n), h, from, to, 1+r.IntN(h.Guests), state, made)
			t.GuestID = guests[r.IntN(len(guests))]
			t.Guest = names[t.GuestID]
			t.Friends = []string{t.Guest}
			w.Trips = append(w.Trips, t)
		}
		w.review(h, r)
	}

	w.Lists = []List{{ID: "lst_spring", Owner: Sara, Name: "Four days in spring", Token: "springwithadamandsara", People: []string{Sara, Adam}, Homes: []ListHome{
		{"hom_sea_wall", map[string]bool{Sara: true, Adam: true}},
		{"hom_boat_beach", map[string]bool{Sara: false, Adam: true}},
		{"hom_blue_view", map[string]bool{Sara: true}},
		{"hom_white_fountain", map[string]bool{}},
	}}, {ID: "lst_someday", Owner: Sara, Name: "Some day", Token: "somedaysomewheresara", People: []string{Sara}, Homes: []ListHome{{"hom_glass_cabin", nil}, {"hom_quiet_camp", nil}}}}

	w.Threads = []Thread{
		{Sara, "hom_green_door", []Message{
			{Sara, "Hello! We arrive by train at 17:40. Is that all right?", false, 76 * time.Hour},
			{Youssef, "Hello Sara, of course. The key works from 15:00, so come when you like. A taxi from the station takes ten minutes.", false, 75 * time.Hour},
			{Sara, "How fast is the wifi? I have one call on Friday.", false, 30 * time.Hour},
			{Youssef, "The wifi was measured at 62 Mbps, enough for video calls.", true, 30 * time.Hour},
			{Youssef, "The room beside the orange lamp is the quietest one for calls. Fatima asks if you want breakfast on the roof tomorrow?", false, 3 * time.Hour},
		}},
		{"per_marta", "hom_sea_wall", []Message{
			{"per_marta", "Hi Youssef, we are two and would love to hear the ocean at night. Is the back bedroom free of stairs?", false, 2 * time.Hour},
		}},
		{Sara, "hom_dune_camp", []Message{
			{Sara, "We are four, one of us does not eat meat. Is that a problem?", false, 120 * time.Hour},
			{"per_brahim", "Not at all. The vegetable tajine is the better one anyway.", false, 118 * time.Hour},
		}},
	}
	w.looks()
	return w
}

func trip(id string, h contract.Home, from, to day.Day, people int, state contract.TripState, made time.Time) contract.Trip {
	r := rand.New(rand.NewPCG(uint64(len(id)), uint64(id[len(id)-1])<<8|uint64(id[len(id)-2])))
	const letters = "23456789ABCDEFGHJKMNPQRSTVWXYZ"
	c := strings.ToUpper(h.Place[:3]) + "-"
	for range 4 {
		c += string(letters[r.IntN(len(letters))])
	}
	t := contract.Trip{ID: id, Code: c, HomeID: h.ID, HostID: h.HostID, Home: h.Title, Place: h.Place, Photo: h.Photos[0].URL, From: from, To: to, Guests: people, State: state, Policy: h.Policy, Friends: []string{}, Made: made, Price: price.Quote{Nights: []price.Night{}}}
	if state != contract.Blocked {
		t.Price = h.Price.Quote(from, to)
	}
	return t
}

// ---- What guests wrote ----

var general = []string{
	"Everything was as described, down to the number of steps.",
	"The host answered within minutes and was very kind.",
	"The door opened with the phone on the first try, no waiting for keys.",
	"Very clean, and the beds are excellent.",
	"We would come back tomorrow.",
	"The guide for the way to the door saved us, with all those lanes.",
	"The price was the price. No surprise at the end.",
	"We shared the bill between four people and nobody had to chase anybody.",
	"The host left dates and mint tea for us.",
	"My parents loved it, and they do not love much.",
	"Good pillows, warm water, everything works.",
	"Better than in the photos, and the photos are good.",
}

var special = map[string][]string{
	"RIAD": {
		"The courtyard is even more beautiful in the evening, when the lamps are on.",
		"Breakfast on the roof was the best part of every day.",
		"You close the door and the noise of the town is gone. We slept like stones.",
		"I counted eleven kinds of tiles before my coffee was cold.",
		"The location is perfect, five minutes from everything and still quiet.",
		"The msemen in the morning! I asked for the recipe and got it.",
	},
	"BLUE": {
		"Yes, the steps are many. The view is worth each of them.",
		"So quiet at night that we heard the river.",
		"Our terrace looked over the whole blue town at sunset.",
		"The host watered the flowers and never woke us once.",
		"Cold nights in January, but the blankets are thick and the stove is warm.",
	},
	"SEA": {
		"We fell asleep with the sound of the sea.",
		"The wind is strong in the afternoon, the house keeps it outside.",
		"Two minutes to the beach, we went before breakfast every day.",
		"The view from the terrace at sunset is hard to leave.",
		"Fish from the port, cooked in the kitchen, eaten on the roof. That is all I need.",
		"The wifi was good enough for calls, the desk is a real one.",
	},
	"DESERT": {
		"I have never seen so many stars in my life.",
		"The sunrise from the top of the dune was the best moment of our trip.",
		"Hot showers in the desert, I still do not understand how.",
		"Music at the fire until late, then complete silence.",
		"The tents are warm, with four blankets each. Take a hat for the morning.",
	},
	"MOUNTAIN": {
		"The fire was already burning when we arrived.",
		"Fresh air, thick blankets, and the best soup of my life.",
		"We walked from the door straight into the mountains.",
		"Snow in the morning, and the road was clear by ten as promised.",
		"So quiet that my ears needed a day to understand it.",
		"The view from the bed is better than a film.",
	},
	"FLAT": {
		"The fastest internet I had in Morocco, and a desk that does not wobble.",
		"Close to the tram, close to good coffee, and quiet at night.",
		"Morning sun in the living room, exactly as the host said.",
		"I worked here for a week and got more done than at home.",
		"The washing machine was a gift after two weeks of travel.",
	},
}

func subject(h contract.Home) string {
	switch h.Place {
	case "Chefchaouen":
		return "BLUE"
	case "Essaouira", "Taghazout":
		return "SEA"
	case "Merzouga":
		return "DESERT"
	case "Imlil", "Ifrane":
		return "MOUNTAIN"
	case "Casablanca":
		return "FLAT"
	}
	return "RIAD"
}

func (w *World) review(h contract.Home, r *rand.Rand) {
	own := special[subject(h)]
	a, b := r.Perm(len(own)), r.Perm(len(general))
	good := 78 + r.IntN(20) // percent of guests who give five stars
	n := 0
	for i := range w.Trips {
		t := &w.Trips[i]
		if t.HomeID != h.ID || t.State != contract.Finished || t.GuestID == Sara || r.IntN(100) < 25 {
			continue
		}
		text := own[a[n%len(a)]]
		if n < len(b) && (n%3 != 2 || n >= len(a)) {
			text += " " + general[b[n]]
		}
		if n >= len(a) && n < len(b) {
			text = general[b[n]]
		}
		if n >= len(b) {
			break
		}
		stars := 5
		if r.IntN(100) >= good {
			stars = 4 - r.IntN(5)/4
		}
		if stars == 3 {
			text = "Nice place, but we expected a little more for the price. " + own[a[n%len(a)]]
		}
		t.Reviewed = true
		w.Reviews = append(w.Reviews, Review{ID: "rev_" + strings.TrimPrefix(t.ID, "trp_"), HomeID: h.ID, TripID: t.ID, Person: t.GuestID, Stars: stars, Text: text, Right: stars > 3 || r.IntN(2) == 0, At: t.To.At(12 + r.IntN(9)).Add(time.Duration(r.IntN(60)) * time.Minute).UTC()})
		n++
	}
}

// ---- What people search ----

var heat = map[string]int{"Marrakech": 30, "Fes": 16, "Chefchaouen": 14, "Essaouira": 18, "Taghazout": 13, "Imlil": 8, "Ifrane": 10, "Merzouga": 12, "Casablanca": 15}

// looks fills the next 90 nights. Weekends are fuller, and every town has one week when everybody wants to come.
func (w *World) looks() {
	towns := []string{"Marrakech", "Fes", "Chefchaouen", "Essaouira", "Taghazout", "Imlil", "Ifrane", "Merzouga", "Casablanca"}
	for i, town := range towns {
		r := rand.New(rand.NewPCG(uint64(i), 77))
		peak := 17 + i*4%23
		for n := range 90 {
			d := w.Today.Add(n)
			p := heat[town] * (85 + r.IntN(30)) / 100
			if wd := d.Weekday(); wd == time.Friday || wd == time.Saturday {
				p = p * 13 / 10
			}
			if n >= peak && n < peak+5 {
				p = p * 24 / 10
			}
			if n > 60 {
				p = p * 6 / 10
			}
			w.Looks = append(w.Looks, Look{town, d, p})
		}
	}
}

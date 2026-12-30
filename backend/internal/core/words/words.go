// Package words understands a wish somebody types, like "quiet riad with a
// pool in Fes for 4 under 900". No AI: a list of words, a few numbers, and
// everything it understood is shown, so a person can correct it.
package words

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"latchkey/internal/day"
)

// Wish is what was understood.
type Wish struct {
	Place  string   `json:"place"`
	Kind   string   `json:"kind"`
	Guests int      `json:"guests"`
	Max    int      `json:"max"` // centimes for a night
	Perks  []string `json:"perks"`
	Quiet  bool     `json:"quiet"`
	Wifi   bool     `json:"wifi"`  // fast enough to work
	Steps  bool     `json:"steps"` // no stairs
	From   day.Day  `json:"from"`
	To     day.Day  `json:"to"`
	Heard  []string `json:"heard"` // in words, for the person
}

type entry struct {
	words []string
	value string
}

var places = []entry{
	{[]string{"marrakech", "marrakesh"}, "Marrakech"}, {[]string{"fes", "fez", "fès"}, "Fes"}, {[]string{"chefchaouen", "chaouen", "blue city", "blue town"}, "Chefchaouen"},
	{[]string{"essaouira", "mogador"}, "Essaouira"}, {[]string{"taghazout", "agadir"}, "Taghazout"}, {[]string{"imlil", "atlas", "toubkal"}, "Imlil"},
	{[]string{"ifrane", "azrou", "cedar"}, "Ifrane"}, {[]string{"merzouga", "sahara", "desert", "dunes"}, "Merzouga"}, {[]string{"casablanca", "casa"}, "Casablanca"},
}
var kinds = []entry{
	{[]string{"riad", "dar"}, "RIAD"}, {[]string{"cabin", "chalet", "lodge"}, "CABIN"}, {[]string{"tent", "camp", "bivouac"}, "CAMP"}, {[]string{"flat", "apartment", "studio"}, "FLAT"}, {[]string{"house", "villa"}, "HOUSE"},
}
var perks = []entry{
	{[]string{"pool", "swim"}, "POOL"}, {[]string{"parking", "car"}, "PARKING"}, {[]string{"kitchen", "cook"}, "KITCHEN"}, {[]string{"air conditioning", "aircon", "a/c"}, "AIRCON"},
	{[]string{"heating", "warm"}, "HEATING"}, {[]string{"washer", "washing machine", "laundry"}, "WASHER"}, {[]string{"terrace", "rooftop", "roof", "balcony"}, "TERRACE"}, {[]string{"breakfast"}, "BREAKFAST"},
	{[]string{"hammam", "spa"}, "HAMMAM"}, {[]string{"fireplace", "fire"}, "FIREPLACE"}, {[]string{"sea view", "ocean view", "by the sea", "near the sea", "see the sea"}, "SEA_VIEW"}, {[]string{"dog", "cat", "pet", "pets"}, "PETS"},
	{[]string{"baby", "crib", "cot"}, "CRIB"}, {[]string{"garden", "courtyard"}, "GARDEN"},
}
var numbers = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10}

var (
	gap      = regexp.MustCompile(`[^\p{L}\p{N}/']+`)
	forN     = regexp.MustCompile(`\b(?:for|we are|sleeps) (\w+)\b`)
	people   = regexp.MustCompile(`\b(\w+) (?:people|persons|guests|friends|adults)\b`)
	under    = regexp.MustCompile(`\b(?:under|below|less than|max|maximum|up to|at most) (\d{2,6})\b`)
	nights   = regexp.MustCompile(`\b(\w+) nights?\b`)
	monthOne = regexp.MustCompile(`\b(january|february|march|april|may|june|july|august|september|october|november|december)\b`)
)

func number(s string) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return numbers[s]
}

func has(text string, w string) bool { return strings.Contains(text, " "+w+" ") }

// Read understands one sentence.
func Read(text string, today day.Day) Wish {
	w := Wish{Perks: []string{}, Heard: []string{}}
	t := " " + strings.TrimSpace(gap.ReplaceAllString(strings.ToLower(text), " ")) + " "
	hear := func(s string) { w.Heard = append(w.Heard, s) }
	first := func(list []entry) string {
		for _, e := range list {
			if slices.ContainsFunc(e.words, func(s string) bool { return has(t, s) || has(t, s+"s") }) {
				return e.value
			}
		}
		return ""
	}
	if w.Place = first(places); w.Place != "" {
		hear(w.Place)
	}
	if w.Kind = first(kinds); w.Kind != "" {
		hear(map[string]string{"RIAD": "Riads", "CABIN": "Cabins", "CAMP": "Camps", "FLAT": "Flats", "HOUSE": "Houses"}[w.Kind])
	}
	for _, m := range [][]string{forN.FindStringSubmatch(t), people.FindStringSubmatch(t)} {
		if m != nil && !strings.Contains(t, " "+m[1]+" night") {
			if n := number(m[1]); n > 0 && n <= 16 {
				w.Guests = n
			}
		}
	}
	if has(t, "couple") || has(t, "honeymoon") {
		w.Guests = max(w.Guests, 2)
	}
	if w.Guests > 0 {
		hear(plural(w.Guests, "guest"))
	}
	if m := under.FindStringSubmatch(t); m != nil {
		w.Max = number(m[1]) * 100
		hear("Under " + m[1] + " MAD a night")
	}
	for _, p := range perks {
		if slices.ContainsFunc(p.words, func(s string) bool { return has(t, s) }) {
			w.Perks = append(w.Perks, p.value)
			hear(names[p.value])
		}
	}
	if has(t, "quiet") || has(t, "calm") || has(t, "silent") || has(t, "sleep well") {
		w.Quiet = true
		hear("Quiet at night")
	}
	if has(t, "work") || has(t, "wifi") || has(t, "internet") || has(t, "remote") {
		w.Wifi = true
		hear("Fast wifi")
	}
	if has(t, "no stairs") || has(t, "without stairs") || has(t, "wheelchair") || has(t, "ground floor") {
		w.Steps = true
		hear("No stairs")
	}
	w.when(t, today, hear)
	return w
}

func (w *Wish) when(t string, today day.Day, hear func(string)) {
	n := 0
	if m := nights.FindStringSubmatch(t); m != nil {
		if n = number(m[1]); n > 60 {
			n = 0
		}
	}
	switch {
	case has(t, "tonight"):
		w.From, w.To = today, today.Add(max(n, 1))
	case has(t, "tomorrow"):
		w.From, w.To = today.Add(1), today.Add(1+max(n, 1))
	case has(t, "weekend"):
		f := today
		for f.Weekday() != time.Friday {
			f = f.Add(1)
		}
		if has(t, "next") && today.Until(f) < 3 {
			f = f.Add(7)
		}
		w.From, w.To = f, f.Add(max(n, 2))
	default:
		m := monthOne.FindStringSubmatch(t)
		if m == nil || has(t, "may") && !strings.Contains(t, " in may ") {
			return
		}
		d, _ := time.Parse("January 2006", strings.ToUpper(m[1][:1])+m[1][1:]+" "+string(today)[:4])
		f := day.Day(d.Format("2006-01-02"))
		if f.Month() < today.Month() {
			d = d.AddDate(1, 0, 0)
			f = day.Day(d.Format("2006-01-02"))
		}
		f = max(f, today)
		if n == 0 {
			n = 3
		}
		w.From, w.To = f, f.Add(n)
	}
	hear(w.From.Text() + " to " + w.To.Text())
}

var names = map[string]string{"POOL": "Pool", "PARKING": "Parking", "KITCHEN": "Kitchen", "AIRCON": "Air conditioning", "HEATING": "Heating", "WASHER": "Washing machine", "TERRACE": "Terrace", "BREAKFAST": "Breakfast", "HAMMAM": "Hammam", "FIREPLACE": "Fireplace", "SEA_VIEW": "Sea view", "PETS": "Pets welcome", "CRIB": "Crib", "GARDEN": "Garden or courtyard"}

// Name of a perk in words.
func Name(perk string) string { return names[perk] }

// Known says whether a perk exists.
func Known(perk string) bool { _, ok := names[perk]; return ok }

func plural(n int, s string) string {
	if n == 1 {
		return "1 " + s
	}
	return strconv.Itoa(n) + " " + s + "s"
}

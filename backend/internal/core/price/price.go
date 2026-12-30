// Package price works out what a stay costs. All money is in centimes, so nothing gets lost by rounding.
package price

import (
	"slices"
	"time"

	"latchkey/internal/day"
)

// Rule is how one home asks for money.
type Rule struct {
	Base      int             `json:"base"`     // a normal night
	Weekend   int             `json:"weekend"`  // Friday and Saturday; 0 means the normal price
	Cleaning  int             `json:"cleaning"` // once for a stay
	MinNights int             `json:"minNights"`
	Special   map[day.Day]int `json:"special,omitempty"` // nights with their own price
}

type Night struct {
	Day   day.Day `json:"day"`
	Price int     `json:"price"`
}

// Quote is the whole price. There is nothing to add later.
type Quote struct {
	Nights   []Night `json:"nights"`
	Stay     int     `json:"stay"`     // all nights together
	Discount int     `json:"discount"` // for a long stay
	Percent  int     `json:"percent"`  // how much that is
	Cleaning int     `json:"cleaning"`
	Service  int     `json:"service"` // what Latchkey keeps
	Total    int     `json:"total"`
}

const (
	servicePercent = 8
	WeekPercent    = 8  // off from 7 nights
	MonthPercent   = 20 // off from 28 nights
)

func (r Rule) Night(d day.Day) int {
	if p, ok := r.Special[d]; ok {
		return p
	}
	if w := d.Weekday(); r.Weekend > 0 && (w == time.Friday || w == time.Saturday) {
		return r.Weekend
	}
	return r.Base
}

func percent(n, p int) int { return (n*p + 50) / 100 }

func (r Rule) Quote(from, to day.Day) Quote {
	q := Quote{Nights: []Night{}, Cleaning: r.Cleaning}
	for _, d := range from.Nights(to) {
		p := r.Night(d)
		q.Nights = append(q.Nights, Night{d, p})
		q.Stay += p
	}
	switch n := len(q.Nights); {
	case n >= 28:
		q.Percent = MonthPercent
	case n >= 7:
		q.Percent = WeekPercent
	}
	q.Discount = percent(q.Stay, q.Percent)
	q.Service = percent(q.Stay-q.Discount+q.Cleaning, servicePercent)
	q.Total = q.Stay - q.Discount + q.Cleaning + q.Service
	return q
}

// Host is what the host gets of a stay: everything except the part of Latchkey.
func (q Quote) Host() int { return q.Total - q.Service }

// Start is another first day for the same number of nights.
type Start struct {
	From  day.Day `json:"from"`
	To    day.Day `json:"to"`
	Total int     `json:"total"`
}

// Cheapest looks some days before and after a stay for the same number of nights that cost less.
// taken says which nights are gone. The cheapest comes first.
func (r Rule) Cheapest(from, to, today day.Day, around int, taken func(day.Day) bool) []Start {
	n, asked := from.Until(to), r.Quote(from, to).Total
	out := []Start{}
	for shift := -around; shift <= around; shift++ {
		f := from.Add(shift)
		if shift == 0 || f < today {
			continue
		}
		t := f.Add(n)
		if slices.ContainsFunc(f.Nights(t), taken) {
			continue
		}
		if total := r.Quote(f, t).Total; total < asked {
			out = append(out, Start{f, t, total})
		}
	}
	slices.SortStableFunc(out, func(a, b Start) int {
		if a.Total != b.Total {
			return a.Total - b.Total
		}
		return abs(from.Until(a.From)) - abs(from.Until(b.From))
	})
	return out
}

func abs(n int) int { return max(n, -n) }

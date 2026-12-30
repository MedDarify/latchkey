// Package advice looks for nights where a host asks too much or too little.
package advice

import (
	"fmt"
	"slices"

	"latchkey/internal/day"
)

// Night is what is known about one night of one home.
type Night struct {
	Day      day.Day
	Price    int
	Searches int // people who looked for this night in this town
	Booked   bool
}

// Tip is a better price for some nights in a row.
type Tip struct {
	From, To    day.Day // To is the morning after the last night
	Now, Better int
	Why         string
}

const (
	most  = 25 // percent up or down at once, so a price never jumps
	least = 5  // smaller changes are not worth reading
	round = 10_00
)

// Middle is the median: half of the homes ask less, half ask more.
func Middle(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	p := slices.Sorted(slices.Values(prices))
	if len(p)%2 == 1 {
		return p[len(p)/2]
	}
	return (p[len(p)/2-1] + p[len(p)/2]) / 2
}

// Find looks at the free nights and gives at most a few tips, the strongest first.
// usual is how many people search for a normal night, others the price of similar homes.
func Find(nights []Night, usual, others int, town string) []Tip {
	if usual <= 0 {
		return nil
	}
	better := func(n Night) (int, bool) {
		if n.Booked || n.Price <= 0 {
			return 0, false
		}
		heat := float64(n.Searches) / float64(usual)
		target := float64(n.Price)
		switch {
		case heat >= 1.6:
			target *= 1 + min((heat-1)*0.18, most/100.)
		case heat <= 0.5 && others > 0 && n.Price > others:
			target = max(float64(others), target*(1-most/100.))
		default:
			return 0, false
		}
		p := (int(target) + round/2) / round * round
		if change := (p - n.Price) * 100 / n.Price; change < least && change > -least {
			return 0, false
		}
		return p, true
	}
	out := []Tip{}
	for i := 0; i < len(nights); i++ {
		p, ok := better(nights[i])
		if !ok {
			continue
		}
		up, sum, now, search, j := p > nights[i].Price, p, nights[i].Price, nights[i].Searches, i+1
		for ; j < len(nights) && nights[j].Day == nights[j-1].Day.Add(1); j++ {
			q, ok := better(nights[j])
			if !ok || (q > nights[j].Price) != up {
				break
			}
			sum, now, search = sum+q, now+nights[j].Price, search+nights[j].Searches
		}
		n := j - i
		t := Tip{From: nights[i].Day, To: nights[j-1].Day.Add(1), Now: now / n, Better: (sum/n + round/2) / round * round}
		if up {
			t.Why = fmt.Sprintf("%d people looked for %s on these nights. On a normal night it is %d.", search/n, town, usual)
		} else {
			t.Why = fmt.Sprintf("Few people look for %s on these nights, and homes like yours ask about %d MAD.", town, others/100)
		}
		out = append(out, t)
		i = j - 1
	}
	slices.SortStableFunc(out, func(a, b Tip) int { return gain(b) - gain(a) })
	return out[:min(3, len(out))]
}

func gain(t Tip) int {
	d := t.Better - t.Now
	return max(d, -d) * t.From.Until(t.To)
}

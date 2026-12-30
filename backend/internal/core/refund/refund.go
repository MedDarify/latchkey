// Package refund says how much money comes back when a trip is cancelled.
package refund

// Policy is what a host promises.
type Policy string

const (
	Flexible Policy = "FLEXIBLE" // everything until 1 day before
	Medium   Policy = "MEDIUM"   // everything until 5 days before, then half
	Firm     Policy = "FIRM"     // everything until 14 days before, half until 7
)

func (p Policy) Valid() bool { return p == Flexible || p == Medium || p == Firm }

// Percent of the price that comes back when a guest cancels this many days before the first day.
func (p Policy) Percent(daysBefore int) int {
	switch p {
	case Flexible:
		if daysBefore >= 1 {
			return 100
		}
	case Medium:
		if daysBefore >= 5 {
			return 100
		}
		if daysBefore >= 0 {
			return 50
		}
	case Firm:
		if daysBefore >= 14 {
			return 100
		}
		if daysBefore >= 7 {
			return 50
		}
	}
	return 0
}

// Of a paid price. When the host cancels, the guest always gets everything back.
func Of(p Policy, paid, daysBefore int, byHost bool) int {
	if byHost {
		return paid
	}
	return paid * p.Percent(daysBefore) / 100
}

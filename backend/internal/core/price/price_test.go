package price

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"latchkey/internal/day"
)

var riad = Rule{Base: 800_00, Weekend: 1000_00, Cleaning: 150_00, MinNights: 2, Special: map[day.Day]int{"2027-03-10": 1500_00}}

func TestNights(t *testing.T) {
	assert.Equal(t, 800_00, riad.Night("2027-03-11"), "a Thursday")
	assert.Equal(t, 1000_00, riad.Night("2027-03-12"), "a Friday")
	assert.Equal(t, 1000_00, riad.Night("2027-03-13"), "a Saturday")
	assert.Equal(t, 800_00, riad.Night("2027-03-14"), "a Sunday")
	assert.Equal(t, 1500_00, riad.Night("2027-03-10"), "a night with its own price")
	assert.Equal(t, 500_00, Rule{Base: 500_00}.Night("2027-03-12"), "no weekend price")
}

func TestQuote(t *testing.T) {
	q := riad.Quote("2027-03-11", "2027-03-14")
	assert.Len(t, q.Nights, 3)
	assert.Equal(t, 2800_00, q.Stay)
	assert.Equal(t, 236_00, q.Service, "8% of stay and cleaning")
	assert.Equal(t, 3186_00, q.Total)
	assert.Equal(t, 2950_00, q.Host())
}

func TestLongStays(t *testing.T) {
	flat := Rule{Base: 100_00}
	assert.Zero(t, flat.Quote("2027-03-01", "2027-03-07").Discount, "6 nights")
	assert.Equal(t, 56_00, flat.Quote("2027-03-01", "2027-03-08").Discount, "7 nights, 8%")
	assert.Equal(t, 560_00, flat.Quote("2027-03-01", "2027-03-29").Discount, "28 nights, 20%")
}

func TestTheParts(t *testing.T) {
	for _, to := range []day.Day{"2027-03-12", "2027-03-15", "2027-03-20", "2027-04-30"} {
		q := riad.Quote("2027-03-11", to)
		sum := 0
		for _, n := range q.Nights {
			sum += n.Price
		}
		assert.Equal(t, sum, q.Stay)
		assert.Equal(t, q.Total, q.Stay-q.Discount+q.Cleaning+q.Service)
	}
}

func TestCheapest(t *testing.T) {
	taken := map[day.Day]bool{"2027-03-15": true}
	got := riad.Cheapest("2027-03-12", "2027-03-14", "2027-03-01", 4, func(d day.Day) bool { return taken[d] })
	if assert.NotEmpty(t, got) {
		assert.Equal(t, day.Day("2027-03-08"), got[0].From, "Monday and Tuesday, the nearest of the cheapest")
	}
	for _, s := range got {
		assert.Less(t, s.Total, riad.Quote("2027-03-12", "2027-03-14").Total)
		assert.NotContains(t, s.From.Nights(s.To), day.Day("2027-03-15"))
	}
	assert.Empty(t, Rule{Base: 1}.Cheapest("2027-03-12", "2027-03-14", "2027-03-12", 3, func(day.Day) bool { return false }), "every day costs the same")
}

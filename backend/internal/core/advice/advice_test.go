package advice

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"latchkey/internal/day"
)

func week(price int, searches ...int) []Night {
	out, d := []Night{}, day.Day("2027-03-01")
	for i, s := range searches {
		out = append(out, Night{Day: d.Add(i), Price: price, Searches: s})
	}
	return out
}

func TestMiddle(t *testing.T) {
	assert.Equal(t, 3, Middle([]int{9, 1, 3}))
	assert.Equal(t, 4, Middle([]int{9, 1, 3, 5}))
	assert.Zero(t, Middle(nil))
}

func TestBusyNights(t *testing.T) {
	got := Find(week(800_00, 10, 10, 30, 32, 10, 10), 10, 800_00, "Essaouira")
	if assert.Len(t, got, 1) {
		assert.Equal(t, day.Day("2027-03-03"), got[0].From)
		assert.Equal(t, day.Day("2027-03-05"), got[0].To)
		assert.Equal(t, 1000_00, got[0].Better, "never more than 25% at once")
		assert.Contains(t, got[0].Why, "31 people")
	}
}

func TestQuietNights(t *testing.T) {
	got := Find(week(1000_00, 2, 3, 2), 10, 850_00, "Fes")
	if assert.Len(t, got, 1) {
		assert.Equal(t, 850_00, got[0].Better)
	}
	assert.Empty(t, Find(week(800_00, 2, 3, 2), 10, 850_00, "Fes"), "already cheaper than the others")
}

func TestNothingToSay(t *testing.T) {
	assert.Empty(t, Find(week(800_00, 10, 12, 9), 10, 700_00, "Fes"))
	assert.Empty(t, Find(week(800_00, 90), 0, 700_00, "Fes"), "nobody searched yet")
	booked := week(800_00, 40, 40)
	booked[0].Booked, booked[1].Booked = true, true
	assert.Empty(t, Find(booked, 10, 800_00, "Fes"))
}

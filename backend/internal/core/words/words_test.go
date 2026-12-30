package words

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"latchkey/internal/day"
)

const today day.Day = "2027-01-04" // a Monday

func TestRead(t *testing.T) {
	w := Read("Quiet riad with a pool in Fes for 4 under 900", today)
	assert.Equal(t, "Fes", w.Place)
	assert.Equal(t, "RIAD", w.Kind)
	assert.Equal(t, 4, w.Guests)
	assert.Equal(t, 900_00, w.Max)
	assert.Equal(t, []string{"POOL"}, w.Perks)
	assert.True(t, w.Quiet)
	assert.Empty(t, w.From)
	assert.Equal(t, []string{"Fes", "Riads", "4 guests", "Under 900 MAD a night", "Pool", "Quiet at night"}, w.Heard)
}

func TestWords(t *testing.T) {
	for text, check := range map[string]func(Wish) bool{
		"a cabin with a fireplace for two":         func(w Wish) bool { return w.Kind == "CABIN" && w.Guests == 2 && w.Perks[0] == "FIREPLACE" },
		"six friends in the desert":                func(w Wish) bool { return w.Place == "Merzouga" && w.Guests == 6 },
		"somewhere to work with good wifi in casa": func(w Wish) bool { return w.Place == "Casablanca" && w.Wifi },
		"flat without stairs, sea view":            func(w Wish) bool { return w.Kind == "FLAT" && w.Steps && w.Perks[0] == "SEA_VIEW" },
		"Essaouira next weekend":                   func(w Wish) bool { return w.From == "2027-01-08" && w.To == "2027-01-10" },
		"tomorrow for 3 nights":                    func(w Wish) bool { return w.From == "2027-01-05" && w.To == "2027-01-08" && w.Guests == 0 },
		"tonight in Marrakesh":                     func(w Wish) bool { return w.From == today && w.To == "2027-01-05" && w.Place == "Marrakech" },
		"riads in march":                           func(w Wish) bool { return w.From == "2027-03-01" && w.Kind == "RIAD" },
		"I may come with my dog":                   func(w Wish) bool { return w.From == "" && w.Perks[0] == "PETS" },
		"5 nights in may":                          func(w Wish) bool { return w.From == "2027-05-01" && w.To == "2027-05-06" },
		"a sunset with a view":                     func(w Wish) bool { return len(w.Heard) == 0 },
		"":                                         func(w Wish) bool { return len(w.Heard) == 0 },
	} {
		assert.True(t, check(Read(text, today)), "%q: %+v", text, Read(text, today))
	}
	assert.Equal(t, day.Day("2028-01-01"), Read("in january", "2027-02-10").From, "a month that is over means next year")
}

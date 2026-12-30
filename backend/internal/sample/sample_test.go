package sample

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"latchkey/internal/contract"
	"latchkey/internal/core/words"
	"latchkey/internal/day"
)

var now = time.Date(2027, 1, 4, 11, 20, 0, 0, time.UTC)

func TestHomes(t *testing.T) {
	ids := map[string]bool{}
	for _, h := range Homes(day.Of(now)) {
		assert.False(t, ids[h.ID], h.ID)
		ids[h.ID] = true
		assert.Len(t, h.Photos, 5)
		for _, p := range h.Photos {
			assert.FileExists(t, "../../../frontend/public"+p.URL)
			assert.NotEmpty(t, p.Alt)
		}
		for _, p := range h.Perks {
			assert.True(t, words.Known(p), p)
		}
		for _, w := range h.Facts.Walks {
			assert.Positive(t, w.Minutes, "%s: %s", h.ID, w.To)
		}
		assert.True(t, h.Policy.Valid())
		assert.LessOrEqual(t, h.Price.MinNights, 3)
		assert.NotEmpty(t, Guide(h).Steps)
	}
	_, err := os.Stat("../../../docs/PHOTOS.md")
	assert.NoError(t, err)
}

func TestWorld(t *testing.T) {
	w := At(now)
	assert.Equal(t, w, At(now.Add(20*time.Minute)), "the same in every service")
	people := map[string]bool{"": true}
	for _, p := range People() {
		people[p.ID] = true
	}
	ids, codes := map[string]bool{}, 0
	for i, a := range w.Trips {
		assert.False(t, ids[a.ID], a.ID)
		ids[a.ID] = true
		codes += len(a.Code)
		assert.True(t, people[a.GuestID])
		assert.Less(t, a.From, a.To)
		if a.State == contract.Finished {
			assert.LessOrEqual(t, a.To, w.Today)
		}
		for _, b := range w.Trips[i+1:] {
			assert.False(t, a.HomeID == b.HomeID && a.From < b.To && b.From < a.To, "%s and %s want the same night", a.ID, b.ID)
		}
	}
	assert.Equal(t, 8*len(w.Trips), codes)
	assert.Greater(t, len(w.Trips), 500)
	for _, r := range w.Reviews {
		assert.True(t, ids[r.TripID])
		assert.True(t, r.At.Before(now.Add(24*time.Hour)))
	}
	assert.Greater(t, len(w.Reviews), 180)
	for _, h := range Homes(w.Today) {
		n := 0
		for _, r := range w.Reviews {
			if r.HomeID == h.ID {
				n++
			}
		}
		assert.Greater(t, n, 3, h.ID)
	}
	free := 0
	for d := range slices.Values(w.Today.Nights(w.Today.Add(60))) {
		if !slices.ContainsFunc(w.Trips, func(t contract.Trip) bool { return t.HomeID == "hom_green_door" && t.From <= d && t.To > d }) {
			free++
		}
	}
	assert.Greater(t, free, 15, "guests can still book")
	assert.Len(t, w.Looks, 9*90)
}

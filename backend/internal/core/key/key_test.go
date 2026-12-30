package key

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var now = time.Date(2027, 3, 14, 15, 2, 0, 0, time.UTC)

func TestCode(t *testing.T) {
	c, until := Code("s", "trp_1", now)
	assert.Regexp(t, `^\d{6}$`, c)
	assert.Equal(t, time.Date(2027, 3, 14, 15, 5, 0, 0, time.UTC), until)
	assert.True(t, Fits("s", "trp_1", c, now))
	assert.True(t, Fits("s", "trp_1", c, now.Add(5*time.Minute)), "a moment later")
	assert.False(t, Fits("s", "trp_1", c, now.Add(11*time.Minute)), "too old")
	assert.False(t, Fits("s", "trp_2", c, now), "another trip")
	assert.False(t, Fits("x", "trp_1", c, now), "another secret")
	assert.False(t, Fits("s", "trp_1", "", now))
}

func TestState(t *testing.T) {
	in, out := now.Add(time.Hour), now.Add(48*time.Hour)
	assert.Equal(t, Early, At(now, in, out))
	assert.Equal(t, Ready, At(in, in, out))
	assert.Equal(t, Over, At(out, in, out))
}

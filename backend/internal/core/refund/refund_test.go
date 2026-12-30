package refund

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOf(t *testing.T) {
	for _, c := range []struct {
		p    Policy
		days int
		want int
	}{{Flexible, 1, 1000}, {Flexible, 0, 0}, {Medium, 5, 1000}, {Medium, 4, 500}, {Medium, 0, 500}, {Medium, -1, 0}, {Firm, 14, 1000}, {Firm, 13, 500}, {Firm, 7, 500}, {Firm, 6, 0}, {"?", 90, 0}} {
		assert.Equal(t, c.want, Of(c.p, 1000, c.days, false), "%s, %d days before", c.p, c.days)
		assert.Equal(t, 1000, Of(c.p, 1000, c.days, true), "the host cancels")
	}
}

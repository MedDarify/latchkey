package money

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCharge(t *testing.T) {
	now := time.Date(2027, 3, 14, 0, 0, 0, 0, time.UTC)
	good := Card{Number: "4242 4242 4242 4242", Month: 3, Year: 2027, Code: "123"}
	last, err := charge(good, now)
	assert.NoError(t, err)
	assert.Equal(t, "4242", last)
	for name, change := range map[string]func(*Card){
		"Check the card number.":                              func(c *Card) { c.Number = "4242 4242 4242 4241" },
		"This card has ended.":                                func(c *Card) { c.Month = 2 },
		"The code has 3 or 4 digits.":                         func(c *Card) { c.Code = "12a" },
		"The bank said no to this card. Nothing was charged.": func(c *Card) { c.Number = "4000000000000002" },
	} {
		bad := good
		change(&bad)
		_, err := charge(bad, now)
		assert.EqualError(t, err, name)
	}
	assert.False(t, luhn("42x2"))
}

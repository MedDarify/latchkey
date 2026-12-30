package money

import (
	"strings"
	"time"

	"latchkey/internal/kit"
)

// charge plays the bank. 4242 4242 4242 4242 always works, 4000 0000 0000 0002 is always turned down.
// It gives back the last four digits; the number itself is not kept anywhere.
func charge(c Card, now time.Time) (string, error) {
	n := strings.NewReplacer(" ", "", "-", "").Replace(c.Number)
	if len(n) < 13 || len(n) > 19 || !luhn(n) {
		return "", kit.Wrong("number", "Check the card number.")
	}
	if c.Month < 1 || c.Month > 12 || c.Year > now.Year()+20 || time.Date(c.Year, time.Month(c.Month)+1, 1, 0, 0, 0, 0, time.UTC).Before(now) {
		return "", kit.Wrong("month", "This card has ended.")
	}
	if len(c.Code) < 3 || len(c.Code) > 4 || strings.Trim(c.Code, "0123456789") != "" {
		return "", kit.Wrong("code", "The code has 3 or 4 digits.")
	}
	if strings.HasSuffix(n, "0002") {
		return "", kit.Wrong("number", "The bank said no to this card. Nothing was charged.")
	}
	return n[len(n)-4:], nil
}

// luhn finds typing mistakes: every card number follows this rule.
func luhn(n string) bool {
	sum := 0
	for i := range n {
		d := int(n[len(n)-1-i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		if i%2 == 1 {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return sum%10 == 0
}

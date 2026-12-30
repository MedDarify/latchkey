// Package split shares a price between friends.
package split

import "errors"

// Even gives everybody the same. Centimes that are left over go to the first ones, so the sum is exact.
func Even(total, people int) []int {
	out := make([]int, people)
	for i := range out {
		out[i] = total / people
		if i < total%people {
			out[i]++
		}
	}
	return out
}

var (
	ErrSum   = errors.New("the parts do not add up to the price")
	ErrSmall = errors.New("every part has to be more than zero")
)

// Check looks at parts a person wrote down.
func Check(total int, parts []int) error {
	sum := 0
	for _, p := range parts {
		if p <= 0 {
			return ErrSmall
		}
		sum += p
	}
	if sum != total {
		return ErrSum
	}
	return nil
}

// Back shares a refund by what everybody paid. The sum is exact, and nobody gets more than they paid.
func Back(refund int, paid []int) []int {
	total := 0
	for _, p := range paid {
		total += p
	}
	out := make([]int, len(paid))
	if total == 0 {
		return out
	}
	refund = min(refund, total)
	left := refund
	for i, p := range paid {
		out[i] = refund * p / total
		left -= out[i]
	}
	for i := 0; left > 0; i = (i + 1) % len(paid) {
		if out[i] < paid[i] {
			out[i]++
			left--
		}
	}
	return out
}

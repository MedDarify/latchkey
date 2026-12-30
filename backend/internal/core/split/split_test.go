package split

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func sum(n []int) (s int) {
	for _, v := range n {
		s += v
	}
	return
}

func TestEven(t *testing.T) {
	assert.Equal(t, []int{33334, 33333, 33333}, Even(100000, 3))
	assert.Equal(t, []int{500}, Even(500, 1))
	for total := 1; total < 2000; total += 7 {
		for people := 1; people <= 9; people++ {
			assert.Equal(t, total, sum(Even(total, people)))
		}
	}
}

func TestCheck(t *testing.T) {
	assert.NoError(t, Check(1000, []int{400, 600}))
	assert.ErrorIs(t, Check(1000, []int{400, 500}), ErrSum)
	assert.ErrorIs(t, Check(1000, []int{0, 1000}), ErrSmall)
	assert.ErrorIs(t, Check(1000, []int{-100, 1100}), ErrSmall)
}

func TestBack(t *testing.T) {
	assert.Equal(t, []int{250, 250}, Back(500, []int{500, 500}))
	assert.Equal(t, []int{0, 0}, Back(0, []int{500, 500}))
	assert.Equal(t, []int{500, 300}, Back(9999, []int{500, 300}), "never more than was paid")
	assert.Equal(t, []int{0, 0}, Back(10, []int{0, 0}))
	for refund := 0; refund <= 1000; refund += 13 {
		got := Back(refund, []int{334, 333, 333})
		assert.Equal(t, refund, sum(got))
		for i, p := range []int{334, 333, 333} {
			assert.LessOrEqual(t, got[i], p)
		}
	}
}

// Package key makes the code for a door. The lock and the phone work it out on
// their own from the same secret and the clock, so the lock needs no internet.
package key

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"time"
)

// Life is how long one code works.
const Life = 5 * time.Minute

// State of a key at some moment.
type State string

const (
	Early State = "EARLY" // the stay has not begun
	Ready State = "READY"
	Over  State = "OVER"
)

func At(now, opens, closes time.Time) State {
	switch {
	case now.Before(opens):
		return Early
	case !now.Before(closes):
		return Over
	}
	return Ready
}

// Code is six digits for one trip, and the moment they stop working.
func Code(secret, trip string, now time.Time) (string, time.Time) {
	step := now.Unix() / int64(Life.Seconds())
	return code(secret, trip, step), time.Unix((step+1)*int64(Life.Seconds()), 0).UTC()
}

// Fits says whether a code opens the door now. The code before counts too, because typing takes a moment.
func Fits(secret, trip, typed string, now time.Time) bool {
	step := now.Unix() / int64(Life.Seconds())
	return hmac.Equal([]byte(typed), []byte(code(secret, trip, step))) || hmac.Equal([]byte(typed), []byte(code(secret, trip, step-1)))
}

func code(secret, trip string, step int64) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(trip))
	_ = binary.Write(m, binary.BigEndian, step)
	sum := m.Sum(nil)
	at := sum[len(sum)-1] & 0xf // the way of RFC 4226: the last byte says where to read
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[at:at+4])&0x7fffffff)%1_000_000)
}

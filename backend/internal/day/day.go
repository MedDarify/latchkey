// Package day is a calendar day without a clock. A night belongs to the day it begins on.
package day

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Day looks like 2027-03-14, so days compare and sort as text.
type Day string

const form = "2006-01-02"

// Zone is the clock of every home: they are all in Morocco, which keeps GMT all year since 20 September 2026.
// It is written here, because older time zone files still add an hour.
var Zone = time.UTC

func Of(t time.Time) Day { return Day(t.In(Zone).Format(form)) }
func Today() Day         { return Of(time.Now()) }

func Parse(s string) (Day, error) {
	t, err := time.Parse(form, s)
	if err != nil {
		return "", fmt.Errorf("%q is not a day", s)
	}
	return Day(t.Format(form)), nil
}

func (d Day) time() time.Time { t, _ := time.Parse(form, string(d)); return t }

func (d Day) Add(n int) Day { return Day(d.time().AddDate(0, 0, n).Format(form)) }

// Until counts the nights between two days.
func (d Day) Until(o Day) int { return int(o.time().Sub(d.time()).Hours() / 24) }

func (d Day) Weekday() time.Weekday { return d.time().Weekday() }
func (d Day) Month() string         { return string(d)[:7] }

// At is the moment a clock in Morocco shows this hour on this day.
func (d Day) At(hour int) time.Time {
	t := d.time()
	return time.Date(t.Year(), t.Month(), t.Day(), hour, 0, 0, 0, Zone)
}

// Text is how a person says it: 14 March.
func (d Day) Text() string { return d.time().Format("2 January") }

// Nights lists every night from d until the morning of o.
func (d Day) Nights(o Day) []Day {
	out := make([]Day, 0, max(0, d.Until(o)))
	for n := d; n < o; n = n.Add(1) {
		out = append(out, n)
	}
	return out
}

func (d *Day) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		*d = ""
		return nil
	}
	v, err := Parse(string(b))
	*d = v
	return err
}

// ScanDate and DateValue let a "date" column hold a Day.
func (d *Day) ScanDate(v pgtype.Date) error {
	*d = ""
	if v.Valid {
		*d = Day(v.Time.Format(form))
	}
	return nil
}
func (d Day) DateValue() (pgtype.Date, error) {
	if d == "" {
		return pgtype.Date{}, nil
	}
	return pgtype.Date{Time: d.time(), Valid: true}, nil
}

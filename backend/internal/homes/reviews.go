package homes

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"latchkey/internal/contract"
	"latchkey/internal/kit"
)

const reviewSQL = `SELECT r.id, r.home_id, r.trip_id, coalesce(p.body->>'name', 'Guest') AS person, coalesce(p.body->>'photo', '') AS photo, coalesce(p.body->>'town', '') AS town, r.stars, r.text, r.facts_ok AS "right", r.at
	FROM reviews r LEFT JOIN people p ON p.id = r.person_id `

func (s *Service) reviews(ctx context.Context, in ByID) (contract.Reviews, error) {
	out := contract.Reviews{Stars: make([]int, 5), Words: []contract.Word{}}
	var err error
	if out.Reviews, err = kit.All[contract.Review](ctx, s.db, reviewSQL+`WHERE r.home_id = $1 ORDER BY r.at DESC LIMIT 200`, in.ID); err != nil {
		return out, err
	}
	for _, r := range out.Reviews {
		out.Stars[r.Stars-1]++
	}
	out.Words = topics(out.Reviews)
	return out, nil
}

// What people talk about. Each subject has the words that belong to it.
var subjects = []struct{ name, words string }{
	{"Host", `host|welcom\w*|helpful|kind`}, {"Quiet", `quiet|silen\w*|calm|slept|sleep`}, {"Breakfast", `breakfast|pancakes|msemen|coffee`}, {"Location", `location|minutes|walk|close|near`},
	{"Clean", `clean|spotless`}, {"View", `view|sunset|sunrise|stars|dunes|ocean|sea`}, {"Pool", `pool|swim\w*`}, {"Wifi", `wifi|internet|calls`}, {"Bed", `beds?|mattress|pillows?`}, {"Courtyard", `courtyard|garden|tiles?`}, {"Terrace", `terrace|roof\w*|balcony`}, {"Warm", `fire\w*|warm|blankets?|heating`},
}

func topics(list []contract.Review) []contract.Word {
	out := []contract.Word{}
	for _, t := range subjects {
		re, n := regexp.MustCompile(`(?i)\b(?:`+t.words+`)\b`), 0
		for _, r := range list {
			if re.MatchString(r.Text) {
				n++
			}
		}
		if n >= 2 {
			out = append(out, contract.Word{Word: t.name, Count: n})
		}
	}
	slices.SortStableFunc(out, func(a, b contract.Word) int { return b.Count - a.Count })
	return out[:min(6, len(out))]
}

type NewReview struct {
	ID     string `json:"id"`
	TripID string `json:"tripId"`
	Stars  int    `json:"stars"`
	Text   string `json:"text"`
	Right  bool   `json:"right"`
}

func (s *Service) review(ctx context.Context, in NewReview) (contract.Review, error) {
	in.Text = strings.TrimSpace(in.Text)
	if in.Stars < 1 || in.Stars > 5 {
		return contract.Review{}, kit.Wrong("stars", "Give 1 to 5 stars.")
	}
	if n := utf8.RuneCountInString(in.Text); n < 10 || n > 1500 {
		return contract.Review{}, kit.Wrong("text", "Write 10 to 1,500 letters.")
	}
	me := kit.Who(ctx)
	if ok, err := kit.Value[bool](ctx, s.db, `SELECT true FROM stays WHERE trip_id = $1 AND home_id = $2 AND guest_id = $3`, in.TripID, in.ID, me.ID); err != nil || !ok {
		return contract.Review{}, orDenied(err, "You can write a review after your stay.")
	}
	var out contract.Review
	err := kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		id := kit.ID("rev")
		if _, err := tx.Exec(ctx, `INSERT INTO reviews (id, home_id, trip_id, person_id, stars, text, facts_ok) VALUES ($1, $2, $3, $4, $5, $6, $7)`, id, in.ID, in.TripID, me.ID, in.Stars, in.Text, in.Right); err != nil {
			return err
		}
		if err := s.count(ctx, tx, in.ID); err != nil {
			return err
		}
		h, err := s.one(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		if err := s.bus.Emit(ctx, tx, contract.HomeSaved, h.ID, h); err != nil {
			return err
		}
		if out, err = kit.One[contract.Review](ctx, tx, "This review", reviewSQL+`WHERE r.id = $1`, id); err != nil {
			return err
		}
		return s.bus.Emit(ctx, tx, contract.ReviewMade, in.ID, out)
	})
	if kit.Clash(err) {
		return out, kit.Taken("You already wrote a review for this stay.")
	}
	return out, err
}

// count puts the stars and the confirmed facts of all reviews on the home.
func (s *Service) count(ctx context.Context, tx pgx.Tx, home string) error {
	_, err := tx.Exec(ctx, `UPDATE homes h SET rating = r.stars, reviews = r.n, facts = facts || jsonb_build_object('checked', r.ok, 'wrong', r.n - r.ok)
		FROM (SELECT round(avg(stars), 2)::float8 AS stars, count(*)::int AS n, count(*) FILTER (WHERE facts_ok)::int AS ok FROM reviews WHERE home_id = $1) r WHERE h.id = $1 AND r.n > 0`, home)
	return err
}

func orDenied(err error, message string) error {
	if err != nil {
		return err
	}
	return kit.Denied(message)
}

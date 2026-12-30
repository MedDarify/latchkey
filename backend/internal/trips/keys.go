package trips

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"latchkey/internal/contract"
	"latchkey/internal/core/key"
	"latchkey/internal/kit"
)

func times(t contract.Trip) (opens, closes time.Time) { return t.From.At(arrive), t.To.At(leave) }

func (s *Service) keyOf(ctx context.Context, t contract.Trip, holder string, mine bool) (contract.Key, error) {
	opens, closes := times(t)
	now := time.Now()
	out := contract.Key{TripID: t.ID, Home: t.Home, Place: t.Place, Photo: t.Photo, Holder: holder, Mine: mine, Opens: opens, Closes: closes, State: key.At(now, opens, closes), Shares: []contract.KeyShare{}, Log: []contract.Opening{}}
	if t.State == contract.Cancelled {
		out.State = key.Over
	}
	h, err := homeOf(ctx, s.db, t.HomeID)
	if err != nil {
		return out, err
	}
	out.Area = h.Area
	if out.State == key.Ready {
		c, until := key.Code(s.secret, t.ID, now)
		out.Code, out.Until = c, &until
	}
	// The address and the wifi password are private until the day before.
	if out.State != key.Over && now.After(opens.Add(-24*time.Hour)) {
		g, err := s.guideOf(ctx, t.HomeID)
		if err != nil {
			return out, err
		}
		out.Guide = &g
	}
	if mine {
		if out.Shares, err = kit.All[contract.KeyShare](ctx, s.db, `SELECT token, name FROM key_shares WHERE trip_id = $1 ORDER BY made`, t.ID); err != nil {
			return out, err
		}
		out.Log, err = kit.All[contract.Opening](ctx, s.db, `SELECT trip_id, who, at FROM openings WHERE trip_id = $1 ORDER BY at DESC LIMIT 30`, t.ID)
	}
	return out, err
}

// booked finds a trip that is paid, for its guest only.
func (s *Service) booked(ctx context.Context, id string) (contract.Trip, error) {
	t, err := s.mineOrHosted(ctx, id)
	if err != nil {
		return t, err
	}
	if t.GuestID != kit.Who(ctx).ID {
		return t, kit.Denied("Only the guest has this key.")
	}
	if t.State != contract.Confirmed && t.State != contract.Finished {
		return t, kit.Taken("The key comes when the trip is paid.")
	}
	return t, nil
}

func (s *Service) key(ctx context.Context, in ByID) (contract.Key, error) {
	t, err := s.booked(ctx, in.ID)
	if err != nil {
		return contract.Key{}, err
	}
	return s.keyOf(ctx, t, t.Guest, true)
}

func (s *Service) open(ctx context.Context, in ByID) (contract.Key, error) {
	t, err := s.booked(ctx, in.ID)
	if err != nil {
		return contract.Key{}, err
	}
	if err := s.turn(ctx, t, t.Guest); err != nil {
		return contract.Key{}, err
	}
	return s.keyOf(ctx, t, t.Guest, true)
}

// turn opens the door and writes down who did it.
func (s *Service) turn(ctx context.Context, t contract.Trip, who string) error {
	opens, closes := times(t)
	switch key.At(time.Now(), opens, closes) {
	case key.Early:
		return kit.Taken("The key works from 15:00 on the day you arrive.")
	case key.Over:
		return kit.Taken("This key does not work any more. The stay is over.")
	}
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		// The row of the trip is locked, so only one of two friends at the door is the first.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM trips WHERE id = $1 FOR UPDATE`, t.ID); err != nil {
			return err
		}
		n, err := kit.Value[int](ctx, tx, `SELECT count(*) FROM openings WHERE trip_id = $1`, t.ID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO openings (trip_id, who) VALUES ($1, $2)`, t.ID, who); err != nil {
			return err
		}
		if n == 0 {
			if err := s.step(ctx, tx, t.ID, who+" opened the door for the first time"); err != nil {
				return err
			}
		}
		return s.bus.Emit(ctx, tx, contract.DoorOpened, t.ID, contract.Opening{TripID: t.ID, Who: who, At: time.Now().UTC(), First: n == 0, HostID: t.HostID, Home: t.Home})
	})
}

type NewShare struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Service) share(ctx context.Context, in NewShare) (contract.Key, error) {
	t, err := s.booked(ctx, in.ID)
	if err != nil {
		return contract.Key{}, err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 60 {
		return contract.Key{}, kit.Wrong("name", "Who is the key for?")
	}
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM key_shares WHERE trip_id = $1`, t.ID); err != nil || n >= t.Guests+4 {
		if err == nil {
			err = kit.Taken("There are enough keys for this trip.")
		}
		return contract.Key{}, err
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO key_shares (token, trip_id, name) VALUES ($1, $2, $3)`, kit.Token(20), t.ID, in.Name); err != nil {
		return contract.Key{}, err
	}
	return s.keyOf(ctx, t, t.Guest, true)
}

type OneShare struct {
	ID    string `json:"id"`
	Token string `json:"token"`
}

func (s *Service) unshare(ctx context.Context, in OneShare) (contract.Key, error) {
	t, err := s.booked(ctx, in.ID)
	if err != nil {
		return contract.Key{}, err
	}
	if _, err := s.db.Exec(ctx, `DELETE FROM key_shares WHERE token = $1 AND trip_id = $2`, in.Token, t.ID); err != nil {
		return contract.Key{}, err
	}
	return s.keyOf(ctx, t, t.Guest, true)
}

type ByToken struct {
	Token string `json:"token"`
}

func (s *Service) friend(ctx context.Context, token string) (contract.Trip, string, error) {
	type found struct {
		contract.Trip
		Holder string
	}
	f, err := kit.One[found](ctx, s.db, "This key", `SELECT `+columns+`, name AS holder FROM trips JOIN (SELECT trip_id, name FROM key_shares WHERE token = $1) k ON trip_id = id WHERE state IN ('CONFIRMED', 'DONE')`, token)
	return f.Trip, f.Holder, err
}

func (s *Service) friendKey(ctx context.Context, in ByToken) (contract.Key, error) {
	t, who, err := s.friend(ctx, in.Token)
	if err != nil {
		return contract.Key{}, err
	}
	return s.keyOf(ctx, t, who, false)
}

func (s *Service) friendOpen(ctx context.Context, in ByToken) (contract.Key, error) {
	t, who, err := s.friend(ctx, in.Token)
	if err != nil {
		return contract.Key{}, err
	}
	if err := s.turn(ctx, t, who); err != nil {
		return contract.Key{}, err
	}
	return s.keyOf(ctx, t, who, false)
}

// ---- The way to the door ----

func (s *Service) guideOf(ctx context.Context, home string) (contract.Guide, error) {
	g := contract.Guide{Steps: []string{}}
	raw, err := kit.Value[json.RawMessage](ctx, s.db, `SELECT body FROM guides WHERE home_id = $1`, home)
	if err == nil && raw != nil {
		err = json.Unmarshal(raw, &g)
	}
	return g, err
}

func (s *Service) guide(ctx context.Context, in ByID) (contract.Guide, error) {
	if _, err := s.own(ctx, in.ID); err != nil {
		return contract.Guide{}, err
	}
	return s.guideOf(ctx, in.ID)
}

type SetGuide struct {
	ID string `json:"id"`
	contract.Guide
}

func (s *Service) setGuide(ctx context.Context, in SetGuide) (contract.Guide, error) {
	if _, err := s.own(ctx, in.ID); err != nil {
		return contract.Guide{}, err
	}
	steps := []string{}
	for _, t := range in.Steps {
		if t = strings.TrimSpace(t); t != "" {
			steps = append(steps, t)
		}
	}
	if len(steps) > 12 {
		return contract.Guide{}, kit.Wrong("steps", "Up to 12 steps.")
	}
	in.Steps = steps
	_, err := s.db.Exec(ctx, `INSERT INTO guides (home_id, body) VALUES ($1, $2) ON CONFLICT (home_id) DO UPDATE SET body = excluded.body`, in.ID, in.Guide)
	return in.Guide, err
}

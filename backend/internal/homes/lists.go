package homes

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"latchkey/internal/contract"
	"latchkey/internal/kit"
)

type listRow struct{ ID, Owner, Name, Token string }

func (s *Service) lists(ctx context.Context, _ kit.None) ([]contract.List, error) {
	rows, err := kit.All[listRow](ctx, s.db, `SELECT l.id, l.owner, l.name, l.token FROM lists l JOIN list_people p ON p.list_id = l.id WHERE p.person_id = $1 ORDER BY l.made DESC`, kit.Who(ctx).ID)
	out := []contract.List{}
	for _, r := range rows {
		if err != nil {
			break
		}
		var l contract.List
		l, err = s.fill(ctx, r)
		out = append(out, l)
	}
	return out, err
}

func (s *Service) fill(ctx context.Context, r listRow) (contract.List, error) {
	out := contract.List{ID: r.ID, Name: r.Name, Token: r.Token, Mine: r.Owner == kit.Who(ctx).ID, People: []contract.Voter{}, Homes: []contract.ListHome{}}
	people, err := kit.Values[json.RawMessage](ctx, s.db, `SELECT coalesce(p.body, jsonb_build_object('id', l.person_id, 'name', 'Friend')) FROM list_people l LEFT JOIN people p ON p.id = l.person_id WHERE l.list_id = $1 ORDER BY l.person_id = $2 DESC, l.person_id`, r.ID, r.Owner)
	if err != nil {
		return out, err
	}
	for _, raw := range people {
		var v contract.Voter
		if err := json.Unmarshal(raw, &v); err != nil {
			return out, err
		}
		out.People = append(out.People, v)
	}
	homes, err := s.many(ctx, `JOIN list_homes lh ON lh.home_id = homes.id WHERE lh.list_id = $1 ORDER BY lh.made`, r.ID)
	if err != nil {
		return out, err
	}
	type vote struct {
		HomeID   string
		PersonID string
		Yes      bool
	}
	votes, err := kit.All[vote](ctx, s.db, `SELECT home_id, person_id, yes FROM votes WHERE list_id = $1 ORDER BY person_id`, r.ID)
	if err != nil {
		return out, err
	}
	for _, h := range homes {
		lh := contract.ListHome{Card: card(h, "", ""), Yes: []string{}, No: []string{}}
		for _, v := range votes {
			if v.HomeID != h.ID {
				continue
			}
			if v.Yes {
				lh.Yes = append(lh.Yes, v.PersonID)
			} else {
				lh.No = append(lh.No, v.PersonID)
			}
		}
		out.Homes = append(out.Homes, lh)
	}
	return out, nil
}

// open finds a list this person belongs to.
func (s *Service) open(ctx context.Context, id string) (listRow, error) {
	return kit.One[listRow](ctx, s.db, "This list", `SELECT l.id, l.owner, l.name, l.token FROM lists l JOIN list_people p ON p.list_id = l.id WHERE l.id = $1 AND p.person_id = $2`, id, kit.Who(ctx).ID)
}

func (s *Service) list(ctx context.Context, in ByID) (contract.List, error) {
	r, err := s.open(ctx, in.ID)
	if err != nil {
		return contract.List{}, err
	}
	return s.fill(ctx, r)
}

type NewList struct {
	Name   string `json:"name"`
	HomeID string `json:"homeId"` // the first home, if there is one
}

func (s *Service) addList(ctx context.Context, in NewList) (contract.List, error) {
	in.Name = strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 60 {
		return contract.List{}, kit.Wrong("name", "Give the list a name, up to 60 letters.")
	}
	r := listRow{ID: kit.ID("lst"), Owner: kit.Who(ctx).ID, Name: in.Name, Token: kit.Token(16)}
	err := kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO lists (id, owner, name, token) VALUES ($1, $2, $3, $4)`, r.ID, r.Owner, r.Name, r.Token); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO list_people (list_id, person_id) VALUES ($1, $2)`, r.ID, r.Owner); err != nil {
			return err
		}
		if in.HomeID != "" {
			_, err := tx.Exec(ctx, `INSERT INTO list_homes (list_id, home_id) SELECT $1, id FROM homes WHERE id = $2`, r.ID, in.HomeID)
			return err
		}
		return nil
	})
	if err != nil {
		return contract.List{}, err
	}
	return s.fill(ctx, r)
}

func (s *Service) dropList(ctx context.Context, in ByID) (kit.Done, error) {
	r, err := s.open(ctx, in.ID)
	if err != nil {
		return kit.Done{}, err
	}
	if me := kit.Who(ctx).ID; r.Owner == me {
		_, err = s.db.Exec(ctx, `DELETE FROM lists WHERE id = $1`, r.ID)
	} else if _, err = s.db.Exec(ctx, `DELETE FROM votes WHERE list_id = $1 AND person_id = $2`, r.ID, me); err == nil {
		_, err = s.db.Exec(ctx, `DELETE FROM list_people WHERE list_id = $1 AND person_id = $2`, r.ID, me)
	}
	return kit.OK, err
}

type Keep struct {
	ID     string `json:"id"`
	HomeID string `json:"homeId"`
	On     bool   `json:"on"`
}

func (s *Service) keep(ctx context.Context, in Keep) (contract.List, error) {
	r, err := s.open(ctx, in.ID)
	if err != nil {
		return contract.List{}, err
	}
	if in.On {
		_, err = s.db.Exec(ctx, `INSERT INTO list_homes (list_id, home_id) SELECT $1, id FROM homes WHERE id = $2 ON CONFLICT DO NOTHING`, r.ID, in.HomeID)
	} else {
		_, err = s.db.Exec(ctx, `DELETE FROM list_homes WHERE list_id = $1 AND home_id = $2`, r.ID, in.HomeID)
	}
	if err != nil {
		return contract.List{}, err
	}
	return s.fill(ctx, r)
}

type Vote struct {
	ID     string `json:"id"`
	HomeID string `json:"homeId"`
	Yes    *bool  `json:"yes"` // null takes the vote back
}

func (s *Service) vote(ctx context.Context, in Vote) (contract.List, error) {
	r, err := s.open(ctx, in.ID)
	if err != nil {
		return contract.List{}, err
	}
	if in.Yes == nil {
		_, err = s.db.Exec(ctx, `DELETE FROM votes WHERE list_id = $1 AND home_id = $2 AND person_id = $3`, r.ID, in.HomeID, kit.Who(ctx).ID)
	} else {
		_, err = s.db.Exec(ctx, `INSERT INTO votes (list_id, home_id, person_id, yes) SELECT list_id, home_id, $3, $4 FROM list_homes WHERE list_id = $1 AND home_id = $2
			ON CONFLICT (list_id, home_id, person_id) DO UPDATE SET yes = excluded.yes`, r.ID, in.HomeID, kit.Who(ctx).ID, *in.Yes)
	}
	if err != nil {
		return contract.List{}, err
	}
	return s.fill(ctx, r)
}

type ByToken struct {
	Token string `json:"token"`
}

func (s *Service) behind(ctx context.Context, token string) (listRow, error) {
	return kit.One[listRow](ctx, s.db, "This invitation", `SELECT id, owner, name, token FROM lists WHERE token = $1`, token)
}

func (s *Service) invite(ctx context.Context, in ByToken) (contract.List, error) {
	r, err := s.behind(ctx, in.Token)
	if err != nil {
		return contract.List{}, err
	}
	return s.fill(ctx, r)
}

func (s *Service) join(ctx context.Context, in ByToken) (contract.List, error) {
	r, err := s.behind(ctx, in.Token)
	if err != nil {
		return contract.List{}, err
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO list_people (list_id, person_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, r.ID, kit.Who(ctx).ID); err != nil {
		return contract.List{}, err
	}
	return s.fill(ctx, r)
}

// Package post carries messages between guests and hosts, answers the simple
// questions itself, and tells people what happened to their trips.
package post

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"latchkey/internal/contract"
	"latchkey/internal/core/answers"
	"latchkey/internal/kit"
	"latchkey/internal/sample"
)

//go:embed sql/*.sql
var files embed.FS

func SQL() fs.FS { f, _ := fs.Sub(files, "sql"); return f }

type Service struct {
	db  *pgxpool.Pool
	bus *kit.Bus
}

func New(db *pgxpool.Pool, bus *kit.Bus) *Service { return &Service{db, bus} }

func (s *Service) Routes() []kit.Route {
	return []kit.Route{
		kit.Get("/threads", kit.Any, "Messages", "My conversations", s.threads),
		kit.Post("/threads", kit.Any, "Messages", "Write to the host of a home", s.start),
		kit.Get("/threads/:id", kit.Any, "Messages", "One conversation. Opening it marks it as read", s.thread),
		kit.Post("/threads/:id", kit.Any, "Messages", "Answer", s.reply),
		kit.Get("/homes/:id/answer", kit.Public, "Messages", "Ask a home. The answer comes from its facts, or stays empty", s.ask),
		kit.Get("/notices", kit.Any, "Messages", "What happened", s.notices),
		kit.Post("/notices/read", kit.Any, "Messages", "I have seen them", s.seen),
	}
}

func home(ctx context.Context, q kit.Q, id string) (contract.Home, error) {
	var h contract.Home
	raw, err := kit.Value[json.RawMessage](ctx, q, `SELECT body FROM homes WHERE id = $1`, id)
	if err == nil && raw == nil {
		err = kit.Missing("This home")
	}
	if err == nil {
		err = json.Unmarshal(raw, &h)
	}
	return h, err
}

const threadSQL = `SELECT t.id, t.home_id, coalesce(h.body->>'title', 'A home') AS home, coalesce(h.body->'photos'->0->>'url', '') AS photo,
		jsonb_build_object('id', w.id, 'name', coalesce(w.body->>'name', 'Guest'), 'photo', coalesce(w.body->>'photo', '')) AS "with",
		coalesce(m.text, '') AS last, coalesce(m.at, t.made) AS at, (SELECT count(*)::int FROM messages u WHERE u.thread_id = t.id AND u.receiver = $1 AND NOT u.read) AS unread
	FROM threads t LEFT JOIN homes h ON h.id = t.home_id LEFT JOIN people w ON w.id = CASE WHEN t.guest_id = $1 THEN t.host_id ELSE t.guest_id END
	LEFT JOIN LATERAL (SELECT text, at FROM messages WHERE thread_id = t.id ORDER BY at DESC LIMIT 1) m ON true WHERE $1 IN (t.guest_id, t.host_id) `

func (s *Service) threads(ctx context.Context, _ kit.None) ([]contract.Thread, error) {
	return kit.All[contract.Thread](ctx, s.db, threadSQL+`ORDER BY at DESC LIMIT 200`, kit.Who(ctx).ID)
}

type ByID struct {
	ID string `json:"id"`
}

func (s *Service) thread(ctx context.Context, in ByID) (contract.ThreadPage, error) {
	me := kit.Who(ctx).ID
	t, err := kit.One[contract.Thread](ctx, s.db, "This conversation", threadSQL+`AND t.id = $2`, me, in.ID)
	if err != nil {
		return contract.ThreadPage{}, err
	}
	if t.Unread > 0 {
		if _, err := s.db.Exec(ctx, `UPDATE messages SET read = true WHERE thread_id = $1 AND receiver = $2 AND NOT read`, in.ID, me); err != nil {
			return contract.ThreadPage{}, err
		}
		t.Unread = 0
	}
	out := contract.ThreadPage{Thread: t}
	out.Messages, err = kit.All[contract.Message](ctx, s.db, `SELECT * FROM (SELECT id, thread_id, sender AS "from", receiver AS "to", text, auto, at FROM messages WHERE thread_id = $1 ORDER BY at DESC LIMIT 200) m ORDER BY at`, in.ID)
	return out, err
}

type Start struct {
	HomeID string `json:"homeId"`
	Text   string `json:"text"`
}

func (s *Service) start(ctx context.Context, in Start) (contract.ThreadPage, error) {
	h, err := home(ctx, s.db, in.HomeID)
	if err != nil {
		return contract.ThreadPage{}, err
	}
	me := kit.Who(ctx).ID
	if h.HostID == me {
		return contract.ThreadPage{}, kit.Wrong("", "This is your own home.")
	}
	id, err := kit.Value[string](ctx, s.db, `INSERT INTO threads (id, home_id, guest_id, host_id) VALUES ($1, $2, $3, $4) ON CONFLICT (home_id, guest_id) DO UPDATE SET host_id = excluded.host_id RETURNING id`, kit.ID("thr"), h.ID, me, h.HostID)
	if err != nil {
		return contract.ThreadPage{}, err
	}
	return s.reply(ctx, Reply{ID: id, Text: in.Text})
}

type Reply struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (s *Service) reply(ctx context.Context, in Reply) (contract.ThreadPage, error) {
	in.Text = strings.TrimSpace(in.Text)
	if n := utf8.RuneCountInString(in.Text); n < 1 || n > 2000 {
		return contract.ThreadPage{}, kit.Wrong("text", "Write up to 2,000 letters.")
	}
	me := kit.Who(ctx).ID
	type row struct{ HomeID, GuestID, HostID string }
	t, err := kit.One[row](ctx, s.db, "This conversation", `SELECT home_id, guest_id, host_id FROM threads WHERE id = $1 AND $2 IN (guest_id, host_id)`, in.ID, me)
	if err != nil {
		return contract.ThreadPage{}, err
	}
	to := t.HostID
	if me == t.HostID {
		to = t.GuestID
	}
	err = kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		if err := s.write(ctx, tx, contract.Message{ThreadID: in.ID, From: me, To: to, Text: in.Text}); err != nil {
			return err
		}
		if me != t.GuestID {
			return nil
		}
		h, err := home(ctx, tx, t.HomeID)
		if err != nil {
			return err
		}
		if a := answers.To(in.Text, h); a != "" {
			return s.write(ctx, tx, contract.Message{ThreadID: in.ID, From: t.HostID, To: me, Text: a, Auto: true})
		}
		return nil
	})
	if err != nil {
		return contract.ThreadPage{}, err
	}
	return s.thread(ctx, ByID{in.ID})
}

func (s *Service) write(ctx context.Context, tx pgx.Tx, m contract.Message) error {
	m.ID, m.At = kit.ID("msg"), time.Now().UTC()
	if _, err := tx.Exec(ctx, `INSERT INTO messages (id, thread_id, sender, receiver, text, auto, at) VALUES ($1, $2, $3, $4, $5, $6, $7)`, m.ID, m.ThreadID, m.From, m.To, m.Text, m.Auto, m.At); err != nil {
		return err
	}
	return s.bus.Emit(ctx, tx, contract.MessageSent, m.ThreadID, m)
}

type Question struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type Answer struct {
	Text string `json:"text"`
}

func (s *Service) ask(ctx context.Context, in Question) (Answer, error) {
	h, err := home(ctx, s.db, in.ID)
	if err != nil {
		return Answer{}, err
	}
	return Answer{answers.To(in.Text, h)}, nil
}

func (s *Service) notices(ctx context.Context, _ kit.None) ([]contract.Notice, error) {
	return kit.All[contract.Notice](ctx, s.db, `SELECT id, person, kind, title, text, link, read, at FROM notices WHERE person = $1 ORDER BY at DESC LIMIT 60`, kit.Who(ctx).ID)
}

func (s *Service) seen(ctx context.Context, _ kit.None) (kit.Done, error) {
	_, err := s.db.Exec(ctx, `UPDATE notices SET read = true WHERE person = $1 AND NOT read`, kit.Who(ctx).ID)
	return kit.OK, err
}

// Seed writes the made-up conversations, once.
func (s *Service) Seed(ctx context.Context) error {
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM threads`); err != nil || n > 0 {
		return err
	}
	w := sample.Now()
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		put := func(sql string, args ...any) error { _, err := tx.Exec(ctx, sql, args...); return err }
		hosts := map[string]string{}
		for _, h := range sample.Homes(w.Today) {
			hosts[h.ID] = h.HostID
			if err := put(`INSERT INTO homes (id, body) VALUES ($1, $2) ON CONFLICT DO NOTHING`, h.ID, h); err != nil {
				return err
			}
		}
		for _, p := range sample.People() {
			if err := put(`INSERT INTO people (id, body) VALUES ($1, $2) ON CONFLICT DO NOTHING`, p.ID, p.Person); err != nil {
				return err
			}
		}
		for _, t := range w.Threads {
			id, host := kit.ID("thr"), hosts[t.Home]
			if err := put(`INSERT INTO threads (id, home_id, guest_id, host_id, made) VALUES ($1, $2, $3, $4, $5)`, id, t.Home, t.Guest, host, w.Now.Add(-t.Messages[0].Ago)); err != nil {
				return err
			}
			for i, m := range t.Messages {
				to := host
				if m.From == host {
					to = t.Guest
				}
				if err := put(`INSERT INTO messages (id, thread_id, sender, receiver, text, auto, read, at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, kit.ID("msg"), id, m.From, to, m.Text, m.Auto, i < len(t.Messages)-1, w.Now.Add(-m.Ago+time.Duration(i)*time.Second)); err != nil {
					return err
				}
			}
		}
		for _, n := range []contract.Notice{
			{Person: sample.Sara, Kind: "KEY", Title: "Your key is ready", Text: "The green door in Marrakech opens with your phone.", Link: "/trips/trp_sara_now/key", At: w.Now.Add(-26 * time.Hour)},
			{Person: sample.Sara, Kind: "REVIEW", Title: "How was Chefchaouen?", Text: "Tell the next guests about Blue steps, blue door.", Link: "/trips/trp_sara_past", At: w.Now.AddDate(0, 0, -30), Read: true},
			{Person: sample.Youssef, Kind: "ASK", Title: "Marta Ruiz would like to stay", Text: "On the sea wall, 3 nights for 2 guests. Please answer within a day.", Link: "/host", At: w.Now.Add(-time.Hour)},
		} {
			if err := put(`INSERT INTO notices (id, person, kind, title, text, link, read, at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, kit.ID("not"), n.Person, n.Kind, n.Title, n.Text, n.Link, n.Read, n.At); err != nil {
				return err
			}
		}
		return nil
	})
}

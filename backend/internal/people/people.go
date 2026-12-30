// Package people keeps accounts and says who somebody is.
package people

import (
	"context"
	"embed"
	"io/fs"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"latchkey/internal/contract"
	"latchkey/internal/kit"
	"latchkey/internal/sample"
)

//go:embed sql/*.sql
var files embed.FS

func SQL() fs.FS { f, _ := fs.Sub(files, "sql"); return f }

type Service struct {
	db     *pgxpool.Pool
	bus    *kit.Bus
	secret string
}

func New(db *pgxpool.Pool, bus *kit.Bus, secret string) *Service { return &Service{db, bus, secret} }

// Routes is a table. Works with a nil service too, for the page with the API.
func (s *Service) Routes() []kit.Route {
	return []kit.Route{
		kit.Post("/people", kit.Public, "People", "Make an account", s.join),
		kit.Post("/session", kit.Public, "People", "Sign in", s.enter),
		kit.Get("/me", kit.Any, "People", "Who am I?", s.me),
		kit.Put("/me", kit.Any, "People", "Change my profile", s.change),
		kit.Post("/me/host", kit.Any, "People", "Become a host", s.host),
		kit.Get("/people/:id", kit.Public, "People", "What everybody may know about a person", s.person),
	}
}

// Pass is what the gateway puts into the cookie. The browser never sees this answer.
type Pass struct {
	Pass string      `json:"pass"`
	Me   contract.Me `json:"me"`
}

type row struct {
	contract.Me
	Password string
}

const columns = `id, email, password, name, photo, town, about, languages, host, since`

type Join struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Service) join(ctx context.Context, in Join) (Pass, error) {
	in.Name, in.Email = strings.TrimSpace(in.Name), strings.TrimSpace(in.Email)
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 60 {
		return Pass{}, kit.Wrong("name", "Write your name, 2 to 60 letters.")
	}
	if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email || len(in.Email) > 120 {
		return Pass{}, kit.Wrong("email", "This is not an email address.")
	}
	if len(in.Password) < 8 || len(in.Password) > 72 {
		return Pass{}, kit.Wrong("password", "Use 8 to 72 characters.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return Pass{}, err
	}
	var r row
	err = kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		if r, err = kit.One[row](ctx, tx, "", `INSERT INTO people (id, email, password, name) VALUES ($1, $2, $3, $4) RETURNING `+columns, kit.ID("per"), in.Email, string(hash), in.Name); err != nil {
			return err
		}
		return s.tell(ctx, tx, r)
	})
	if kit.Clash(err) {
		return Pass{}, &kit.Fault{Code: 409, Field: "email", Message: "There is already an account with this email."}
	}
	if err != nil {
		return Pass{}, err
	}
	return s.pass(r)
}

func (s *Service) tell(ctx context.Context, tx pgx.Tx, r row) error {
	return s.bus.Emit(ctx, tx, contract.PersonSaved, r.ID, r.Person)
}

func (s *Service) pass(r row) (Pass, error) {
	p, err := kit.SignPass(s.secret, kit.Person{ID: r.ID, Name: r.Name, Photo: r.Photo, Host: r.Host})
	return Pass{Pass: p, Me: r.Me}, err
}

type Enter struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// nobody is compared with when there is no account, so the answer takes as long as with one.
var nobody, _ = bcrypt.GenerateFromPassword([]byte("nobody"), bcrypt.DefaultCost)

func (s *Service) enter(ctx context.Context, in Enter) (Pass, error) {
	r, err := kit.One[row](ctx, s.db, "account", `SELECT `+columns+` FROM people WHERE lower(email) = lower($1)`, strings.TrimSpace(in.Email))
	hash := []byte(r.Password)
	if err != nil {
		hash = nobody
	}
	if wrong := bcrypt.CompareHashAndPassword(hash, []byte(in.Password)); wrong != nil || err != nil {
		return Pass{}, &kit.Fault{Code: 401, Message: "Email or password is wrong."}
	}
	return s.pass(r)
}

func (s *Service) me(ctx context.Context, _ kit.None) (contract.Me, error) {
	r, err := kit.One[row](ctx, s.db, "This account", `SELECT `+columns+` FROM people WHERE id = $1`, kit.Who(ctx).ID)
	return r.Me, err
}

type Change struct {
	Name      string   `json:"name"`
	Town      string   `json:"town"`
	About     string   `json:"about"`
	Languages []string `json:"languages"`
}

func (s *Service) change(ctx context.Context, in Change) (Pass, error) {
	in.Name = strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 60 {
		return Pass{}, kit.Wrong("name", "Write your name, 2 to 60 letters.")
	}
	if utf8.RuneCountInString(in.About) > 600 {
		return Pass{}, kit.Wrong("about", "This is longer than 600 letters.")
	}
	if in.Languages == nil {
		in.Languages = []string{}
	}
	return s.save(ctx, `UPDATE people SET name = $2, town = $3, about = $4, languages = $5 WHERE id = $1 RETURNING `+columns, kit.Who(ctx).ID, in.Name, strings.TrimSpace(in.Town), strings.TrimSpace(in.About), in.Languages)
}

func (s *Service) host(ctx context.Context, _ kit.None) (Pass, error) {
	return s.save(ctx, `UPDATE people SET host = true WHERE id = $1 RETURNING `+columns, kit.Who(ctx).ID)
}

func (s *Service) save(ctx context.Context, sql string, args ...any) (Pass, error) {
	var r row
	err := kit.Tx(ctx, s.db, func(tx pgx.Tx) (err error) {
		if r, err = kit.One[row](ctx, tx, "This account", sql, args...); err != nil {
			return err
		}
		return s.tell(ctx, tx, r)
	})
	if err != nil {
		return Pass{}, err
	}
	return s.pass(r)
}

type ByID struct {
	ID string `json:"id"`
}

func (s *Service) person(ctx context.Context, in ByID) (contract.Person, error) {
	r, err := kit.One[row](ctx, s.db, "This person", `SELECT `+columns+` FROM people WHERE id = $1`, in.ID)
	return r.Person, err
}

// Seed writes the made-up people, once.
func (s *Service) Seed(ctx context.Context, password string) error {
	if n, err := kit.Value[int](ctx, s.db, `SELECT count(*) FROM people`); err != nil || n > 0 {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return kit.Tx(ctx, s.db, func(tx pgx.Tx) error {
		for _, p := range sample.People() {
			if _, err := tx.Exec(ctx, `INSERT INTO people (`+columns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, p.ID, p.Email, string(hash), p.Name, p.Photo, p.Town, p.About, p.Languages, p.Host, p.Since); err != nil {
				return err
			}
			if err := s.bus.Emit(ctx, tx, contract.PersonSaved, p.ID, p.Person); err != nil {
				return err
			}
		}
		return nil
	})
}

// Listen: this service only speaks.
func (s *Service) Listen(ctx context.Context) error { return s.bus.Listen(ctx) }

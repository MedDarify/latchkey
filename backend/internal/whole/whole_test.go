// Package whole runs all seven services together, with a real Postgres and a
// real Kafka, and plays through what people do.
package whole

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"latchkey/internal/contract"
	"latchkey/internal/core/key"
	"latchkey/internal/day"
	"latchkey/internal/gateway"
	"latchkey/internal/homes"
	"latchkey/internal/kit"
	"latchkey/internal/money"
	"latchkey/internal/post"
	"latchkey/internal/start"
)

var (
	base   string // address of the gateway
	bases  string // database server, with a place for the name of a database
	prefix string
	missed string // why the tests cannot run
)

const secret, password = "whole-secret", "whole-password"

func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	server, brokers := kit.Env("TEST_POSTGRES", ""), kit.Env("TEST_KAFKA", "localhost:9095")
	if server == "" {
		missed = "set TEST_POSTGRES and TEST_KAFKA to run these"
	} else if c, err := net.DialTimeout("tcp", strings.Split(brokers, ",")[0], 2*time.Second); err != nil {
		missed = "Kafka does not answer"
	} else {
		_ = c.Close()
	}
	if missed != "" {
		if os.Getenv("CI") != "" {
			fmt.Fprintln(os.Stderr, missed)
			return 1
		}
		return m.Run()
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	// Its own databases and topics, so nothing of a running Latchkey is touched.
	prefix = "test_" + kit.Token(6) + "_"
	admin, err := pgx.Connect(ctx, server+"postgres")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer admin.Close(context.Background())
	bases = server + prefix
	where, handlers := map[string]string{}, map[string]http.Handler{}
	var mu sync.Mutex
	var wait sync.WaitGroup
	for _, name := range gateway.Names {
		if _, err := admin.Exec(ctx, "CREATE DATABASE "+prefix+name); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer func() { _, _ = admin.Exec(context.Background(), "DROP DATABASE "+prefix+name+" WITH (FORCE)") }()
	}
	failed := ""
	for _, name := range gateway.Names {
		wait.Go(func() {
			h, _, err := start.Handler(ctx, start.Config{Service: name, Brokers: brokers, Space: prefix[:len(prefix)-1], Database: bases + name, Secret: secret, Sample: true, Password: password, Clock: 300 * time.Millisecond})
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed += name + ": " + err.Error() + "\n"
				return
			}
			handlers[name] = h
		})
	}
	wait.Wait()
	if failed != "" {
		fmt.Fprint(os.Stderr, failed)
		return 1
	}
	for name, h := range handlers {
		s := httptest.NewServer(h)
		defer s.Close()
		where[name] = s.URL
	}
	h, _, err := start.Handler(ctx, start.Config{Service: "gateway", Brokers: brokers, Space: prefix[:len(prefix)-1], Gateway: gateway.Config{Secret: secret, Where: where}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	s := httptest.NewServer(h)
	defer s.CloseClientConnections()
	base = s.URL + "/api"
	code := m.Run()
	stop()
	return code
}

// ---- A person with a browser ----

type person struct {
	t *testing.T
	c http.Client
}

func visitor(t *testing.T) *person {
	if missed != "" {
		t.Skip(missed)
	}
	jar, _ := cookiejar.New(nil)
	return &person{t, http.Client{Jar: jar, Timeout: 15 * time.Second}}
}

func signIn(t *testing.T, name string) *person {
	p := visitor(t)
	call[contract.Me](p, "POST", "/session", map[string]string{"email": name + "@latchkey.test", "password": password})
	return p
}

func newcomer(t *testing.T, name string) *person {
	p := visitor(t)
	call[contract.Me](p, "POST", "/people", map[string]string{"name": name, "email": kit.Token(8) + "@latchkey.test", "password": "long-enough"})
	return p
}

func (p *person) send(method, path string, body any) (int, []byte) {
	p.t.Helper()
	var in io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		in = bytes.NewReader(raw)
	}
	r, err := http.NewRequest(method, base+path, in)
	require.NoError(p.t, err)
	res, err := p.c.Do(r)
	require.NoError(p.t, err)
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, raw
}

func call[T any](p *person, method, path string, body any) T {
	p.t.Helper()
	code, raw := p.send(method, path, body)
	require.Equal(p.t, 200, code, "%s %s: %s", method, path, raw)
	var out T
	require.NoError(p.t, json.Unmarshal(raw, &out))
	return out
}

func get[T any](p *person, path string) T { p.t.Helper(); return call[T](p, "GET", path, nil) }

// no expects that something is turned down.
func (p *person) no(code int, words, method, path string, body any) {
	p.t.Helper()
	got, raw := p.send(method, path, body)
	assert.Equal(p.t, code, got, "%s %s: %s", method, path, raw)
	assert.Contains(p.t, string(raw), words)
}

// soon waits for something another service has to hear about first.
func soon(t *testing.T, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(12 * time.Second); time.Now().Before(end); time.Sleep(40 * time.Millisecond) {
		if f() {
			return
		}
	}
	require.Fail(t, "this never happened: "+what)
}

func (p *person) state(trip string, want contract.TripState) contract.TripPage {
	p.t.Helper()
	var t contract.TripPage
	soon(p.t, trip+" is "+string(want), func() bool { t = get[contract.TripPage](p, "/trips/"+trip); return t.State == want })
	return t
}

func (p *person) bill(trip string) contract.Bill {
	p.t.Helper()
	soon(p.t, "there is a bill", func() bool { code, _ := p.send("GET", "/bills/"+trip, nil); return code == 200 })
	return get[contract.Bill](p, "/bills/"+trip)
}

var card = map[string]any{"number": "4242 4242 4242 4242", "month": 12, "year": time.Now().Year() + 2, "code": "123"}

// free finds nights somebody can book, far away from the made-up trips.
func free(t *testing.T, p *person, home string, nights, skip int) (day.Day, day.Day) {
	c := get[contract.Calendar](p, "/homes/"+home+"/calendar")
	for i := 100 + skip; i+nights < len(c.Days); i++ {
		ok := true
		for _, d := range c.Days[i : i+nights] {
			ok = ok && d.Free
		}
		if ok {
			return c.Days[i].Day, c.Days[i].Day.Add(nights)
		}
	}
	t.Fatal("no free nights")
	return "", ""
}

func book(p *person, home string, from, to day.Day, guests int, friends ...string) contract.Trip {
	p.t.Helper()
	return call[contract.Trip](p, "POST", "/trips", map[string]any{"homeId": home, "from": from, "to": to, "guests": guests, "friends": friends})
}

func has(p *person, kind, text string) func() bool {
	return func() bool {
		for _, n := range get[[]contract.Notice](p, "/notices") {
			if n.Kind == kind && strings.Contains(n.Title+n.Text, text) {
				return true
			}
		}
		return false
	}
}

// ---- What people do ----

func TestLookAround(t *testing.T) {
	v := visitor(t)
	towns := get[[]contract.Town](v, "/towns")
	assert.Len(t, towns, 9)
	all := get[contract.Results](v, "/homes")
	assert.Equal(t, 26, all.Count)
	assert.Less(t, all.Low, all.High)
	n := 0
	for _, b := range all.Bars {
		n += b
	}
	assert.Equal(t, 26, n)

	fes := get[contract.Results](v, "/homes?place=Fes&perks=POOL&guests=8")
	require.Len(t, fes.Homes, 1)
	assert.Equal(t, "hom_green_windows", fes.Homes[0].ID)
	for _, c := range get[contract.Results](v, "/homes?wifi=100&noise=33&steps=true").Homes {
		assert.Equal(t, "Casablanca", c.Place)
	}
	for _, theme := range []string{"SEA", "DESERT", "MOUNTAINS", "OLD_TOWN", "POOL", "WORK"} {
		assert.NotEmpty(t, get[contract.Results](v, "/homes?theme="+theme).Homes, theme)
	}
	cheap := get[contract.Results](v, "/homes?sort=PRICE&max=70000")
	assert.NotEmpty(t, cheap.Homes)
	for i, c := range cheap.Homes {
		assert.LessOrEqual(t, c.Night, 700_00)
		assert.True(t, i == 0 || cheap.Homes[i-1].Night <= c.Night)
	}
	from, to := free(t, v, "hom_blue_view", 3, 0)
	dated := get[contract.Results](v, fmt.Sprintf("/homes?place=Chefchaouen&from=%s&to=%s&guests=2", from, to))
	for _, c := range dated.Homes {
		assert.Equal(t, 3, c.Nights)
		assert.Greater(t, c.Total, 3*c.Night)
	}
	assert.NotEmpty(t, get[[]contract.Trend](v, "/trends"))

	page := get[contract.HomePage](v, "/homes/hom_green_door")
	assert.Equal(t, "Youssef Tazi", page.Host.Name)
	assert.NotEmpty(t, page.Similar)
	reviews := get[contract.Reviews](v, "/homes/hom_green_door/reviews")
	assert.Equal(t, page.Reviews, len(reviews.Reviews))
	assert.Equal(t, page.Facts.Checked+page.Facts.Wrong, page.Reviews)
	assert.Contains(t, get[post.Answer](v, "/homes/hom_green_door/answer?text=How+fast+is+the+wifi?").Text, "62 Mbps")
	v.no(404, "was not found", "GET", "/homes/hom_nothing", nil)
	v.no(401, "sign in", "GET", "/trips", nil)
	v.no(401, "wrong", "POST", "/session", map[string]string{"email": "sara@latchkey.test", "password": "guess"})
}

func TestOnePersonBooks(t *testing.T) {
	sara, youssef := signIn(t, "sara"), signIn(t, "youssef")
	home := "hom_pink_door"
	from, to := free(t, sara, home, 3, 0)
	offer := get[contract.Offer](sara, fmt.Sprintf("/homes/%s/offer?from=%s&to=%s&guests=2", home, from, to))
	assert.True(t, offer.Free)
	assert.NotNil(t, offer.Until)

	sara.no(400, "up to 3 guests", "POST", "/trips", map[string]any{"homeId": home, "from": from, "to": to, "guests": 9})
	sara.no(400, "shortest stay", "POST", "/trips", map[string]any{"homeId": home, "from": from, "to": from.Add(1), "guests": 1})
	youssef.no(400, "your own home", "POST", "/trips", map[string]any{"homeId": home, "from": from, "to": to, "guests": 1})

	trip := book(sara, home, from, to, 2)
	assert.Equal(t, contract.Held, trip.State)
	assert.Equal(t, offer.Price.Total, trip.Price.Total)
	bill := sara.bill(trip.ID)
	require.Len(t, bill.Shares, 1)
	link := "/pay/" + bill.Shares[0].Token
	bad := map[string]any{"number": "4000 0000 0000 0002", "month": 12, "year": 2035, "code": "123"}
	sara.no(400, "The bank said no", "POST", link, bad)
	assert.Equal(t, "PAID", call[money.PayPage](sara, "POST", link, card).Bill.State)
	sara.no(409, "paid already", "POST", link, card)

	page := sara.state(trip.ID, contract.Confirmed)
	assert.Equal(t, trip.Price.Total, page.RefundNow, "far away, so everything would come back")
	soon(t, "Youssef hears about it", has(youssef, "BOOKED", "Sara Alami booked Small house"))
	soon(t, "the nights are gone in the search", func() bool {
		for _, c := range get[contract.Results](sara, fmt.Sprintf("/homes?place=Marrakech&from=%s&to=%s", from, to)).Homes {
			if c.ID == home {
				return false
			}
		}
		return true
	})
	soon(t, "the payout is planned", func() bool {
		for _, m := range get[contract.Earnings](youssef, "/host/earnings").Months {
			if m.Coming > 0 {
				return true
			}
		}
		return false
	})
	newcomer(t, "Nosy Person").no(404, "not found", "GET", "/trips/"+trip.ID, nil)
	assert.Equal(t, key.Early, get[contract.Key](sara, "/trips/"+trip.ID+"/key").State)
	sara.no(409, "15:00", "POST", "/trips/"+trip.ID+"/key/open", nil)

	call[contract.TripPage](sara, "POST", "/trips/"+trip.ID+"/cancel", map[string]string{"why": "The train does not go."})
	soon(t, "the money comes back", func() bool {
		b := get[contract.Bill](sara, "/bills/"+trip.ID)
		return b.State == "REFUNDED" && b.Back == b.Total
	})
	assert.True(t, get[contract.Offer](sara, fmt.Sprintf("/homes/%s/offer?from=%s&to=%s&guests=2", home, from, to)).Free)
}

func TestTwoPeopleOneNight(t *testing.T) {
	guests := []*person{signIn(t, "sara"), signIn(t, "adam"), signIn(t, "clara"), signIn(t, "tom"), signIn(t, "marta"), signIn(t, "jonas")}
	from, to := free(t, guests[0], "hom_quiet_camp", 2, 0)
	var wait sync.WaitGroup
	codes := make([]int, len(guests))
	for i, g := range guests {
		wait.Go(func() {
			codes[i], _ = g.send("POST", "/trips", map[string]any{"homeId": "hom_quiet_camp", "from": from.Add(i % 2), "to": to.Add(i % 2), "guests": 1})
		})
	}
	wait.Wait()
	won := 0
	for _, c := range codes {
		if c == 200 {
			won++
		} else {
			assert.Equal(t, 409, c)
		}
	}
	assert.Equal(t, 1, won, "one home, one night, one trip")
}

func TestFriendsPayTogether(t *testing.T) {
	sara, friend := signIn(t, "sara"), visitor(t)
	from, to := free(t, sara, "hom_surf_house", 4, 20)
	trip := book(sara, "hom_surf_house", from, to, 3, "Adam", "Lina")
	bill := sara.bill(trip.ID)
	require.Len(t, bill.Shares, 3)
	sum := 0
	for _, s := range bill.Shares {
		sum += s.Amount
	}
	assert.Equal(t, trip.Price.Total, sum)

	sara.no(400, "do not add up", "PUT", "/bills/"+trip.ID+"/shares", map[string]any{"parts": []money.Part{{Name: "Sara", Amount: 1}, {Name: "Adam", Amount: 2}}})
	bill = call[contract.Bill](sara, "PUT", "/bills/"+trip.ID+"/shares", map[string]any{"parts": []money.Part{{Name: "Sara", Amount: bill.Total - 300_00}, {Name: "Adam", Amount: 200_00}, {Name: "Lina", Amount: 100_00}}})

	page := get[money.PayPage](friend, "/pay/"+bill.Shares[1].Token)
	assert.Equal(t, "Adam", page.Share.Name)
	assert.Equal(t, 200_00, page.Share.Amount)
	for _, s := range page.Bill.Shares {
		assert.Empty(t, s.Token, "a friend does not see the links of the others")
	}
	var wait sync.WaitGroup
	for _, s := range bill.Shares {
		wait.Go(func() { friend.send("POST", "/pay/"+s.Token, card) })
	}
	wait.Wait()
	sara.state(trip.ID, contract.Confirmed)

	call[contract.TripPage](sara, "POST", "/trips/"+trip.ID+"/cancel", nil)
	soon(t, "everybody gets back what they paid", func() bool {
		for _, s := range get[contract.Bill](sara, "/bills/"+trip.ID).Shares {
			if s.State != contract.Back || s.Back != s.Amount {
				return false
			}
		}
		return true
	})
}

// late makes a trip run out of time.
func late(t *testing.T, trip string) {
	db, err := pgx.Connect(context.Background(), bases+"trips")
	require.NoError(t, err)
	defer db.Close(context.Background())
	_, err = db.Exec(context.Background(), `UPDATE trips SET until = now() - interval '1 second' WHERE id = $1`, trip)
	require.NoError(t, err)
}

func TestNobodyPays(t *testing.T) {
	sara := signIn(t, "sara")
	from, to := free(t, sara, "hom_boat_beach", 3, 0)
	trip := book(sara, "hom_boat_beach", from, to, 2, "Adam")
	bill := sara.bill(trip.ID)
	call[money.PayPage](sara, "POST", "/pay/"+bill.Shares[0].Token, card)
	late(t, trip.ID)
	sara.state(trip.ID, contract.Expired)
	soon(t, "the first friend gets the money back", func() bool {
		b := get[contract.Bill](sara, "/bills/"+trip.ID)
		return b.State == "RELEASED" && b.Shares[0].State == contract.Back && b.Shares[1].State == contract.Released
	})
	sara.no(409, "time to pay is over", "POST", "/pay/"+bill.Shares[1].Token, card)
	soon(t, "Sara hears about it", has(sara, "OVER", "Taghazout"))
}

func TestPaidTooLate(t *testing.T) {
	sara, adam := signIn(t, "sara"), signIn(t, "adam")
	db, err := pgx.Connect(context.Background(), bases+"money")
	require.NoError(t, err)
	defer db.Close(context.Background())
	// The payment arrives in the moment after the nights were let go. That cannot be timed from outside, so the event is written by hand.
	pay := func(trip string) {
		b := get[contract.Bill](sara, "/bills/"+trip)
		_, err := db.Exec(context.Background(), `UPDATE bills SET state = 'PAID' WHERE trip_id = $1`, trip)
		require.NoError(t, err)
		_, err = db.Exec(context.Background(), `UPDATE shares SET state = 'PAID' WHERE trip_id = $1`, trip)
		require.NoError(t, err)
		raw, _ := json.Marshal(b)
		_, err = db.Exec(context.Background(), `INSERT INTO outbox (id, name, key, body) VALUES ($1, 'bill.paid', $2, $3)`, kit.ID("evt"), trip, json.RawMessage(raw))
		require.NoError(t, err)
	}
	from, to := free(t, sara, "hom_stone_house", 2, 0)
	trip := book(sara, "hom_stone_house", from, to, 2)
	sara.bill(trip.ID)
	late(t, trip.ID)
	sara.state(trip.ID, contract.Expired)
	pay(trip.ID)
	sara.state(trip.ID, contract.Confirmed) // the nights were still free

	from, to = free(t, sara, "hom_stone_house", 2, 10)
	trip = book(sara, "hom_stone_house", from, to, 2)
	sara.bill(trip.ID)
	late(t, trip.ID)
	sara.state(trip.ID, contract.Expired)
	book(adam, "hom_stone_house", from, to, 2)
	pay(trip.ID)
	page := sara.state(trip.ID, contract.Cancelled) // Adam was faster
	assert.Equal(t, trip.Price.Total, page.Refund)
	soon(t, "all money comes back", func() bool { return get[contract.Bill](sara, "/bills/"+trip.ID).State == "REFUNDED" })
}

func TestNextInLine(t *testing.T) {
	first, second, third := signIn(t, "clara"), signIn(t, "tom"), signIn(t, "ines")
	home := "hom_blue_steps"
	from, to := free(t, first, home, 3, 0)
	trip := book(first, home, from, to, 2)
	first.no(409, "are free", "POST", "/waiting", map[string]any{"homeId": home, "from": to.Add(80), "to": to.Add(82), "guests": 1})
	want := map[string]any{"homeId": home, "from": from, "to": to, "guests": 2}
	call[[]contract.Waiting](second, "POST", "/waiting", want)
	line := call[[]contract.Waiting](third, "POST", "/waiting", want)
	assert.Equal(t, 2, line[len(line)-1].Line)

	call[contract.TripPage](first, "POST", "/trips/"+trip.ID+"/cancel", nil)
	held := func(p *person) *contract.Trip {
		for _, x := range get[[]contract.Trip](p, "/trips") {
			if x.HomeID == home && x.From == from && x.State == contract.Held {
				return &x
			}
		}
		return nil
	}
	got := held(second)
	require.NotNil(t, got, "Tom was first in line")
	assert.Nil(t, held(third))
	assert.InDelta(t, 2, time.Until(*got.Until).Hours(), 0.1)
	soon(t, "Tom hears about it", has(second, "NEXT", "You are next"))

	late(t, got.ID)
	soon(t, "Inês is next when Tom sleeps", func() bool { return held(third) != nil })
	b := third.bill(held(third).ID)
	call[money.PayPage](third, "POST", "/pay/"+b.Shares[0].Token, card)
	soon(t, "Inês has the home", func() bool { return held(third) == nil })
}

func TestAskTheHost(t *testing.T) {
	sara, youssef := signIn(t, "sara"), signIn(t, "youssef")
	from, to := free(t, sara, "hom_sea_wall", 2, 0)
	trip := book(sara, "hom_sea_wall", from, to, 2)
	assert.Equal(t, contract.Asked, trip.State)
	soon(t, "Youssef is asked", has(youssef, "ASK", "Sara Alami would like to stay"))
	sara.no(403, "for hosts", "POST", "/trips/"+trip.ID+"/answer", map[string]bool{"yes": true})
	call[contract.TripPage](youssef, "POST", "/trips/"+trip.ID+"/answer", map[string]bool{"yes": true})
	youssef.no(409, "answer already", "POST", "/trips/"+trip.ID+"/answer", map[string]bool{"yes": true})
	soon(t, "Sara hears yes", has(sara, "YES", "The host said yes"))
	sara.bill(trip.ID)

	from, to = free(t, sara, "hom_sea_wall", 2, 9)
	trip = book(sara, "hom_sea_wall", from, to, 2)
	call[contract.TripPage](youssef, "POST", "/trips/"+trip.ID+"/answer", map[string]any{"yes": false, "why": "My sister marries."})
	assert.Equal(t, "My sister marries.", get[contract.TripPage](sara, "/trips/"+trip.ID).Why)
}

func TestTheKey(t *testing.T) {
	sara, youssef, friend := signIn(t, "sara"), signIn(t, "youssef"), visitor(t)
	k := get[contract.Key](sara, "/trips/trp_sara_now/key")
	require.Equal(t, key.Ready, k.State)
	assert.Regexp(t, `^\d{6}$`, k.Code)
	require.NotNil(t, k.Guide)
	assert.NotEmpty(t, k.Guide.Pass)
	youssef.no(403, "Only the guest", "GET", "/trips/trp_sara_now/key", nil)

	k = call[contract.Key](sara, "POST", "/trips/trp_sara_now/key/shares", map[string]string{"name": "Lina"})
	require.Len(t, k.Shares, 1)
	link := "/keys/" + k.Shares[0].Token
	f := call[contract.Key](friend, "POST", link+"/open", nil)
	assert.Equal(t, "Lina", f.Holder)
	assert.Empty(t, f.Shares, "a friend cannot give keys away")
	k = call[contract.Key](sara, "POST", "/trips/trp_sara_now/key/open", nil)
	require.Len(t, k.Log, 2)
	assert.Equal(t, "Sara Alami", k.Log[0].Who)
	soon(t, "Youssef knows that they arrived", has(youssef, "DOOR", "Lina has arrived"))

	call[contract.Key](sara, "DELETE", "/trips/trp_sara_now/key/shares/"+k.Shares[0].Token, nil)
	friend.no(404, "not found", "GET", link, nil)
	assert.Equal(t, key.Over, get[contract.Key](sara, "/trips/trp_sara_past/key").State)
}

func TestReview(t *testing.T) {
	sara, nadia := signIn(t, "sara"), signIn(t, "nadia")
	before := get[contract.HomePage](sara, "/homes/hom_blue_steps")
	sara.no(403, "after your stay", "POST", "/homes/hom_green_door/reviews", map[string]any{"tripId": "trp_sara_now", "stars": 5, "text": "Not there yet, but good."})
	r := call[contract.Review](sara, "POST", "/homes/hom_blue_steps/reviews", map[string]any{"tripId": "trp_sara_past", "stars": 5, "text": "Thirty-eight steps, all of them blue.", "right": true})
	assert.Equal(t, "Sara Alami", r.Person)
	sara.no(409, "already wrote", "POST", "/homes/hom_blue_steps/reviews", map[string]any{"tripId": "trp_sara_past", "stars": 1, "text": "Once more, because why not."})
	after := get[contract.HomePage](sara, "/homes/hom_blue_steps")
	assert.Equal(t, before.Reviews+1, after.Reviews)
	assert.Equal(t, before.Facts.Checked+1, after.Facts.Checked)
	soon(t, "Nadia hears about it", has(nadia, "STARS", "Sara Alami gave 5 of 5"))
	soon(t, "the trip knows it", func() bool { return get[contract.TripPage](sara, "/trips/trp_sara_past").Reviewed })
}

func TestChooseTogether(t *testing.T) {
	sara, tom := signIn(t, "sara"), signIn(t, "tom")
	l := call[contract.List](sara, "POST", "/lists", map[string]string{"name": "Summer", "homeId": "hom_reed_roof"})
	tom.no(404, "not found", "GET", "/lists/"+l.ID, nil)
	assert.Equal(t, "Summer", get[contract.List](visitor(t), "/invites/"+l.Token).Name)
	call[contract.List](tom, "POST", "/invites/"+l.Token, nil)
	call[contract.List](tom, "POST", "/lists/"+l.ID+"/homes", map[string]any{"homeId": "hom_sea_loft", "on": true})
	call[contract.List](tom, "POST", "/lists/"+l.ID+"/votes", map[string]any{"homeId": "hom_reed_roof", "yes": true})
	call[contract.List](sara, "POST", "/lists/"+l.ID+"/votes", map[string]any{"homeId": "hom_reed_roof", "yes": false})
	got := get[contract.List](sara, "/lists/"+l.ID)
	require.Len(t, got.Homes, 2)
	assert.Equal(t, []string{"per_tom"}, got.Homes[0].Yes)
	assert.Equal(t, []string{"per_sara"}, got.Homes[0].No)
	call[kit.Done](tom, "DELETE", "/lists/"+l.ID, nil)
	assert.Empty(t, get[contract.List](sara, "/lists/"+l.ID).Homes[0].Yes, "the vote leaves with the person")
	assert.NotEmpty(t, get[[]contract.List](sara, "/lists"))
}

func TestMessages(t *testing.T) {
	tom, omar := signIn(t, "tom"), signIn(t, "omar")
	th := call[contract.ThreadPage](tom, "POST", "/threads", map[string]string{"homeId": "hom_quiet_flat", "text": "Is it quiet, and is there a pool?"})
	require.Len(t, th.Messages, 2, "the home answers itself")
	assert.True(t, th.Messages[1].Auto)
	assert.Contains(t, th.Messages[1].Text, "24 dB")
	list := get[[]contract.Thread](omar, "/threads")
	require.NotEmpty(t, list)
	assert.Equal(t, "Tom Hughes", list[0].With.Name)
	assert.Equal(t, 1, list[0].Unread)
	call[contract.ThreadPage](omar, "POST", "/threads/"+th.ID, map[string]string{"text": "And the bakery is worth the steps."})
	assert.Len(t, get[contract.ThreadPage](tom, "/threads/"+th.ID).Messages, 3)
	signIn(t, "sara").no(404, "not found", "GET", "/threads/"+th.ID, nil)
}

func TestPriceAdvice(t *testing.T) {
	leila, v := signIn(t, "leila"), visitor(t)
	tips := get[[]contract.Advice](leila, "/host/advice")
	require.NotEmpty(t, tips)
	tip := tips[0]
	call[kit.Done](leila, "POST", "/host/advice/"+tip.ID, map[string]bool{"yes": true})
	soon(t, "the calendar has the new price", func() bool {
		for _, d := range get[contract.Calendar](v, "/homes/"+tip.HomeID+"/calendar").Days {
			if d.Day == tip.From {
				return d.Price == tip.Better && d.Special
			}
		}
		return false
	})
	leila.no(404, "not found", "POST", "/host/advice/"+tip.ID, map[string]bool{"yes": true})

	d := get[contract.Demand](leila, "/host/homes/hom_boat_beach/demand")
	require.Len(t, d.Days, 60)
	assert.Len(t, d.Views, 14)
	was := d.Days[40].Searches
	get[contract.Results](v, fmt.Sprintf("/homes?place=Taghazout&from=%s&to=%s", d.Days[40].Day, d.Days[41].Day))
	soon(t, "one more person looked for this night", func() bool {
		return get[contract.Demand](leila, "/host/homes/hom_boat_beach/demand").Days[40].Searches == was+1
	})
}

func TestNewHost(t *testing.T) {
	p := newcomer(t, "Zineb Lahlou")
	p.no(403, "for hosts", "GET", "/host/homes", nil)
	assert.True(t, call[contract.Me](p, "POST", "/me/host", nil).Host)
	photo := call[contract.Photo](p, "POST", "/photos", map[string][]byte{"data": append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 60)...)})
	d := homes.Draft{Title: "Room by the tannery", Kind: "RIAD", Place: "Fes", Guests: 2, Beds: 1, Baths: 1, Base: 400_00, Min: 1, Policy: "FLEXIBLE", Live: true, Perks: []string{"TERRACE", "ROCKET"}, Photos: []contract.Photo{photo}}
	h := call[contract.Home](p, "POST", "/host/homes", d)
	assert.Equal(t, []string{"TERRACE"}, h.Perks)
	code, raw := p.send("GET", strings.TrimPrefix(photo.URL, "/api"), nil)
	assert.Equal(t, 200, code)
	assert.Len(t, raw, 68)
	d.Base = 1
	p.no(400, "A night costs", "PUT", "/host/homes/"+h.ID, d)
	signIn(t, "youssef").no(404, "not found", "PUT", "/host/homes/"+h.ID+"/price", map[string]any{"from": day.Today().Add(3), "to": day.Today().Add(4), "price": 900_00})

	soon(t, "the trips service knows the home", func() bool {
		code, _ := p.send("GET", "/homes/"+h.ID+"/calendar", nil)
		return code == 200
	})
	block := call[contract.Trip](p, "POST", "/host/homes/"+h.ID+"/blocks", map[string]any{"from": day.Today().Add(5), "to": day.Today().Add(8), "why": "Paint"})
	guest := signIn(t, "tom")
	guest.no(409, "just taken", "POST", "/trips", map[string]any{"homeId": h.ID, "from": day.Today().Add(6), "to": day.Today().Add(7), "guests": 1})
	call[kit.Done](p, "DELETE", "/host/blocks/"+block.ID, nil)
	book(guest, h.ID, day.Today().Add(6), day.Today().Add(7), 1)
}

func TestLiveNews(t *testing.T) {
	sara, omar := signIn(t, "sara"), signIn(t, "omar")
	r, _ := http.NewRequest("GET", base+"/live", nil)
	c := http.Client{Jar: omar.c.Jar}
	res, err := c.Do(r)
	require.NoError(t, err)
	defer res.Body.Close()
	lines := make(chan string, 200)
	go func() {
		b := make([]byte, 4096)
		for {
			n, err := res.Body.Read(b)
			if err != nil {
				return
			}
			lines <- string(b[:n])
		}
	}()
	call[contract.ThreadPage](sara, "POST", "/threads", map[string]string{"homeId": "hom_morning_flat", "text": "Good morning!"})
	for end := time.After(8 * time.Second); ; {
		select {
		case l := <-lines:
			if strings.Contains(l, `"Thread"`) {
				return
			}
		case <-end:
			t.Fatal("Omar's browser heard nothing")
		}
	}
}

package gateway

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"latchkey/internal/contract"
	"latchkey/internal/kit"
)

var (
	browsers = promauto.NewGauge(prometheus.GaugeOpts{Name: "latchkey_live_browsers", Help: "Open live connections."})
	heard    = promauto.NewCounterVec(prometheus.CounterOpts{Name: "latchkey_events_total", Help: "Events the gateway heard."}, []string{"name"})
)

// news says who should hear about an event, and what their browser has to load
// again. An empty person means everybody.
func news(e kit.Event) (contract.News, []string) {
	everybody := []string{""}
	switch e.Name {
	case contract.HomeSaved:
		return contract.News{Tags: []string{"Home"}, ID: e.Key}, everybody
	case contract.ReviewMade:
		return contract.News{Tags: []string{"Home", "Trip"}, ID: e.Key}, everybody
	case contract.TripAsked, contract.TripHeld, contract.TripConfirmed, contract.TripDeclined, contract.TripExpired, contract.TripCancelled, contract.TripDone, contract.NightsBlocked, contract.NightsOpened, contract.PlaceFree:
		t, _ := kit.Read[contract.Trip](e)
		return contract.News{Tags: []string{"Trip", "Calendar", "Bill", "Money", "Waiting"}, ID: t.ID}, []string{t.GuestID, t.HostID}
	case contract.BillOpened, contract.SharePaid, contract.BillPaid, contract.BillRefunded:
		b, _ := kit.Read[contract.Bill](e)
		return contract.News{Tags: []string{"Bill", "Money", "Trip"}, ID: b.TripID}, []string{b.GuestID, b.HostID}
	case contract.PayoutSent:
		p, _ := kit.Read[contract.Payout](e)
		return contract.News{Tags: []string{"Money"}}, []string{p.HostID}
	case contract.DoorOpened:
		o, _ := kit.Read[contract.Opening](e)
		return contract.News{Tags: []string{"Key"}, ID: o.TripID}, []string{o.HostID}
	case contract.MessageSent:
		m, _ := kit.Read[contract.Message](e)
		return contract.News{Tags: []string{"Thread"}, ID: m.ThreadID}, []string{m.From, m.To}
	case contract.NoticeMade:
		n, _ := kit.Read[contract.Notice](e)
		return contract.News{Tags: []string{"Notice"}, Title: n.Title, Text: n.Text, Link: n.Link, ID: n.ID}, []string{n.Person}
	case contract.AdviceMade, contract.AdviceTaken:
		a, _ := kit.Read[contract.Advice](e)
		return contract.News{Tags: []string{"Advice"}, ID: a.ID}, []string{a.HostID}
	}
	return contract.News{}, nil
}

type hub struct {
	mu   sync.Mutex
	open map[chan []byte]string // to the person
}

func newHub() *hub { return &hub{open: map[chan []byte]string{}} }

// Hear is called for every event on Kafka.
func (w *Gateway) Hear(e kit.Event) {
	heard.WithLabelValues(e.Name).Inc()
	n, to := news(e)
	if len(to) == 0 {
		return
	}
	raw, err := json.Marshal(n)
	if err != nil {
		return
	}
	h := w.live
	h.mu.Lock()
	defer h.mu.Unlock()
	for c, person := range h.open {
		for _, p := range to {
			if p != "" && p != person {
				continue
			}
			select {
			case c <- raw:
			default: // this browser does not keep up; it loads everything again when it comes back
			}
			break
		}
	}
}

// stream keeps a connection open and writes news to it (server-sent events).
func (h *hub) stream(g *gin.Context, person string) {
	c := make(chan []byte, 64)
	h.mu.Lock()
	h.open[c] = person
	h.mu.Unlock()
	browsers.Inc()
	defer func() { h.mu.Lock(); delete(h.open, c); h.mu.Unlock(); browsers.Dec() }()

	g.Header("Content-Type", "text/event-stream")
	g.Header("Cache-Control", "no-cache, no-transform")
	g.Header("X-Accel-Buffering", "no")
	g.Status(http.StatusOK)
	out := http.NewResponseController(g.Writer)
	write := func(s string) bool {
		if _, err := g.Writer.WriteString(s); err != nil {
			return false
		}
		return out.Flush() == nil
	}
	if !write("retry: 3000\n\n") {
		return
	}
	beat := time.NewTicker(20 * time.Second)
	defer beat.Stop()
	for {
		select {
		case <-g.Request.Context().Done():
			return
		case raw := <-c:
			if !write("data: " + string(raw) + "\n\n") {
				return
			}
		case <-beat.C:
			if !write(": still here\n\n") {
				return
			}
		}
	}
}

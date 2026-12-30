package post

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"latchkey/internal/contract"
	"latchkey/internal/day"
	"latchkey/internal/kit"
)

func mad(centimes int) string {
	s := fmt.Sprint((centimes + 50) / 100)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s + " MAD"
}

func dates(from, to day.Day) string { return from.Text() + " to " + to.Text() }

func (s *Service) tell(ctx context.Context, tx pgx.Tx, person, kind, title, text, link, about string) error {
	if person == "" {
		return nil
	}
	n := contract.Notice{ID: kit.ID("not"), Person: person, Kind: kind, Title: title, Text: text, Link: link}
	n, err := kit.One[contract.Notice](ctx, tx, "", `INSERT INTO notices (id, person, kind, title, text, link, about) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, person, kind, title, text, link, read, at`, n.ID, person, kind, title, text, link, about)
	if err != nil {
		return err
	}
	return s.bus.Emit(ctx, tx, contract.NoticeMade, person, n)
}

type say func(kind, title, text, link string) error

// Listen turns events into words for the people they matter to.
func (s *Service) Listen(ctx context.Context) error {
	copyOf := func(table string) string {
		return `INSERT INTO ` + table + ` (id, body) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET body = excluded.body`
	}
	kit.On(s.bus, contract.PersonSaved, func(ctx context.Context, e kit.Event, p contract.Person) error {
		_, err := s.db.Exec(ctx, copyOf("people"), p.ID, p)
		return err
	})
	kit.On(s.bus, contract.HomeSaved, func(ctx context.Context, e kit.Event, h contract.Home) error {
		_, err := s.db.Exec(ctx, copyOf("homes"), h.ID, h)
		return err
	})
	trip := func(name string, f func(ctx context.Context, tx pgx.Tx, t contract.Trip, guest, host say) error) {
		kit.On(s.bus, name, func(ctx context.Context, e kit.Event, t contract.Trip) error {
			return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
				to := func(person string) say {
					return func(kind, title, text, link string) error {
						return s.tell(ctx, tx, person, kind, title, text, link, t.ID)
					}
				}
				return f(ctx, tx, t, to(t.GuestID), to(t.HostID))
			})
		})
	}
	trip(contract.TripAsked, func(_ context.Context, _ pgx.Tx, t contract.Trip, _, host say) error {
		return host("ASK", t.Guest+" would like to stay", fmt.Sprintf("%s, %s. Please answer within a day.", t.Home, dates(t.From, t.To)), "/host")
	})
	trip(contract.TripHeld, func(ctx context.Context, tx pgx.Tx, t contract.Trip, guest, _ say) error {
		// Only news when the host had to say yes first. Otherwise the guest has just pressed the button.
		asked, err := kit.Value[bool](ctx, tx, `SELECT true FROM notices WHERE about = $1 AND kind = 'ASK' LIMIT 1`, t.ID)
		if err != nil || !asked {
			return err
		}
		return guest("YES", "The host said yes", t.Home+" is held for you for 24 hours. Pay to make it yours.", "/trips/"+t.ID)
	})
	trip(contract.TripConfirmed, func(_ context.Context, _ pgx.Tx, t contract.Trip, guest, host say) error {
		if err := guest("BOOKED", t.Place+" is yours", fmt.Sprintf("%s, %s. The key is in your trip.", t.Home, dates(t.From, t.To)), "/trips/"+t.ID); err != nil {
			return err
		}
		return host("BOOKED", t.Guest+" booked "+t.Home, fmt.Sprintf("%s. You get %s.", dates(t.From, t.To), mad(t.Price.Host())), "/host/calendar")
	})
	trip(contract.TripDeclined, func(_ context.Context, _ pgx.Tx, t contract.Trip, guest, _ say) error {
		return guest("NO", "The host cannot take you this time", "Nothing was charged. There are other homes in "+t.Place+" on these nights.", fmt.Sprintf("/search?place=%s&from=%s&to=%s", t.Place, t.From, t.To))
	})
	trip(contract.TripExpired, func(_ context.Context, _ pgx.Tx, t contract.Trip, guest, _ say) error {
		return guest("OVER", "The nights in "+t.Place+" are free again", "The time to finish was over. If the home is still free you can book it again.", "/stays/"+t.HomeID)
	})
	trip(contract.TripCancelled, func(_ context.Context, _ pgx.Tx, t contract.Trip, guest, host say) error {
		text := "Nothing was charged."
		if t.Refund > 0 {
			text = mad(t.Refund) + " is on the way back."
		} else if t.Price.Total > 0 && t.Refund == 0 && t.Until == nil {
			text = "The money does not come back, as the rules of this home say."
		}
		if err := guest("CANCELLED", "The trip to "+t.Place+" is cancelled", text, "/trips/"+t.ID); err != nil {
			return err
		}
		return host("CANCELLED", "The stay of "+t.Guest+" is cancelled", t.Home+", "+dates(t.From, t.To)+". The nights are free again.", "/host/calendar")
	})
	trip(contract.TripSoon, func(_ context.Context, _ pgx.Tx, t contract.Trip, guest, _ say) error {
		return guest("SOON", "Tomorrow you are in "+t.Place, "Your key works from 15:00. The way to the door is in your trip.", "/trips/"+t.ID+"/key")
	})
	trip(contract.TripDone, func(_ context.Context, _ pgx.Tx, t contract.Trip, guest, _ say) error {
		return guest("REVIEW", "How was "+t.Place+"?", "Tell the next guests about "+t.Home+".", "/trips/"+t.ID)
	})
	trip(contract.PlaceFree, func(_ context.Context, _ pgx.Tx, t contract.Trip, guest, _ say) error {
		return guest("NEXT", "You are next: "+t.Home, dates(t.From, t.To)+" became free. We hold it for you for 2 hours.", "/trips/"+t.ID)
	})
	kit.On(s.bus, contract.DoorOpened, func(ctx context.Context, e kit.Event, o contract.Opening) error {
		if !o.First {
			return nil
		}
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			return s.tell(ctx, tx, o.HostID, "DOOR", o.Who+" has arrived", "The door of "+o.Home+" was opened for the first time.", "/host", o.TripID)
		})
	})
	kit.On(s.bus, contract.SharePaid, func(ctx context.Context, e kit.Event, b contract.Bill) error {
		if len(b.Shares) < 2 || b.Latest == b.Guest || b.Paid == b.Total {
			return nil
		}
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			return s.tell(ctx, tx, b.GuestID, "PAID", b.Latest+" paid a part", fmt.Sprintf("%s: %s of %s are here.", b.Home, mad(b.Paid), mad(b.Total)), "/trips/"+b.TripID, b.TripID)
		})
	})
	kit.On(s.bus, contract.PayoutSent, func(ctx context.Context, e kit.Event, p contract.Payout) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			return s.tell(ctx, tx, p.HostID, "MONEY", mad(p.Amount)+" is on the way", "For the stay of "+p.Guest+" in "+p.Home+".", "/host", p.TripID)
		})
	})
	kit.On(s.bus, contract.ReviewMade, func(ctx context.Context, e kit.Event, r contract.Review) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			h, err := home(ctx, tx, r.HomeID)
			if err != nil {
				return err
			}
			return s.tell(ctx, tx, h.HostID, "STARS", fmt.Sprintf("%s gave %d of 5 stars", r.Person, r.Stars), "About "+h.Title+".", "/stays/"+h.ID, r.TripID)
		})
	})
	kit.On(s.bus, contract.AdviceMade, func(ctx context.Context, e kit.Event, a contract.Advice) error {
		return kit.Once(ctx, s.db, e, func(tx pgx.Tx) error {
			return s.tell(ctx, tx, a.HostID, "ADVICE", "A better price for "+a.Home, fmt.Sprintf("%s: %s instead of %s a night.", dates(a.From, a.To), mad(a.Better), mad(a.Now)), "/host", a.ID)
		})
	})
	return s.bus.Listen(ctx)
}

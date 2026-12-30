// Package contract holds what crosses a border: the events on Kafka and the
// shapes of the API. A service may change everything else on its own.
package contract

import (
	"time"

	"latchkey/internal/core/key"
	"latchkey/internal/core/price"
	"latchkey/internal/core/refund"
	"latchkey/internal/day"
)

// Events. The first word says who owns it.
const (
	PersonSaved = "person.saved" // Person

	HomeSaved  = "home.saved"  // Home, always complete
	HomeViewed = "home.viewed" // Seen
	SearchMade = "search.made" // Seen
	ReviewMade = "review.made" // Review

	TripAsked     = "trip.asked" // Trip: the host has to say yes first
	TripHeld      = "trip.held"  // Trip: the nights are reserved until they are paid
	TripConfirmed = "trip.confirmed"
	TripDeclined  = "trip.declined"
	TripExpired   = "trip.expired" // nobody paid in time
	TripCancelled = "trip.cancelled"
	TripSoon      = "trip.soon" // tomorrow
	TripDone      = "trip.done"
	NightsBlocked = "nights.blocked" // Trip without a guest: the host needs the home
	NightsOpened  = "nights.opened"
	PlaceFree     = "place.free"  // Offer: somebody on the waiting list is next
	DoorOpened    = "door.opened" // Opening

	BillOpened   = "bill.opened" // Bill
	SharePaid    = "share.paid"  // Bill
	BillPaid     = "bill.paid"
	BillRefunded = "bill.refunded"
	PayoutSent   = "payout.sent" // Payout

	MessageSent = "message.sent" // Message
	NoticeMade  = "notice.made"  // Notice

	AdviceMade  = "advice.made" // Advice
	AdviceTaken = "advice.taken"
)

// ---- People ----

type Person struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Photo     string    `json:"photo"`
	Town      string    `json:"town"`
	About     string    `json:"about"`
	Languages []string  `json:"languages"`
	Host      bool      `json:"host"`
	Since     time.Time `json:"since"`
}

type Me struct {
	Person
	Email string `json:"email"`
}

// ---- Homes ----

type Photo struct {
	URL string `json:"url"`
	Alt string `json:"alt"`
}

type Walk struct {
	To      string `json:"to"`
	Minutes int    `json:"minutes"`
}

// Facts are measured, not promised. Guests confirm them after a stay.
type Facts struct {
	Wifi    int    `json:"wifi"`  // Mbps
	Noise   int    `json:"noise"` // dB at night
	Steps   int    `json:"steps"` // from the street to the door of the flat
	Desk    bool   `json:"desk"`
	Walks   []Walk `json:"walks"`
	Checked int    `json:"checked"` // how many guests said "yes, this is right"
	Wrong   int    `json:"wrong"`
}

type Home struct {
	ID       string        `json:"id"`
	HostID   string        `json:"hostId"`
	Title    string        `json:"title"`
	Kind     string        `json:"kind"`
	Place    string        `json:"place"`
	Area     string        `json:"area"`
	Lat      float64       `json:"lat"`
	Lng      float64       `json:"lng"`
	Guests   int           `json:"guests"`
	Bedrooms int           `json:"bedrooms"`
	Beds     int           `json:"beds"`
	Baths    int           `json:"baths"`
	About    string        `json:"about"`
	Photos   []Photo       `json:"photos"`
	Perks    []string      `json:"perks"`
	Facts    Facts         `json:"facts"`
	Price    price.Rule    `json:"price"`
	Policy   refund.Policy `json:"policy"`
	Ask      bool          `json:"ask"` // the host wants to say yes first
	Live     bool          `json:"live"`
	Rating   float64       `json:"rating"`
	Reviews  int           `json:"reviews"`
}

// Card is a home in a list. Total and Nights are there when the search has dates.
type Card struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Kind     string   `json:"kind"`
	Place    string   `json:"place"`
	Area     string   `json:"area"`
	Lat      float64  `json:"lat"`
	Lng      float64  `json:"lng"`
	Photos   []Photo  `json:"photos"`
	Guests   int      `json:"guests"`
	Bedrooms int      `json:"bedrooms"`
	Perks    []string `json:"perks"`
	Facts    Facts    `json:"facts"`
	Rating   float64  `json:"rating"`
	Reviews  int      `json:"reviews"`
	Night    int      `json:"night"` // the lowest price of a night
	Total    int      `json:"total"` // for the dates of the search
	Nights   int      `json:"nights"`
	Loved    bool     `json:"loved"` // one of the best rated
	Ask      bool     `json:"ask"`
}

type Results struct {
	Homes []Card `json:"homes"`
	Count int    `json:"count"`
	Low   int    `json:"low"` // cheapest and dearest night without the price filter
	High  int    `json:"high"`
	Bars  []int  `json:"bars"` // how many homes in each step from low to high
}

type Town struct {
	Name  string  `json:"name"`
	Local string  `json:"local"` // in Arabic
	Line  string  `json:"line"`
	Homes int     `json:"homes"`
	From  int     `json:"from"`
	Photo string  `json:"photo"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

type HomePage struct {
	Home
	Host    Person `json:"host"`
	Loved   bool   `json:"loved"`
	Similar []Card `json:"similar"`
}

type Review struct {
	ID     string    `json:"id"`
	HomeID string    `json:"homeId"`
	TripID string    `json:"tripId"`
	Person string    `json:"person"`
	Photo  string    `json:"photo"`
	Town   string    `json:"town"`
	Stars  int       `json:"stars"`
	Text   string    `json:"text"`
	Right  bool      `json:"right"` // the measured facts were right
	At     time.Time `json:"at"`
}

type Reviews struct {
	Reviews []Review `json:"reviews"`
	Stars   []int    `json:"stars"` // how many with 1, 2, 3, 4 and 5 stars
	Words   []Word   `json:"words"` // what people talk about most
}
type Word struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

// Seen is a look at a home or a search. Demand counts them.
type Seen struct {
	Person string  `json:"person"`
	HomeID string  `json:"homeId"`
	Place  string  `json:"place"`
	From   day.Day `json:"from"`
	To     day.Day `json:"to"`
	Guests int     `json:"guests"`
}

// ---- Lists that friends choose from together ----

type List struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Mine   bool       `json:"mine"`
	Token  string     `json:"token"` // for the link that invites friends
	People []Voter    `json:"people"`
	Homes  []ListHome `json:"homes"`
}
type Voter struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Photo string `json:"photo"`
}
type ListHome struct {
	Card
	Yes  []string `json:"yes"` // people who voted for it
	No   []string `json:"no"`
	Note string   `json:"note"`
}

// ---- Trips ----

type TripState string

const (
	Asked     TripState = "ASKED"
	Held      TripState = "HELD"
	Confirmed TripState = "CONFIRMED"
	Finished  TripState = "DONE"
	Declined  TripState = "DECLINED"
	Expired   TripState = "EXPIRED"
	Cancelled TripState = "CANCELLED"
	Blocked   TripState = "BLOCKED"
)

type Trip struct {
	ID      string        `json:"id"`
	Code    string        `json:"code"` // what people say on the phone: MAR-7K2
	HomeID  string        `json:"homeId"`
	HostID  string        `json:"hostId"`
	GuestID string        `json:"guestId"`
	Guest   string        `json:"guest"`
	Home    string        `json:"home"`
	Place   string        `json:"place"`
	Photo   string        `json:"photo"`
	From    day.Day       `json:"from"`
	To      day.Day       `json:"to"`
	Guests  int           `json:"guests"`
	State   TripState     `json:"state"`
	Price   price.Quote   `json:"price"`
	Policy  refund.Policy `json:"policy"`
	Friends []string      `json:"friends"` // everybody who pays a part, the guest first
	Until   *time.Time    `json:"until"`   // held or asked until
	Refund  int           `json:"refund"`
	Why     string        `json:"why"`
	Made    time.Time     `json:"made"`

	Reviewed bool `json:"reviewed"` // the guest wrote about it
}

type Step struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

type TripPage struct {
	Trip
	Host      Person  `json:"host"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Area      string  `json:"area"`
	Mine      bool    `json:"mine"`      // I am the guest, not the host
	RefundNow int     `json:"refundNow"` // what comes back if it is cancelled now
	Steps     []Step  `json:"steps"`
}

// Calendar is what a guest sees before booking.
type Calendar struct {
	Today     day.Day       `json:"today"`
	Days      []CalendarDay `json:"days"`
	MinNights int           `json:"minNights"`
	Cleaning  int           `json:"cleaning"`
}
type CalendarDay struct {
	Day     day.Day `json:"day"`
	Price   int     `json:"price"`
	Free    bool    `json:"free"`
	Special bool    `json:"special"`
}

type Offer struct {
	Price   price.Quote   `json:"price"`
	Free    bool          `json:"free"`
	Cheaper []price.Start `json:"cheaper"`
	Refunds string        `json:"refunds"` // the promise of the host in words
	Until   *day.Day      `json:"until"`   // the last day with all money back
}

type Waiting struct {
	ID     string    `json:"id"`
	HomeID string    `json:"homeId"`
	Home   string    `json:"home"`
	Place  string    `json:"place"`
	Photo  string    `json:"photo"`
	Person string    `json:"person"`
	From   day.Day   `json:"from"`
	To     day.Day   `json:"to"`
	Guests int       `json:"guests"`
	Line   int       `json:"line"` // 1 means next
	TripID string    `json:"tripId"`
	Made   time.Time `json:"made"`
}

// Key opens the door of a home during a stay.
type Key struct {
	TripID string     `json:"tripId"`
	Home   string     `json:"home"`
	Place  string     `json:"place"`
	Area   string     `json:"area"`
	Photo  string     `json:"photo"`
	Holder string     `json:"holder"`
	State  key.State  `json:"state"`
	Opens  time.Time  `json:"opens"`
	Closes time.Time  `json:"closes"`
	Code   string     `json:"code"` // empty when the key does not work now
	Until  *time.Time `json:"until"`
	Mine   bool       `json:"mine"`
	Guide  *Guide     `json:"guide"`
	Shares []KeyShare `json:"shares"`
	Log    []Opening  `json:"log"`
}
type KeyShare struct {
	Token string `json:"token"`
	Name  string `json:"name"`
}
type Guide struct {
	Address string   `json:"address"`
	Steps   []string `json:"steps"`
	Wifi    string   `json:"wifi"`
	Pass    string   `json:"pass"`
	Phone   string   `json:"phone"`
}
type Opening struct {
	TripID string    `json:"tripId"`
	Who    string    `json:"who"`
	At     time.Time `json:"at"`
	First  bool      `json:"first"`
	HostID string    `json:"hostId"`
	Home   string    `json:"home"`
}

// ---- Money ----

type ShareState string

const (
	ToPay    ShareState = "OPEN"
	Paid     ShareState = "PAID"
	Back     ShareState = "BACK" // paid, and all or a part of it came back
	Released ShareState = "RELEASED"
)

type Share struct {
	Token  string     `json:"token"`
	Name   string     `json:"name"`
	Amount int        `json:"amount"`
	State  ShareState `json:"state"`
	Card   string     `json:"card"` // the last four digits
	Back   int        `json:"back"`
	PaidAt *time.Time `json:"paidAt"`
}

type Bill struct {
	TripID  string     `json:"tripId"`
	GuestID string     `json:"guestId"`
	HostID  string     `json:"hostId"`
	Guest   string     `json:"guest"`
	Home    string     `json:"home"`
	Place   string     `json:"place"`
	Photo   string     `json:"photo"`
	From    day.Day    `json:"from"`
	To      day.Day    `json:"to"`
	Total   int        `json:"total"`
	Paid    int        `json:"paid"`
	Back    int        `json:"back"`
	State   string     `json:"state"` // OPEN, PAID, RELEASED, REFUNDED
	Until   *time.Time `json:"until"`
	Shares  []Share    `json:"shares"`
	Latest  string     `json:"latest"` // who paid last
}

type Payout struct {
	TripID string  `json:"tripId"`
	HostID string  `json:"hostId"`
	Guest  string  `json:"guest"`
	Home   string  `json:"home"`
	Amount int     `json:"amount"`
	Due    day.Day `json:"due"`
	State  string  `json:"state"` // PLANNED, SENT, STOPPED
}

type Earnings struct {
	Months  []Month  `json:"months"`
	Year    int      `json:"year"`
	Coming  int      `json:"coming"`
	Payouts []Payout `json:"payouts"`
}
type Month struct {
	Month  string `json:"month"`
	Sent   int    `json:"sent"`
	Coming int    `json:"coming"`
}

// ---- Messages and notices ----

type Thread struct {
	ID     string    `json:"id"`
	HomeID string    `json:"homeId"`
	Home   string    `json:"home"`
	Photo  string    `json:"photo"`
	With   Voter     `json:"with"`
	Last   string    `json:"last"`
	At     time.Time `json:"at"`
	Unread int       `json:"unread"`
}
type Message struct {
	ID       string    `json:"id"`
	ThreadID string    `json:"threadId"`
	From     string    `json:"from"`
	To       string    `json:"to"`
	Text     string    `json:"text"`
	Auto     bool      `json:"auto"` // answered from the facts of the home
	At       time.Time `json:"at"`
}
type ThreadPage struct {
	Thread
	Messages []Message `json:"messages"`
}
type Notice struct {
	ID     string    `json:"id"`
	Person string    `json:"person"`
	Kind   string    `json:"kind"`
	Title  string    `json:"title"`
	Text   string    `json:"text"`
	Link   string    `json:"link"`
	Read   bool      `json:"read"`
	At     time.Time `json:"at"`
}

// ---- Demand ----

type Advice struct {
	ID     string  `json:"id"`
	HomeID string  `json:"homeId"`
	HostID string  `json:"hostId"`
	Home   string  `json:"home"`
	Photo  string  `json:"photo"`
	From   day.Day `json:"from"`
	To     day.Day `json:"to"`
	Now    int     `json:"now"`
	Better int     `json:"better"`
	Why    string  `json:"why"`
	State  string  `json:"state"` // OPEN, TAKEN, DROPPED
}
type Demand struct {
	Days  []DemandDay `json:"days"`
	Views []Views     `json:"views"` // how often the page of the home was opened, the last 14 days
	Usual int         `json:"usual"` // people who look for a normal night in this town
}
type Views struct {
	Day   day.Day `json:"day"`
	Count int     `json:"count"`
}
type DemandDay struct {
	Day      day.Day `json:"day"`
	Searches int     `json:"searches"` // people who looked for this night in this town
	Price    int     `json:"price"`
	Others   int     `json:"others"` // the middle price of homes like this one
	Booked   bool    `json:"booked"`
}
type Trend struct {
	Place    string  `json:"place"`
	Searches int     `json:"searches"`
	From     day.Day `json:"from"`
	To       day.Day `json:"to"`
}

// News is what a browser hears over the live connection: what to load again, and maybe a sentence.
type News struct {
	Tags  []string `json:"tags"`
	Title string   `json:"title,omitempty"`
	Text  string   `json:"text,omitempty"`
	Link  string   `json:"link,omitempty"`
	ID    string   `json:"id,omitempty"`
}

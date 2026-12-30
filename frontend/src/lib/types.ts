// Written by "go run ./cmd/types" from the Go contract. Do not edit.

export type Advice = {
  id: string;
  homeId: string;
  hostId: string;
  home: string;
  photo: string;
  from: string;
  to: string;
  now: number;
  better: number;
  why: string;
  state: string;
};

export type Answer = {
  id: string;
  yes: boolean;
  why: string;
};

export type Ask = {
  id: string;
  from: string;
  to: string;
  guests: number;
};

export type Bill = {
  tripId: string;
  guestId: string;
  hostId: string;
  guest: string;
  home: string;
  place: string;
  photo: string;
  from: string;
  to: string;
  total: number;
  paid: number;
  back: number;
  state: string;
  until: string | null;
  shares: Share[];
  latest: string;
};

export type Block = {
  id: string;
  from: string;
  to: string;
  why: string;
};

export type Book = {
  homeId: string;
  from: string;
  to: string;
  guests: number;
  friends: string[];
  note: string;
};

export type ByID = {
  id: string;
};

export type ByToken = {
  token: string;
};

export type Calendar = {
  today: string;
  days: CalendarDay[];
  minNights: number;
  cleaning: number;
};

export type CalendarDay = {
  day: string;
  price: number;
  free: boolean;
  special: boolean;
};

export type Cancel = {
  id: string;
  why: string;
};

export type Card = {
  id: string;
  title: string;
  kind: string;
  place: string;
  area: string;
  lat: number;
  lng: number;
  photos: Photo[];
  guests: number;
  bedrooms: number;
  perks: string[];
  facts: Facts;
  rating: number;
  reviews: number;
  night: number;
  total: number;
  nights: number;
  loved: boolean;
  ask: boolean;
};

export type Change = {
  name: string;
  town: string;
  about: string;
  languages: string[];
};

export type Decide = {
  id: string;
  yes: boolean;
};

export type Demand = {
  days: DemandDay[];
  views: Views[];
  usual: number;
};

export type DemandDay = {
  day: string;
  searches: number;
  price: number;
  others: number;
  booked: boolean;
};

export type Divide = {
  id: string;
  parts: Part[];
};

export type Done = {
  ok: boolean;
};

export type Draft = {
  id: string;
  title: string;
  kind: string;
  place: string;
  area: string;
  lat: number;
  lng: number;
  guests: number;
  bedrooms: number;
  beds: number;
  baths: number;
  about: string;
  photos: Photo[];
  perks: string[];
  facts: Facts;
  base: number;
  weekend: number;
  cleaning: number;
  min: number;
  policy: Policy;
  ask: boolean;
  live: boolean;
};

export type Earnings = {
  months: Month[];
  year: number;
  coming: number;
  payouts: Payout[];
};

export type Enter = {
  email: string;
  password: string;
};

export type Facts = {
  wifi: number;
  noise: number;
  steps: number;
  desk: boolean;
  walks: Walk[];
  checked: number;
  wrong: number;
};

export type Fault = {
  message: string;
  field?: string;
};

export type Guide = {
  address: string;
  steps: string[];
  wifi: string;
  pass: string;
  phone: string;
};

export type Health = {
  version: string;
  services: ServiceHealth[];
  traces: string;
};

export type Home = {
  id: string;
  hostId: string;
  title: string;
  kind: string;
  place: string;
  area: string;
  lat: number;
  lng: number;
  guests: number;
  bedrooms: number;
  beds: number;
  baths: number;
  about: string;
  photos: Photo[];
  perks: string[];
  facts: Facts;
  price: Rule;
  policy: Policy;
  ask: boolean;
  live: boolean;
  rating: number;
  reviews: number;
};

export type HomePage = {
  id: string;
  hostId: string;
  title: string;
  kind: string;
  place: string;
  area: string;
  lat: number;
  lng: number;
  guests: number;
  bedrooms: number;
  beds: number;
  baths: number;
  about: string;
  photos: Photo[];
  perks: string[];
  facts: Facts;
  price: Rule;
  policy: Policy;
  ask: boolean;
  live: boolean;
  rating: number;
  reviews: number;
  host: Person;
  loved: boolean;
  similar: Card[];
};

export type InLine = {
  homeId: string;
  from: string;
  to: string;
  guests: number;
};

export type Join = {
  name: string;
  email: string;
  password: string;
};

export type Keep = {
  id: string;
  homeId: string;
  on: boolean;
};

export type Key = {
  tripId: string;
  home: string;
  place: string;
  area: string;
  photo: string;
  holder: string;
  state: State;
  opens: string;
  closes: string;
  code: string;
  until: string | null;
  mine: boolean;
  guide: Guide | null;
  shares: KeyShare[];
  log: Opening[];
};

export type KeyShare = {
  token: string;
  name: string;
};

export type List = {
  id: string;
  name: string;
  mine: boolean;
  token: string;
  people: Voter[];
  homes: ListHome[];
};

export type ListHome = {
  id: string;
  title: string;
  kind: string;
  place: string;
  area: string;
  lat: number;
  lng: number;
  photos: Photo[];
  guests: number;
  bedrooms: number;
  perks: string[];
  facts: Facts;
  rating: number;
  reviews: number;
  night: number;
  total: number;
  nights: number;
  loved: boolean;
  ask: boolean;
  yes: string[];
  no: string[];
  note: string;
};

export type Me = {
  id: string;
  name: string;
  photo: string;
  town: string;
  about: string;
  languages: string[];
  host: boolean;
  since: string;
  email: string;
};

export type Message = {
  id: string;
  threadId: string;
  from: string;
  to: string;
  text: string;
  auto: boolean;
  at: string;
};

export type MoneyCard = {
  token: string;
  number: string;
  month: number;
  year: number;
  code: string;
};

export type Month = {
  month: string;
  sent: number;
  coming: number;
};

export type NewList = {
  name: string;
  homeId: string;
};

export type NewPhoto = {
  data: string;
};

export type NewReview = {
  id: string;
  tripId: string;
  stars: number;
  text: string;
  right: boolean;
};

export type NewShare = {
  id: string;
  name: string;
};

export type News = {
  tags: string[];
  title?: string;
  text?: string;
  link?: string;
  id?: string;
};

export type Night = {
  day: string;
  price: number;
};

export type Notice = {
  id: string;
  person: string;
  kind: string;
  title: string;
  text: string;
  link: string;
  read: boolean;
  at: string;
};

export type Offer = {
  price: Quote;
  free: boolean;
  cheaper: Start[];
  refunds: string;
  until: string | null;
};

export type OneShare = {
  id: string;
  token: string;
};

export type Opening = {
  tripId: string;
  who: string;
  at: string;
  first: boolean;
  hostId: string;
  home: string;
};

export type Part = {
  name: string;
  amount: number;
};

export type PayPage = {
  bill: Bill;
  share: Share;
};

export type Payout = {
  tripId: string;
  hostId: string;
  guest: string;
  home: string;
  amount: number;
  due: string;
  state: string;
};

export type Person = {
  id: string;
  name: string;
  photo: string;
  town: string;
  about: string;
  languages: string[];
  host: boolean;
  since: string;
};

export type Photo = {
  url: string;
  alt: string;
};

export type Policy = "FLEXIBLE" | "MEDIUM" | "FIRM";

export type PostAnswer = {
  text: string;
};

export type PostStart = {
  homeId: string;
  text: string;
};

export type Question = {
  id: string;
  text: string;
};

export type Quote = {
  nights: Night[];
  stay: number;
  discount: number;
  percent: number;
  cleaning: number;
  service: number;
  total: number;
};

export type Reply = {
  id: string;
  text: string;
};

export type Results = {
  homes: Card[];
  count: number;
  low: number;
  high: number;
  bars: number[];
};

export type Review = {
  id: string;
  homeId: string;
  tripId: string;
  person: string;
  photo: string;
  town: string;
  stars: number;
  text: string;
  right: boolean;
  at: string;
};

export type Reviews = {
  reviews: Review[];
  stars: number[];
  words: Word[];
};

export type Rule = {
  base: number;
  weekend: number;
  cleaning: number;
  minNights: number;
  special?: Record<string, number>;
};

export type Search = {
  place: string;
  from: string;
  to: string;
  guests: number;
  kind: string;
  theme: string;
  perks: string[];
  min: number;
  max: number;
  rooms: number;
  wifi: number;
  noise: number;
  steps: boolean;
  loved: boolean;
  sort: string;
  north: number;
  south: number;
  east: number;
  west: number;
};

export type ServiceHealth = {
  name: string;
  up: boolean;
  ms: number;
};

export type SetGuide = {
  id: string;
  address: string;
  steps: string[];
  wifi: string;
  pass: string;
  phone: string;
};

export type SetPrice = {
  id: string;
  from: string;
  to: string;
  price: number;
};

export type Share = {
  token: string;
  name: string;
  amount: number;
  state: ShareState;
  card: string;
  back: number;
  paidAt: string | null;
};

export type ShareState = "OPEN" | "PAID" | "BACK" | "RELEASED";

export type Start = {
  from: string;
  to: string;
  total: number;
};

export type State = "EARLY" | "READY" | "OVER";

export type Step = {
  at: string;
  text: string;
};

export type Thread = {
  id: string;
  homeId: string;
  home: string;
  photo: string;
  with: Voter;
  last: string;
  at: string;
  unread: number;
};

export type ThreadPage = {
  id: string;
  homeId: string;
  home: string;
  photo: string;
  with: Voter;
  last: string;
  at: string;
  unread: number;
  messages: Message[];
};

export type Town = {
  name: string;
  local: string;
  line: string;
  homes: number;
  from: number;
  photo: string;
  lat: number;
  lng: number;
};

export type Trend = {
  place: string;
  searches: number;
  from: string;
  to: string;
};

export type Trip = {
  id: string;
  code: string;
  homeId: string;
  hostId: string;
  guestId: string;
  guest: string;
  home: string;
  place: string;
  photo: string;
  from: string;
  to: string;
  guests: number;
  state: TripState;
  price: Quote;
  policy: Policy;
  friends: string[];
  until: string | null;
  refund: number;
  why: string;
  made: string;
  reviewed: boolean;
};

export type TripPage = {
  id: string;
  code: string;
  homeId: string;
  hostId: string;
  guestId: string;
  guest: string;
  home: string;
  place: string;
  photo: string;
  from: string;
  to: string;
  guests: number;
  state: TripState;
  price: Quote;
  policy: Policy;
  friends: string[];
  until: string | null;
  refund: number;
  why: string;
  made: string;
  reviewed: boolean;
  host: Person;
  lat: number;
  lng: number;
  area: string;
  mine: boolean;
  refundNow: number;
  steps: Step[];
};

export type TripState = "ASKED" | "HELD" | "CONFIRMED" | "DONE" | "DECLINED" | "EXPIRED" | "CANCELLED" | "BLOCKED";

export type Views = {
  day: string;
  count: number;
};

export type Vote = {
  id: string;
  homeId: string;
  yes: boolean | null;
};

export type Voter = {
  id: string;
  name: string;
  photo: string;
};

export type Waiting = {
  id: string;
  homeId: string;
  home: string;
  place: string;
  photo: string;
  person: string;
  from: string;
  to: string;
  guests: number;
  line: number;
  tripId: string;
  made: string;
};

export type Walk = {
  to: string;
  minutes: number;
};

export type Wish = {
  text: string;
};

export type Word = {
  word: string;
  count: number;
};

export type WordsWish = {
  place: string;
  kind: string;
  guests: number;
  max: number;
  perks: string[];
  quiet: boolean;
  wifi: boolean;
  steps: boolean;
  from: string;
  to: string;
  heard: string[];
};

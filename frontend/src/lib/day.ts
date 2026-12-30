/** A calendar day looks like 2027-03-14, the same as in the API. Days compare and sort as text. */
export type Day = string;

const stamp = (d: Day) => Date.parse(`${d}T00:00:00Z`);
export const add = (d: Day, n: number): Day => new Date(stamp(d) + n * 864e5).toISOString().slice(0, 10);
export const nights = (from: Day, to: Day) => Math.round((stamp(to) - stamp(from)) / 864e5);
/** The clock of all homes: Morocco keeps GMT all year since 20 September 2026. Older browsers still add an hour, so it is not asked by name. */
export const zone = "UTC";
/** Today in Morocco. */
export const today = (now = new Date()): Day => new Intl.DateTimeFormat("en-CA", { timeZone: zone, year: "numeric", month: "2-digit", day: "2-digit" }).format(now);
export const between = (from: Day, to: Day): Day[] => Array.from({ length: Math.max(0, nights(from, to)) }, (_, i) => add(from, i));

const say = (o: Intl.DateTimeFormatOptions) => {
  const f = new Intl.DateTimeFormat("en-GB", { ...o, timeZone: "UTC" });
  return (d: Day) => (d ? f.format(stamp(d)) : "");
};
export const long = say({ weekday: "short", day: "numeric", month: "short" });
export const short = say({ day: "numeric", month: "short" });
export const full = say({ weekday: "long", day: "numeric", month: "long", year: "numeric" });
export const monthName = say({ month: "long", year: "numeric" });
export const monthShort = say({ month: "short" });
export const dayNumber = (d: Day) => Number(d.slice(8));
/** 14 to 17 Mar, or 30 Mar to 2 Apr. */
export const span = (from: Day, to: Day) => (from.slice(0, 7) === to.slice(0, 7) ? `${dayNumber(from)} to ${short(to)}` : `${short(from)} to ${short(to)}`);

/** The first day of a month, some months away. */
export const month = (d: Day, away = 0): Day => new Date(Date.UTC(Number(d.slice(0, 4)), Number(d.slice(5, 7)) - 1 + away, 1)).toISOString().slice(0, 10);
/** The weeks of a month, Monday first. Empty places are null. */
export function weeks(first: Day): (Day | null)[] {
  const lead = (new Date(stamp(first)).getUTCDay() + 6) % 7;
  return [...Array<null>(lead).fill(null), ...between(first, month(first, 1))];
}
export const weekend = (d: Day) => [5, 6].includes(new Date(stamp(d)).getUTCDay());

import { zone } from "@/lib/day";

/** Money is in centimes everywhere. People see whole dirhams. */
const whole = new Intl.NumberFormat("en-GB", { maximumFractionDigits: 0 });
export const count = (n: number) => whole.format(n);
export const mad = (centimes: number) => `${whole.format(Math.round(centimes / 100))} MAD`;
/** Shares of a bill may not be whole, so they keep their centimes. */
export const exact = (centimes: number) => (centimes % 100 ? `${new Intl.NumberFormat("en-GB", { minimumFractionDigits: 2 }).format(centimes / 100)} MAD` : mad(centimes));
export const plural = (n: number, one: string, many = `${one}s`) => `${count(n)} ${n === 1 ? one : many}`;
export const initials = (name: string) => name.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0]!.toUpperCase()).join("");
export const firstName = (name: string) => name.split(" ")[0]!;

const clock = new Intl.DateTimeFormat("en-GB", { hour: "2-digit", minute: "2-digit", timeZone: zone });
const date = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", timeZone: zone });
export const time = (iso: string) => clock.format(new Date(iso));
export const moment = (iso: string) => `${date.format(new Date(iso))}, ${time(iso)}`;
export const monthYear = (iso: string) => new Intl.DateTimeFormat("en-GB", { month: "long", year: "numeric" }).format(new Date(iso));

export function ago(iso: string, now = Date.now()) {
  const m = Math.round((now - Date.parse(iso)) / 6e4);
  if (m < 1) return "just now";
  if (m < 60) return `${m} min ago`;
  if (m < 60 * 24) return `${Math.round(m / 60)} h ago`;
  if (m < 60 * 24 * 7) return plural(Math.round(m / 1440), "day") + " ago";
  return date.format(new Date(iso));
}
/** How long until then: 1:42:08, or 23 h. */
export function left(iso: string, now: number) {
  const s = Math.max(0, Math.floor((Date.parse(iso) - now) / 1000));
  if (s >= 6 * 3600) return `${Math.floor(s / 3600)} h`;
  const two = (n: number) => String(n).padStart(2, "0");
  return s >= 3600 ? `${Math.floor(s / 3600)}:${two(Math.floor((s % 3600) / 60))}:${two(s % 60)}` : `${Math.floor(s / 60)}:${two(s % 60)}`;
}

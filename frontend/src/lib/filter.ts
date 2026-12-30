import type { Filter } from "@/store/api";
import type { WordsWish } from "@/lib/types";

const texts = ["place", "from", "to", "kind", "theme", "sort"] as const;
const numbers = ["guests", "min", "max", "rooms", "wifi", "noise", "north", "south", "east", "west"] as const;
const flags = ["steps", "loved"] as const;

/** The filters live in the address, so a search can be sent to a friend and the back button works. */
export function read(q: { get(k: string): string | null }): Filter {
  const f: Record<string, unknown> = {};
  for (const k of texts) if (q.get(k)) f[k] = q.get(k);
  for (const k of numbers) if (q.get(k) && !Number.isNaN(Number(q.get(k)))) f[k] = Number(q.get(k));
  for (const k of flags) if (q.get(k) === "true") f[k] = true;
  if (q.get("perks")) f.perks = q.get("perks")!.split(",");
  return f as Filter;
}
export function write(f: Filter): string {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(f)) if (v && !(Array.isArray(v) && !v.length)) q.set(k, String(v));
  const s = q.toString();
  return s ? `?${s}` : "";
}
/** Dates and guests go along from page to page. */
export const stay = (f: Filter) => write({ from: f.from, to: f.to, guests: f.guests });

/** What a sentence means, as filters. */
export const fromWish = (w: WordsWish): Filter => ({
  place: w.place || undefined, kind: w.kind || undefined, guests: w.guests || undefined, max: w.max || undefined, perks: w.perks?.length ? w.perks : undefined,
  noise: w.quiet ? 28 : undefined, wifi: w.wifi ? 50 : undefined, steps: w.steps || undefined, from: w.from || undefined, to: w.to || undefined,
});
/** How many filters are on, without place, dates and guests. */
export const on = (f: Filter) => (f.perks?.length ?? 0) + [f.kind, f.min || f.max, f.rooms, f.wifi, f.noise, f.steps, f.loved].filter(Boolean).length;

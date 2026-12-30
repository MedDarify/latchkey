import { add, type Day } from "@/lib/day";

/**
 * The rules of choosing nights. The first press is the day of arrival and the second is the day of leaving.
 * `taken` says which nights are not free: nobody can sleep on them, but you can still leave on such a day.
 */
export function picker({ from, to, now, last, taken = () => false, minNights = 1 }: { from: Day; to: Day; now: Day; last: Day; taken?: (d: Day) => boolean; minNights?: number }) {
  /** The latest day to leave when you arrive on a day: the first night that somebody else has. */
  const edge = (d: Day) => {
    while (d < last && !taken(d)) d = add(d, 1);
    return d;
  };
  const picking = Boolean(from && !to);
  const end = picking ? edge(from) : "";
  /** You can arrive on a day when enough nights after it are free too. */
  const arrive = (d: Day) => d >= now && d < last && edge(d) >= add(d, minNights);
  const leave = (d: Day) => picking && d >= add(from, minNights) && d <= end;
  const can = (d: Day) => leave(d) || (arrive(d) && !(picking && d > from && d <= end));
  return { can, leave };
}

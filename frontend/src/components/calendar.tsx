"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";
import { cn } from "cn";
import { Button } from "@/components/ui/button";
import { add, type Day, dayNumber, full, month, monthName, today, weeks } from "@/lib/day";
import { picker } from "@/lib/pick";

export type Range = { from: Day; to: Day };

/** Two months to choose nights from. The rules are in lib/pick.ts. */
export function Calendar({ value, onChange, taken, price, months = 2, minNights = 1, className }: { value: Range; onChange: (r: Range) => void; taken?: (d: Day) => boolean; price?: (d: Day) => string; months?: 1 | 2; minNights?: number; className?: string }) {
  const now = today();
  const [at, setAt] = useState(() => month(value.from || now));
  const [over, setOver] = useState<Day>("");
  const last = add(now, 365);
  const { can, leave } = picker({ ...value, now, last, taken, minNights });
  const pick = (d: Day) => {
    if (leave(d)) onChange({ from: value.from, to: d });
    else if (can(d)) onChange({ from: d, to: "" });
  };
  const until = value.to || (leave(over) ? over : "");

  return (
    <div className={cn("select-none", className)} onPointerLeave={() => setOver("")}>
      <div className={cn("grid gap-x-10 gap-y-6", months === 2 && "sm:grid-cols-2")}>
        {[0, months - 1].slice(0, months).map((n) => {
          const m = month(at, n);
          return (
            <div key={n} className={cn(n === 1 && "hidden sm:block")}>
              <div className="mb-3 flex h-9 items-center justify-between">
                {n === 0 ? (
                  <Button variant="ghost" size="icon-sm" aria-label="Month before" disabled={at <= month(now)} onClick={() => setAt(month(at, -1))}>
                    <ChevronLeft />
                  </Button>
                ) : (
                  <span className="size-9" />
                )}
                <span className="font-medium">{monthName(m)}</span>
                <Button variant="ghost" size="icon-sm" aria-label="Next month" className={cn(n === 0 && months === 2 && "sm:invisible")} disabled={month(at, 1) > last} onClick={() => setAt(month(at, 1))}>
                  <ChevronRight />
                </Button>
              </div>
              <div className="grid grid-cols-7 text-center">
                {["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"].map((d) => (
                  <span key={d} className="pb-1.5 text-xs text-soft">
                    {d}
                  </span>
                ))}
                {weeks(m).map((d, i) => {
                  if (!d) return <span key={i} />;
                  const ok = can(d);
                  const start = d === value.from;
                  const stop = d === until;
                  const inside = Boolean(until) && d > value.from && d < until;
                  return (
                    <button
                      key={d}
                      type="button"
                      disabled={!ok && !start}
                      aria-pressed={start || stop}
                      aria-label={`${full(d)}${price && ok ? `, ${price(d)} MAD` : ""}${ok || start ? "" : ", not free"}`}
                      onClick={() => pick(d)}
                      onPointerEnter={() => setOver(d)}
                      className={cn(
                        "ring-focus relative isolate my-px grid place-items-center text-[0.9rem] focus-visible:z-10",
                        price ? "h-13" : "h-11",
                        inside && "bg-zellige-soft",
                        start && until && "bg-[linear-gradient(90deg,transparent_50%,var(--zellige-soft)_50%)]",
                        stop && "bg-[linear-gradient(90deg,var(--zellige-soft)_50%,transparent_50%)]",
                        !ok && !start && "text-soft/50 line-through",
                      )}
                    >
                      <span className={cn("grid aspect-square h-full max-w-full place-content-center rounded-xl leading-none", start || stop ? "bg-zellige text-zellige-on" : ok && "hover:ring-[1.5px] hover:ring-ink/60")}>
                        <span className="figure font-medium">{dayNumber(d)}</span>
                        {price && ok && <span className={cn("figure mt-1 text-[0.65rem]", start || stop ? "" : "text-soft")}>{price(d)}</span>}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

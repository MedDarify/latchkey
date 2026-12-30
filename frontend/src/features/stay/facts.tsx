import { Footprints, Laptop } from "lucide-react";
import { plural } from "@/lib/format";
import { noise, speed, stairs } from "@/lib/names";
import type { Facts as F } from "@/lib/types";

function Scale({ name, value, unit, at, says, ends }: { name: string; value: string; unit: string; at: number; says: string; ends: [string, string] }) {
  return (
    <div>
      <h3 className="text-sm font-normal text-soft">{name}</h3>
      <p className="figure mt-1 text-[1.65rem] leading-none font-semibold tracking-[-0.02em]">
        {value} <span className="text-base font-normal tracking-normal text-soft">{unit}</span>
      </p>
      <div className="relative mt-4 h-1.5 rounded-full bg-well" aria-hidden>
        <span className="absolute inset-y-0 left-0 rounded-full bg-zellige" style={{ width: `${Math.min(100, Math.max(4, at * 100))}%` }} />
      </div>
      <p className="mt-1.5 flex justify-between text-xs text-soft" aria-hidden>
        <span>{ends[0]}</span>
        <span>{ends[1]}</span>
      </p>
      <p className="mt-2 text-sm">{says}</p>
    </div>
  );
}

/** What was measured in the house. Guests say after their stay if it is right. */
export function FactsPanel({ facts }: { facts: F }) {
  const right = facts.checked - facts.wrong;
  return (
    <section className="rounded-2xl bg-panel p-6 sm:p-8">
      <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
        <h2 className="text-xl">Measured in the house</h2>
        <p className="text-sm text-soft">{facts.checked ? `${right} of ${plural(facts.checked, "guest")} said that this is right` : "No guest has checked this yet"}</p>
      </div>
      <div className="mt-6 grid gap-x-10 gap-y-8 sm:grid-cols-3">
        <Scale name="Noise at night" value={String(facts.noise)} unit="dB" at={(facts.noise - 15) / 30} says={noise(facts.noise)} ends={["Silent", "Busy"]} />
        <Scale name="Wifi" value={facts.wifi ? String(facts.wifi) : "None"} unit={facts.wifi ? "Mbps" : ""} at={facts.wifi / 120} says={speed(facts.wifi)} ends={["0", "120"]} />
        <Scale name="Stairs to the bed" value={String(facts.steps)} unit={facts.steps === 1 ? "step" : "steps"} at={facts.steps / 60} says={stairs(facts.steps)} ends={["None", "60"]} />
      </div>
      <ul className="mt-7 flex flex-wrap gap-x-7 gap-y-2.5 border-t pt-5 text-sm">
        {facts.walks.map((w) => (
          <li key={w.to} className="flex items-center gap-2">
            <Footprints className="size-4 text-zellige-ink" aria-hidden /> {w.to}, <span className="figure text-soft">{w.minutes} min on foot</span>
          </li>
        ))}
        {facts.desk && (
          <li className="flex items-center gap-2">
            <Laptop className="size-4 text-zellige-ink" aria-hidden /> A desk with a real chair
          </li>
        )}
      </ul>
    </section>
  );
}

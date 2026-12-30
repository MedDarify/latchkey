"use client";

import { Accessibility, SlidersHorizontal, Volume1, Wifi } from "lucide-react";
import { useState } from "react";
import { cn } from "cn";
import TrimRange from "@/components/bits/TrimRange";
import { Counter } from "@/components/search-bar";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { on } from "@/lib/filter";
import { mad, plural } from "@/lib/format";
import { useStill } from "@/lib/hooks";
import { kinds, noise as noiseName, perks } from "@/lib/names";
import type { Results } from "@/lib/types";
import { type Filter, useHomesQuery } from "@/store/api";

export const Chip = ({ on, children, ...props }: { on: boolean } & React.ComponentProps<"button">) => (
  <button type="button" aria-pressed={on} {...props} className={cn("ring-focus inline-flex h-10 shrink-0 items-center gap-2 rounded-full border px-4 text-sm transition-colors [&_svg]:size-4", on ? "border-zellige bg-zellige-soft font-medium text-zellige-ink" : "border-ink/20 hover:border-ink/60", props.className)}>
    {children}
  </button>
);

const Choice = ({ options, value, onChange, label }: { options: [number, string][]; value: number; onChange: (n: number) => void; label: string }) => (
  <div className="flex flex-wrap gap-2" role="group" aria-label={label}>
    {options.map(([v, name]) => (
      <Chip key={v} on={value === v} onClick={() => onChange(v)}>
        {name}
      </Chip>
    ))}
  </div>
);

/** The quick filters above the list, and all others behind one button. */
export function Filters({ f, set, results }: { f: Filter; set: (f: Filter) => void; results?: Results }) {
  const [open, setOpen] = useState(false);
  const n = on(f);
  return (
    <>
      <Chip on={n > 0} onClick={() => setOpen(true)}>
        <SlidersHorizontal /> Filters
        {n > 0 && <span className="figure grid size-5 place-items-center rounded-full bg-zellige text-xs text-zellige-on">{n}</span>}
      </Chip>
      <Chip on={f.noise === 28} onClick={() => set({ ...f, noise: f.noise === 28 ? undefined : 28 })}>
        <Volume1 /> Quiet at night
      </Chip>
      <Chip on={f.wifi === 50} onClick={() => set({ ...f, wifi: f.wifi === 50 ? undefined : 50 })}>
        <Wifi /> Fast wifi
      </Chip>
      <Chip on={!!f.steps} onClick={() => set({ ...f, steps: f.steps ? undefined : true })}>
        <Accessibility /> No stairs
      </Chip>
      {["POOL", "KITCHEN", "SEA_VIEW"].map((p) => {
        const Icon = perks[p]!.icon;
        const has = !!f.perks?.includes(p);
        return (
          <Chip key={p} on={has} onClick={() => set({ ...f, perks: has ? f.perks!.filter((x) => x !== p) : [...(f.perks ?? []), p] })}>
            <Icon /> {perks[p]!.name}
          </Chip>
        );
      })}
      {open && <All f={f} set={set} results={results} close={() => setOpen(false)} />}
    </>
  );
}

const Part = ({ title, line, children }: { title: string; line?: string; children: React.ReactNode }) => (
  <section className="border-t py-6 first:border-0 first:pt-0">
    <h3 className="text-base">{title}</h3>
    {line && <p className="mt-0.5 text-sm text-soft">{line}</p>}
    <div className="mt-4">{children}</div>
  </section>
);

function All({ f: first, set, results: before, close }: { f: Filter; set: (f: Filter) => void; results?: Results; close: () => void }) {
  const [f, change] = useState(first);
  // The number on the button follows what you choose, before you press it.
  const { data = before } = useHomesQuery(useStill(f, 250));
  const low = before?.low ?? 0;
  const high = Math.max(before?.high ?? 0, low + 10_000);
  const round = (n: number) => Math.round(n / 1000) * 1000;
  const toggle = (p: string) => change({ ...f, perks: f.perks?.includes(p) ? f.perks.filter((x) => x !== p) : [...(f.perks ?? []), p] });
  return (
    <Sheet open onOpenChange={(o) => !o && close()}>
      <SheetContent className="w-full gap-0 data-[side=right]:sm:max-w-lg">
        <SheetHeader className="border-b px-6 py-5">
          <SheetTitle className="text-xl">Filters</SheetTitle>
          <SheetDescription className="sr-only">Choose what the home must have</SheetDescription>
        </SheetHeader>
        <div className="flex-1 overflow-y-auto px-6 py-6">
          {before && before.bars.length > 1 && (
            <Part title="Price of a night" line="How many homes there are at each price">
              <TrimRange
                samples={before.bars}
                bars={before.bars.length}
                duration={high - low}
                step={1000}
                minLength={Math.min(10_000, (high - low) / 4)}
                defaultValue={[f.min ? Math.max(0, f.min - low) : 0, f.max ? Math.min(high - low, f.max - low) : high - low]}
                onCommit={([start, end]) => change({ ...f, min: start > 0 ? round(low + start) : undefined, max: end < high - low ? round(low + end) : undefined })}
                height={92}
                accentColor="var(--zellige)"
                mutedColor="var(--well)"
                inkColor="var(--ink)"
                surfaceColor="var(--sheet)"
                trackColor="transparent"
                showTimes={false}
                showRuler={false}
                showPreview={false}
                ariaLabel="Price of a night"
                handleLabels={["Lowest price", "Highest price"]}
                valueText={(n) => mad(low + n)}
              />
              <p className="figure mt-3 flex justify-between text-sm">
                <span>{mad(f.min ?? low)}</span>
                <span>{mad(f.max ?? high)}</span>
              </p>
            </Part>
          )}
          <Part title="Kind of home">
            <div className="flex flex-wrap gap-2">
              {Object.entries(kinds).map(([k, { one, icon: Icon }]) => (
                <Chip key={k} on={f.kind === k} onClick={() => change({ ...f, kind: f.kind === k ? undefined : k })}>
                  <Icon /> {one}
                </Chip>
              ))}
            </div>
          </Part>
          <Part title="Bedrooms">
            <div className="flex items-center justify-between">
              <span className="text-soft">{f.rooms ? `At least ${plural(f.rooms, "bedroom")}` : "Any number"}</span>
              <Counter label="Bedrooms" value={f.rooms ?? 0} min={0} max={6} onChange={(n) => change({ ...f, rooms: n || undefined })} />
            </div>
          </Part>
          <Part title="Noise at night" line={f.noise ? `${noiseName(f.noise)}, or quieter` : "Measured in the bedroom with the window closed"}>
            <Choice label="Noise at night" value={f.noise ?? 0} onChange={(n) => change({ ...f, noise: n || undefined })} options={[[0, "Any"], [32, "Calm"], [28, "Quiet"], [24, "Silent"]]} />
          </Part>
          <Part title="Wifi" line="Measured by the host, confirmed by guests">
            <Choice label="Wifi" value={f.wifi ?? 0} onChange={(n) => change({ ...f, wifi: n || undefined })} options={[[0, "Any"], [20, "20 Mbps"], [50, "50 Mbps"], [80, "80 Mbps"]]} />
          </Part>
          <Part title="Getting in">
            <Chip on={!!f.steps} onClick={() => change({ ...f, steps: f.steps ? undefined : true })}>
              <Accessibility /> No stairs at all
            </Chip>
          </Part>
          <Part title="What the home has">
            <div className="flex flex-wrap gap-2">
              {Object.entries(perks).map(([k, { name, icon: Icon }]) => (
                <Chip key={k} on={!!f.perks?.includes(k)} onClick={() => toggle(k)}>
                  <Icon /> {name}
                </Chip>
              ))}
            </div>
          </Part>
          <Part title="What guests think">
            <Chip on={!!f.loved} onClick={() => change({ ...f, loved: f.loved ? undefined : true })}>
              Only homes that guests love
            </Chip>
          </Part>
        </div>
        <div className="flex items-center justify-between gap-4 border-t px-6 py-4">
          <Button variant="link" onClick={() => change({ place: f.place, from: f.from, to: f.to, guests: f.guests, sort: f.sort, theme: f.theme })}>
            Clear all
          </Button>
          <Button
            size="lg"
            disabled={!data?.count}
            onClick={() => {
              set(f);
              close();
            }}
          >
            {data ? (data.count ? `Show ${plural(data.count, "home")}` : "No home has all of this") : "Show homes"}
          </Button>
        </div>
      </SheetContent>
    </Sheet>
  );
}

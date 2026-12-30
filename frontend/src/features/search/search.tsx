"use client";

import { List, Map as MapIcon, X } from "lucide-react";
import dynamic from "next/dynamic";
import { useRouter, useSearchParams } from "next/navigation";
import { useMemo, useState } from "react";
import { cn } from "cn";
import { CardGhost, HomeCard } from "@/components/home-card";
import type { Bounds } from "@/components/map";
import { WishBar } from "@/components/search-bar";
import { Empty } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Chip, Filters } from "@/features/search/filters";
import { nights, span } from "@/lib/day";
import { on, read, write } from "@/lib/filter";
import { count, mad, plural } from "@/lib/format";
import { useMedia } from "@/lib/hooks";
import { kinds, themes } from "@/lib/names";
import { messageOf } from "@/lib/problem";
import { type Filter, useHomesQuery } from "@/store/api";

const Map = dynamic(() => import("@/components/map").then((m) => m.Map), { ssr: false });
const sorts: Record<string, string> = { BEST: "Best match", PRICE: "Cheapest first", RATING: "Best rated", QUIET: "Quietest first" };
const NOWHERE = { north: undefined, south: undefined, east: undefined, west: undefined };

export function SearchPage() {
  const params = useSearchParams();
  const router = useRouter();
  const f = read(params);
  const said = params.get("said") ?? "";
  const { data, error, isFetching } = useHomesQuery(f);
  // With dates, the same question without them shows which homes are only taken.
  const dated = !!(f.from && f.to);
  const { data: any } = useHomesQuery({ ...f, from: undefined, to: undefined }, { skip: !dated });
  const [over, setOver] = useState("");
  const [asMap, setAsMap] = useState(false);
  const wide = useMedia("(min-width: 1024px)");
  const set = (next: Filter, keep = "") => router.replace(`/search${write(next)}${keep ? `${write(next) ? "&" : "?"}said=${encodeURIComponent(keep)}` : ""}`, { scroll: false });

  const homes = data?.homes;
  const taken = dated && homes ? (any?.homes ?? []).filter((h) => !homes.some((x) => x.id === h.id)) : [];
  const pins = useMemo(() => (homes ?? []).map((h) => ({ id: h.id, lat: h.lat, lng: h.lng, text: count(Math.round((h.total || h.night) / 100)), name: `${h.title}, ${mad(h.total || h.night)}` })), [homes]);
  const moved = (b: Bounds) => set({ ...f, ...b });
  const area = f.north !== undefined;
  const theme = themes.find((t) => t.id === f.theme);
  const what = f.kind ? kinds[f.kind]!.many : theme ? theme.name : "Homes";
  const where = area ? "in this part of the map" : f.place ? `in ${f.place}` : "in Morocco";

  return (
    <div className="has-line">
      <div className="sticky top-18 z-20 border-b bg-page/95 backdrop-blur-md">
        <div className="quiet-scroll mx-auto flex max-w-[110rem] items-center gap-2 overflow-x-auto px-[clamp(1.1rem,2.5vw,2.5rem)] py-3">
          <Filters f={f} set={(n) => set(n)} results={data} />
          {theme && (
            <Chip on onClick={() => set({ ...f, theme: undefined })}>
              {theme.name} <X aria-label="Remove" />
            </Chip>
          )}
        </div>
      </div>
      <div className="mx-auto grid max-w-[110rem] lg:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)]">
        <div className={cn("px-[clamp(1.1rem,2.5vw,2.5rem)] pt-6 pb-24", asMap && !wide && "hidden")}>
          {said && (
            <div className="mb-6 rounded-2xl bg-panel p-5">
              <p>
                You said: <span className="font-medium">{said}</span>
              </p>
              <p className="mt-1 text-sm text-soft">{on(f) || f.place || f.guests || f.from ? "We turned your words into the filters above. Change what we got wrong." : "We did not find a town, a price or a thing we know in it. Name one of the nine towns, or what the home must have."}</p>
            </div>
          )}
          <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
            <div>
              <h1 className="text-xl">{data ? `${data.count === 1 && !theme ? "1 home" : `${count(data.count)} ${what === "Homes" ? "homes" : what.toLowerCase()}`} ${where}` : `${what} ${where}`}</h1>
              <p className="text-sm text-soft">{f.from && f.to ? `The whole price for ${plural(nights(f.from, f.to), "night")}, ${span(f.from, f.to)}` : "Add dates to see the whole price and what is free"}</p>
            </div>
            <Select value={f.sort ?? "BEST"} onValueChange={(v) => set({ ...f, sort: v === "BEST" ? undefined : (v as string) })} items={sorts}>
              <SelectTrigger className="h-10 rounded-full border-ink/20 px-4" aria-label="Order">
                <SelectValue />
              </SelectTrigger>
              <SelectContent align="end">
                {Object.entries(sorts).map(([k, v]) => (
                  <SelectItem key={k} value={k}>
                    {v}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          {error ? (
            <Empty title="The homes did not load">{messageOf(error)}</Empty>
          ) : homes && !homes.length ? (
            <Empty
              title={area ? "No homes in this part of the map" : "No home has all of this"}
              action={
                <Button onClick={() => set({ ...NOWHERE, place: area ? undefined : f.place, from: f.from, to: f.to, guests: f.guests })}>{area ? "Show all of Morocco" : "Take the filters off"}</Button>
              }
            >
              {f.from ? "Other dates may help too. On the page of a home you can stand in line for nights that are taken." : "Take one filter off, or say it in your words below."}
            </Empty>
          ) : (
            <div className={cn("mt-6 grid gap-x-5 gap-y-9 transition-opacity sm:grid-cols-2 xl:grid-cols-3", isFetching && homes && "opacity-60")}>
              {homes ? homes.map((h, i) => <HomeCard key={h.id} home={h} filter={f} eager={i < 3} onHover={setOver} />) : Array.from({ length: 6 }, (_, i) => <CardGhost key={i} />)}
            </div>
          )}
          {taken.length > 0 && (
            <section className="mt-14">
              <h2 className="text-xl">Taken on these nights</h2>
              <p className="mt-1 text-soft">Open one and stand in line. When somebody cancels, it is held for you for two hours.</p>
              <div className="mt-5 grid gap-x-5 gap-y-9 sm:grid-cols-2 xl:grid-cols-3">
                {taken.slice(0, 6).map((h) => (
                  <HomeCard key={h.id} home={h} filter={f} onHover={setOver} />
                ))}
              </div>
            </section>
          )}
          <div className="mt-14 max-w-2xl">
            <h2 className="mb-3 text-base">Not what you had in mind? Say it in your words.</h2>
            <WishBar />
          </div>
        </div>
        <div className={cn("lg:sticky lg:top-[8.35rem] lg:h-[calc(100dvh-8.35rem)]", wide || asMap ? "h-[calc(100dvh-12.4rem)]" : "hidden")}>
          {(wide || asMap) && <Map name="Homes on the map" pins={pins} on={over} frame={area ? "" : write({ ...f, sort: undefined })} onPick={(id) => router.push(`/stays/${id}${write({ from: f.from, to: f.to, guests: f.guests })}`)} onMove={moved} />}
        </div>
      </div>
      {!wide && (asMap || !!homes?.length) && (
        <Button className="fixed bottom-20 left-1/2 z-20 -translate-x-1/2 shadow-lift sm:bottom-6" size="lg" onClick={() => setAsMap(!asMap)}>
          {asMap ? <List /> : <MapIcon />} {asMap ? "List" : "Map"}
        </Button>
      )}
    </div>
  );
}

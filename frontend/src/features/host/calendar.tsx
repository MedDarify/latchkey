"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { cn } from "cn";
import { Empty } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { HomeSelect, HostPart } from "@/features/host/host";
import { act } from "@/lib/act";
import { add, type Day, dayNumber, full, month, monthName, nights, span, today, weeks } from "@/lib/day";
import { count, firstName, plural } from "@/lib/format";
import type { Home } from "@/lib/types";
import { useBlockMutation, useCalendarQuery, useHostedQuery, useMyHomesQuery, useSetPriceMutation, useUnblockMutation } from "@/store/api";

export function HostCalendar() {
  return <HostPart>{() => <Load />}</HostPart>;
}

function Load() {
  const { data: homes } = useMyHomesQuery();
  const params = useSearchParams();
  const router = useRouter();
  if (!homes) return <Skeleton className="h-96 rounded-2xl" />;
  if (!homes.length) return <Empty title="Add a home first" action={<Button nativeButton={false} render={<Link href="/host/homes/new" />}>Add your home</Button>} />;
  const home = homes.find((h) => h.id === params.get("home")) ?? homes[0]!;
  return <Plan key={home.id} home={home} homes={homes} pick={(id) => router.replace(`/host/calendar?home=${id}`, { scroll: false })} />;
}

/** Who sleeps when, and what each night costs. Choose nights to change them. */
function Plan({ home, homes, pick }: { home: Home; homes: Home[]; pick: (id: string) => void }) {
  const now = today();
  const [at, setAt] = useState(month(now));
  const [sel, setSel] = useState<{ from: Day; to: Day } | null>(null); // both days are nights
  const { data: cal } = useCalendarQuery(home.id);
  const { data: trips = [] } = useHostedQuery();
  const days = new Map(cal?.days.map((d) => [d.day, d]));
  const stays = trips.filter((t) => t.homeId === home.id && ["CONFIRMED", "HELD", "ASKED", "DONE", "BLOCKED"].includes(t.state));
  const stayOn = (d: Day) => stays.find((t) => d >= t.from && d < t.to);
  const click = (d: Day) => {
    const s = stayOn(d);
    if (s) return setSel({ from: s.from, to: add(s.to, -1) });
    if (sel && sel.from === sel.to && d > sel.from && !stayOn(sel.from) && !stays.some((t) => t.from < add(d, 1) && t.to > sel.from)) setSel({ from: sel.from, to: d });
    else setSel({ from: d, to: d });
  };
  const chosen = sel ? stayOn(sel.from) : undefined;
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-4">
        <HomeSelect homes={homes} value={home.id} onChange={pick} />
        <div className="flex items-center gap-2">
          <Button variant="outline" size="icon" aria-label="Month before" disabled={at <= month(now)} onClick={() => setAt(month(at, -1))}>
            <ChevronLeft />
          </Button>
          <h1 className="w-44 text-center text-lg">{monthName(at)}</h1>
          <Button variant="outline" size="icon" aria-label="Next month" disabled={at >= month(now, 11)} onClick={() => setAt(month(at, 1))}>
            <ChevronRight />
          </Button>
        </div>
      </div>
      <div className="mt-6 grid gap-8 lg:grid-cols-[minmax(0,1fr)_19rem]">
        <div>
          <div className="grid grid-cols-7 pb-2 text-center text-sm text-soft">
            {["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"].map((d) => (
              <span key={d}>{d}</span>
            ))}
          </div>
          <div className="grid grid-cols-7 overflow-hidden rounded-2xl border-t border-l">
            {weeks(at).map((d, i) => {
              if (!d) return <span key={i} className="border-r border-b bg-panel" />;
              const t = stayOn(d);
              const on = sel && d >= sel.from && d <= sel.to;
              const old = d < now;
              const info = days.get(d);
              const kind = t && (t.state === "BLOCKED" ? "bg-well text-soft" : t.state === "CONFIRMED" || t.state === "DONE" ? "bg-zellige text-zellige-on" : "bg-brass-soft text-brass");
              return (
                <button key={d} type="button" disabled={old} aria-pressed={!!on} aria-label={`${full(d)}, ${t ? (t.state === "BLOCKED" ? "kept for you" : t.guest) : info ? `${count(info.price / 100)} MAD` : ""}`} onClick={() => click(d)} className={cn("ring-focus relative h-20 border-r border-b p-2 text-left align-top focus-visible:z-10 sm:h-26", old ? "bg-panel text-soft" : "hover:bg-panel", on && "bg-zellige-soft! shadow-[inset_0_0_0_1.5px_var(--zellige)]")}>
                  <span className={cn("figure absolute top-2 left-2 text-sm", d === now && "grid size-6 -translate-x-0.5 -translate-y-0.5 place-items-center rounded-full bg-ink text-page")}>{dayNumber(d)}</span>
                  {t ? (
                    <span className={cn("absolute inset-x-0 bottom-2 h-6.5 truncate px-2 text-xs leading-6.5 font-medium", kind, d === t.from && "left-1.5 rounded-l-full", add(d, 1) === t.to && "right-1.5 rounded-r-full")}>{(d === t.from || dayNumber(d) === 1) && (t.state === "BLOCKED" ? "Yours" : firstName(t.guest))}</span>
                  ) : (
                    info && !old && <span className={cn("figure absolute right-2 bottom-2 text-sm", info.special ? "font-semibold text-zellige-ink" : "text-soft")}>{count(info.price / 100)}</span>
                  )}
                </button>
              );
            })}
          </div>
          <ul className="mt-4 flex flex-wrap gap-x-5 gap-y-1 text-sm text-soft">
            {[["Booked", "bg-zellige"], ["Not paid yet", "bg-brass-lit"], ["Kept for you", "bg-well"]].map(([n, c]) => (
              <li key={n} className="flex items-center gap-2">
                <span className={cn("size-2.5 rounded-full", c)} /> {n}
              </li>
            ))}
            <li>Green prices are your own changes</li>
          </ul>
        </div>
        <aside className="box h-fit p-5 lg:sticky lg:top-24">
          {!sel ? (
            <p className="text-soft">Press a night to change it. Press a second one to choose all nights between them.</p>
          ) : chosen ? (
            <Booked t={chosen} done={() => setSel(null)} />
          ) : (
            <Change key={sel.from + sel.to} home={home} from={sel.from} to={add(sel.to, 1)} price={days.get(sel.from)?.price ?? home.price.base} done={() => setSel(null)} />
          )}
        </aside>
      </div>
    </>
  );
}

function Booked({ t, done }: { t: { id: string; state: string; guest: string; from: Day; to: Day; guests: number; why: string }; done: () => void }) {
  const [free, { isLoading }] = useUnblockMutation();
  const own = t.state === "BLOCKED";
  return (
    <>
      <h2 className="text-lg">{own ? "Kept for you" : t.guest}</h2>
      <p className="mt-1 text-soft">
        {span(t.from, t.to)}, {plural(nights(t.from, t.to), "night")}
        {!own && `, ${plural(t.guests, "guest")}`}
        {own && t.why && `. ${t.why}`}
      </p>
      {own ? (
        <Button className="mt-4 w-full" variant="outline" disabled={isLoading} onClick={async () => (await act(free(t.id), "The nights are free again")) && done()}>
          Make them free
        </Button>
      ) : (
        <Button className="mt-4 w-full" variant="outline" nativeButton={false} render={<Link href={`/trips/${t.id}`} />}>
          Open the trip
        </Button>
      )}
    </>
  );
}

function Change({ home, from, to, price, done }: { home: Home; from: Day; to: Day; price: number; done: () => void }) {
  const [set, setting] = useSetPriceMutation();
  const [block, blocking] = useBlockMutation();
  const [text, setText] = useState(String(price / 100));
  const [why, setWhy] = useState("");
  const n = Number(text) * 100;
  return (
    <>
      <h2 className="text-lg">{span(from, to)}</h2>
      <p className="text-soft">{plural(nights(from, to), "night")}</p>
      <form
        className="mt-4"
        onSubmit={async (e) => {
          e.preventDefault();
          if (await act(set({ id: home.id, from, to, price: n }), "The price is changed")) done();
        }}
      >
        <label className="text-sm font-medium" htmlFor="price">
          Price of a night, in MAD
        </label>
        <div className="mt-1.5 flex gap-2">
          <Input id="price" value={text} inputMode="numeric" className="figure" onChange={(e) => setText(e.target.value.replace(/\D/g, ""))} />
          <Button type="submit" className="h-11" disabled={!n || n === price || setting.isLoading}>
            Change
          </Button>
        </div>
        <Button type="button" variant="link" className="mt-2 text-sm" disabled={setting.isLoading} onClick={async () => (await act(set({ id: home.id, from, to, price: 0 }), "Back to your usual price")) && done()}>
          Use my usual price
        </Button>
      </form>
      <form
        className="mt-5 border-t pt-5"
        onSubmit={async (e) => {
          e.preventDefault();
          if (await act(block({ id: home.id, from, to, why: why.trim() }), "Kept for you")) done();
        }}
      >
        <label className="text-sm font-medium" htmlFor="why">
          Or keep it for yourself
        </label>
        <Input id="why" value={why} onChange={(e) => setWhy(e.target.value)} maxLength={100} placeholder="My sister visits" className="mt-1.5" />
        <Button type="submit" variant="secondary" className="mt-2 w-full" disabled={blocking.isLoading}>
          Close these nights
        </Button>
      </form>
    </>
  );
}

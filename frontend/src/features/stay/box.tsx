"use client";

import { CalendarHeart, Clock3 } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMemo, useState } from "react";
import { cn } from "cn";
import { Calendar, type Range } from "@/components/calendar";
import { Counter } from "@/components/search-bar";
import { Line } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Skeleton } from "@/components/ui/skeleton";
import { act } from "@/lib/act";
import { long, nights, span } from "@/lib/day";
import { write } from "@/lib/filter";
import { count, mad, plural } from "@/lib/format";
import { useMedia } from "@/lib/hooks";
import { useMe } from "@/lib/me";
import { messageOf } from "@/lib/problem";
import type { HomePage, Offer } from "@/lib/types";
import { useCalendarQuery, useOfferQuery, useWaitingQuery, useWaitMutation } from "@/store/api";

export type Stay = Range & { guests: number };

/** Free nights and prices of one home, ready for the calendar. */
export function useNights(id: string) {
  const { data } = useCalendarQuery(id);
  return useMemo(() => {
    const days = new Map(data?.days.map((d) => [d.day, d]));
    return { ready: !!data, min: data?.minNights ?? 1, taken: (d: string) => !days.get(d)?.free, price: (d: string) => count(Math.round((days.get(d)?.price ?? 0) / 100)) };
  }, [data]);
}

export function Breakdown({ offer }: { offer: Pick<Offer, "price"> }) {
  const p = offer.price;
  const each = [...Map.groupBy(p.nights, (n) => n.price)].sort((a, b) => a[0] - b[0]);
  return (
    <div className="grid gap-2 text-sm">
      {each.map(([price, list]) => (
        <Line key={price} name={`${plural(list.length, "night")} at ${mad(price)}`}>
          {mad(price * list.length)}
        </Line>
      ))}
      {p.discount > 0 && <Line name={`${p.percent}% off for a long stay`}>-{mad(p.discount)}</Line>}
      {p.cleaning > 0 && <Line name="Cleaning">{mad(p.cleaning)}</Line>}
      <Line name="Latchkey">{mad(p.service)}</Line>
      <Line name="You pay" strong>
        {mad(p.total)}
      </Line>
    </div>
  );
}

/** Dates, guests, the whole price, and what to do next. */
export function BookingBox({ home, stay, set, className }: { home: HomePage; stay: Stay; set: (s: Stay) => void; className?: string }) {
  const { data: me } = useMe();
  const router = useRouter();
  const night = useNights(home.id);
  const [open, setOpen] = useState(false);
  const wide = useMedia("(min-width: 640px)");
  const ready = !!(stay.from && stay.to);
  const { currentData: offer, error } = useOfferQuery({ id: home.id, ...stay }, { skip: !ready });
  const { data: lines = [] } = useWaitingQuery(undefined, { skip: !me });
  const [wait, waiting] = useWaitMutation();
  const inLine = lines.find((w) => w.homeId === home.id && w.from === stay.from && w.to === stay.to);
  const back = `/stays/${home.id}${write(stay)}`;
  const mine = me?.id === home.hostId;

  return (
    <div className={cn("flex flex-col gap-5", className)}>
      <p className="figure text-[1.35rem] leading-tight font-semibold tracking-[-0.02em]">
        {offer ? (
          <>
            {mad(offer.price.total)} <span className="text-base font-normal tracking-normal text-soft">for {plural(nights(stay.from, stay.to), "night")}, all in</span>
          </>
        ) : (
          <>
            {mad(home.price.base)} <span className="text-base font-normal tracking-normal text-soft">a night</span>
          </>
        )}
      </p>
      <div className="overflow-hidden rounded-xl border border-ink/25">
        <Popover open={open} onOpenChange={setOpen}>
          <PopoverTrigger className="ring-focus grid w-full grid-cols-2 divide-x text-left hover:bg-panel aria-expanded:bg-panel">
            {([["Arrive", stay.from], ["Leave", stay.to]] as const).map(([name, d]) => (
              <span key={name} className="px-4 py-2.5 leading-tight">
                <span className="block text-xs text-soft">{name}</span>
                <span className="block font-medium">{d ? long(d) : "Choose a day"}</span>
              </span>
            ))}
          </PopoverTrigger>
          <PopoverContent align="end" className={cn("max-w-[calc(100vw-2rem)] rounded-2xl p-5 shadow-lift", wide ? "w-[43rem]" : "w-88")}>
            <Calendar
              value={stay}
              months={wide ? 2 : 1}
              taken={night.taken}
              price={night.price}
              minNights={night.min}
              onChange={(r) => {
                set({ ...stay, ...r });
                if (r.to) setOpen(false);
              }}
            />
            <p className="text-sm text-soft">Prices are for one night in MAD. {night.min > 1 && `Stays here start at ${night.min} nights.`}</p>
          </PopoverContent>
        </Popover>
        <div className="flex items-center justify-between border-t py-2 pr-2.5 pl-4">
          <span className="leading-tight">
            <span className="block text-xs text-soft">Guests</span>
            <span className="text-sm">Up to {home.guests}</span>
          </span>
          <Counter label="Guests" value={stay.guests} max={home.guests} onChange={(guests) => set({ ...stay, guests })} />
        </div>
      </div>

      {ready && error && <p role="alert" className="text-sm text-bad">{messageOf(error)}</p>}
      {ready && !offer && !error && <Skeleton className="h-32 rounded-xl" />}
      {offer?.free && <Breakdown offer={offer} />}

      {mine ? (
        <Button size="lg" variant="outline" nativeButton={false} render={<Link href="/host/homes" />}>
          This is your home. Change it
        </Button>
      ) : !ready || error ? (
        <Button size="lg" onClick={() => setOpen(true)}>
          Choose your dates
        </Button>
      ) : offer && !offer.free ? (
        <div className="rounded-xl bg-brass-soft p-4 text-sm">
          <p className="font-medium text-brass">These nights are taken</p>
          {inLine ? (
            <p className="mt-1">
              You are number {inLine.line} in line. When the nights become free, we hold them for you for two hours and tell you.{" "}
              <Link href="/trips" className="underline underline-offset-4">
                See your places in line
              </Link>
            </p>
          ) : (
            <>
              <p className="mt-1">Plans change. Stand in line, and when somebody cancels, the home is held for you for two hours.</p>
              <Button className="mt-3 w-full" disabled={waiting.isLoading} onClick={() => (me ? act(wait({ homeId: home.id, ...stay }), "You are in line") : router.push(`/login?next=${encodeURIComponent(back)}`))}>
                <CalendarHeart /> Stand in line
              </Button>
            </>
          )}
        </div>
      ) : (
        <div>
          <Button size="lg" className="w-full" disabled={!offer} onClick={() => router.push(`${me ? "" : "/login?next="}${me ? `/book/${home.id}${write(stay)}` : encodeURIComponent(`/book/${home.id}${write(stay)}`)}`)}>
            {home.ask ? "Ask the host" : "Reserve"}
          </Button>
          <p className="mt-2.5 text-center text-sm text-soft">{home.ask ? `${home.host.name.split(" ")[0]} answers within a day. You pay after a yes.` : "You pay nothing yet"}</p>
        </div>
      )}

      {offer && offer.cheaper.length > 0 && (
        <div className="border-t pt-4 text-sm">
          <p className="flex items-center gap-2 font-medium">
            <Clock3 className="size-4 text-zellige-ink" /> {offer.free ? "Cheaper on days close by" : "Free on days close by"}
          </p>
          <ul className="mt-2 grid gap-1">
            {offer.cheaper.map((c) => (
              <li key={c.from}>
                <button type="button" onClick={() => set({ ...stay, from: c.from, to: c.to })} className="ring-focus -mx-2.5 flex w-[calc(100%+1.25rem)] items-center justify-between rounded-lg px-2.5 py-2 hover:bg-panel">
                  <span>{span(c.from, c.to)}</span>
                  <span className="figure">
                    {mad(c.total)}
                    {offer.free && <span className="ml-2 text-zellige-ink">save {mad(offer.price.total - c.total)}</span>}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}

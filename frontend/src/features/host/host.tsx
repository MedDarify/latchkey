"use client";

import { Check, TrendingDown, TrendingUp } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { cn } from "cn";
import CountUp from "@/components/bits/CountUp";
import { Door } from "@/components/door";
import { Face, Photo } from "@/components/photo";
import { Empty, Tag } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { DemandCharts, EarningsChart } from "@/features/host/charts";
import { Ghost } from "@/features/need";
import { AnswerBox } from "@/features/trips/trip";
import { act } from "@/lib/act";
import { nights, short, span, today } from "@/lib/day";
import { firstName, mad, plural } from "@/lib/format";
import { useMe } from "@/lib/me";
import type { Advice, Home, Me } from "@/lib/types";
import { useAdviceQuery, useBecomeHostMutation, useDecideMutation, useDemandQuery, useEarningsQuery, useHostedQuery, useMyHomesQuery } from "@/store/api";

/** The host pages: a small menu, and an invitation for people who are not hosts yet. */
export function HostPart({ children }: { children: (me: Me) => React.ReactNode }) {
  const { data: me, isLoading } = useMe();
  const path = usePathname();
  if (isLoading) return <Ghost />;
  if (!me?.host) return <Welcome me={me ?? null} />;
  return (
    <div className="wrap pt-6">
      <nav aria-label="Hosting" className="quiet-scroll -mx-1 mb-8 flex gap-1 overflow-x-auto border-b px-1">
        {[["/host", "Today"], ["/host/homes", "Homes"], ["/host/calendar", "Calendar"]].map(([href, name]) => (
          <Link key={href} href={href!} aria-current={(href === "/host" ? path === href : path.startsWith(href!)) ? "page" : undefined} className="ring-focus -mb-px border-b-2 border-transparent px-4 py-3 text-soft hover:text-ink aria-[current]:border-zellige aria-[current]:font-medium aria-[current]:text-ink">
            {name}
          </Link>
        ))}
      </nav>
      {children(me)}
    </div>
  );
}

function Welcome({ me }: { me: Me | null }) {
  const [become, { isLoading }] = useBecomeHostMutation();
  const [open, setOpen] = useState(false);
  return (
    <div className="wrap grid items-center gap-x-16 gap-y-10 pt-10 md:grid-cols-[minmax(0,1fr)_minmax(0,0.8fr)]">
      <div>
        <h1 className="max-w-[15ch] text-[clamp(2rem,4.2vw,3.1rem)] leading-[1.1]">Rent out your house, and keep the last word</h1>
        <ul className="mt-7 grid max-w-xl gap-5">
          {[
            ["A fair price for each night", "You see how many people look for a night, and a better price when there is one. One press takes it."],
            ["No keys to hand over", "The door opens with a code that changes every five minutes and ends with the stay."],
            ["You choose your guests", "Say yes to each guest yourself, or let them book at once. You can change it at any time."],
          ].map(([t, x]) => (
            <li key={t} className="flex gap-4">
              <Check className="mt-1 size-5 shrink-0 text-zellige-ink" strokeWidth={2.4} aria-hidden />
              <span>
                <span className="block font-medium">{t}</span>
                <span className="text-soft">{x}</span>
              </span>
            </li>
          ))}
        </ul>
        {me ? (
          <Button size="lg" className="mt-8" disabled={isLoading} onPointerEnter={() => setOpen(true)} onFocus={() => setOpen(true)} onClick={() => act(become(), "Welcome. Now tell us about your home")}>
            Start with your home
          </Button>
        ) : (
          <Button size="lg" className="mt-8" nativeButton={false} onPointerEnter={() => setOpen(true)} onFocus={() => setOpen(true)} render={<Link href="/login?new=1&next=/host" />}>
            Make an account
          </Button>
        )}
      </div>
      <Door town="Essaouira" photo="/homes/blue-shutters-2.webp" open={open} sizes="400px" eager className="mx-auto w-[min(20rem,70%)]" />
    </div>
  );
}

export function HostToday() {
  return <HostPart>{(me) => <Today me={me} />}</HostPart>;
}

function Today({ me }: { me: Me }) {
  const { data: homes } = useMyHomesQuery();
  const { data: trips } = useHostedQuery();
  const { data: money } = useEarningsQuery();
  const day = today();
  const asked = trips?.filter((t) => t.state === "ASKED") ?? [];
  const coming = trips?.filter((t) => t.state === "CONFIRMED" && t.to >= day).sort((a, b) => a.from.localeCompare(b.from)) ?? [];
  if (homes && !homes.length)
    return (
      <Empty title={`Welcome, ${firstName(me.name)}`} action={<Button size="lg" nativeButton={false} render={<Link href="/host/homes/new" />}>Add your home</Button>}>
        Tell us about your home. You can save it, come back, and put it online when it is ready.
      </Empty>
    );
  return (
    <div className="space-y-14">
      <section className="grid gap-x-14 gap-y-8 lg:grid-cols-[minmax(0,17rem)_minmax(0,1fr)]">
        <div>
          <h1 className="text-[1.05rem] font-medium tracking-normal">This year so far</h1>
          <p className="figure mt-1 text-[2.6rem] leading-none font-semibold tracking-[-0.03em]">{money ? <CountUp to={Math.round(money.year / 100)} separator="," duration={1.1} trigger="load" /> : "0"}</p>
          <p className="mt-1 text-soft">MAD sent to your account</p>
          <p className="figure mt-5 text-soft">
            <strong className="text-ink">{mad(money?.coming ?? 0)}</strong> is coming from booked nights. It is sent one day after each guest arrives.
          </p>
          {!!money?.payouts.length && (
            <ul className="mt-5 divide-y border-y text-sm">
              {money.payouts.slice(0, 3).map((p) => (
                <li key={p.tripId} className="figure flex justify-between gap-3 py-2">
                  <span>{p.guest}</span>
                  <span className="text-soft">
                    {mad(p.amount)}, {p.state === "SENT" ? "sent" : "on"} {short(p.due)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </div>
        <div className="min-w-0">{money ? <EarningsChart months={money.months} /> : <Skeleton className="h-72 rounded-2xl" />}</div>
      </section>

      {asked.length > 0 && (
        <section>
          <h2 className="text-xl">Waiting for your answer</h2>
          <div className="mt-5 grid gap-4 lg:grid-cols-2">
            {asked.map((t) => (
              <div key={t.id}>
                <p className="mb-2 text-soft">
                  <Link href={`/trips/${t.id}`} className="ring-focus rounded-sm text-ink underline underline-offset-4">
                    {t.home}
                  </Link>
                  , {span(t.from, t.to)}, {plural(t.guests, "guest")}, you get {mad(t.price.total - t.price.service)}
                </p>
                <AnswerBox t={t} />
              </div>
            ))}
          </div>
        </section>
      )}

      <PriceAdvice />

      <section>
        <h2 className="text-xl">Guests, now and next</h2>
        {!coming.length && <p className="mt-2 text-soft">Nobody yet. A better price or more photos can help.</p>}
        <ul className="mt-4 divide-y border-y">
          {coming.slice(0, 8).map((t) => {
            const here = t.from <= day;
            return (
              <li key={t.id}>
                <Link href={`/trips/${t.id}`} className="ring-focus flex items-center gap-4 rounded-lg py-3 hover:bg-panel">
                  <Face name={t.guest} />
                  <span className="min-w-0 flex-1 leading-snug">
                    <span className="block font-medium">{t.guest}</span>
                    <span className="block truncate text-sm text-soft">
                      {t.home}, {plural(t.guests, "guest")}
                    </span>
                  </span>
                  <span className="figure text-right text-sm leading-snug max-sm:hidden">
                    <span className="block">{span(t.from, t.to)}</span>
                    <span className="text-soft">{plural(nights(t.from, t.to), "night")}</span>
                  </span>
                  <Tag tone={here ? "good" : "off"}>{here ? "Here now" : `in ${plural(nights(day, t.from), "day")}`}</Tag>
                </Link>
              </li>
            );
          })}
        </ul>
      </section>

      {!!homes?.length && <DemandPart homes={homes} />}
    </div>
  );
}

function PriceAdvice() {
  const { data = [] } = useAdviceQuery();
  const [decide, { isLoading }] = useDecideMutation();
  if (!data.length) return null;
  const say = (a: Advice, yes: boolean) => act(decide({ id: a.id, yes }), yes ? `The new price is ${mad(a.better)}` : "Kept as it is");
  return (
    <section>
      <h2 className="text-xl">Better prices for you</h2>
      <p className="mt-1 text-soft">Counted from the searches of the last days and from homes like yours.</p>
      <ul className="mt-5 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {data.slice(0, 6).map((a) => {
          const up = a.better > a.now;
          const Icon = up ? TrendingUp : TrendingDown;
          return (
            <li key={a.id} className="box flex flex-col p-5">
              <div className="flex items-center gap-3">
                <span className="relative size-11 overflow-hidden rounded-lg">
                  <Photo src={a.photo} alt="" sizes="50px" />
                </span>
                <span className="min-w-0 leading-snug">
                  <span className="block truncate font-medium">{a.home}</span>
                  <span className="text-sm text-soft">
                    {span(a.from, a.to)}, {plural(nights(a.from, a.to), "night")}
                  </span>
                </span>
              </div>
              <p className="figure mt-4 flex items-center gap-2 text-lg">
                <span className="text-soft line-through">{mad(a.now)}</span>
                <Icon className={cn("size-4.5", up ? "text-zellige-ink" : "text-brass")} aria-label={up ? "up to" : "down to"} />
                <strong>{mad(a.better)}</strong>
              </p>
              <p className="mt-1.5 flex-1 text-sm text-soft">{a.why}</p>
              <div className="mt-4 flex gap-2">
                <Button size="sm" disabled={isLoading} onClick={() => say(a, true)}>
                  Take this price
                </Button>
                <Button size="sm" variant="ghost" disabled={isLoading} onClick={() => say(a, false)}>
                  No, keep mine
                </Button>
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}

export function HomeSelect({ homes, value, onChange }: { homes: Home[]; value: string; onChange: (id: string) => void }) {
  return (
    <Select value={value} onValueChange={(v) => onChange(v as string)} items={Object.fromEntries(homes.map((h) => [h.id, h.title]))}>
      <SelectTrigger className="h-11 rounded-full border-ink/20 px-4.5" aria-label="Home">
        <SelectValue />
      </SelectTrigger>
      <SelectContent align="start">
        {homes.map((h) => (
          <SelectItem key={h.id} value={h.id}>
            {h.title}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}

function DemandPart({ homes }: { homes: Home[] }) {
  const [id, setId] = useState(homes[0]!.id);
  const { data } = useDemandQuery(id);
  const views = data?.views.reduce((n, v) => n + v.count, 0) ?? 0;
  return (
    <section>
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h2 className="text-xl">The next sixty nights</h2>
          <p className="mt-1 text-soft">{views ? `${plural(views, "person", "people")} opened the page of this home in the last ${data?.views.length} days` : "Demand and prices around your home"}</p>
        </div>
        {homes.length > 1 && <HomeSelect homes={homes} value={id} onChange={setId} />}
      </div>
      <div className="mt-6">{data ? <DemandCharts demand={data} /> : <Skeleton className="h-72 rounded-2xl" />}</div>
    </section>
  );
}

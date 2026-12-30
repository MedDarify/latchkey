"use client";

import { ArrowUpRight, X } from "lucide-react";
import Link from "next/link";
import { Photo } from "@/components/photo";
import { Empty, Tag } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Need } from "@/features/need";
import { act } from "@/lib/act";
import { nights, span, today } from "@/lib/day";
import { left, plural } from "@/lib/format";
import { useNow } from "@/lib/hooks";
import { states, toneOf } from "@/lib/names";
import type { Trip } from "@/lib/types";
import { useLeaveLineMutation, useTripsQuery, useWaitingQuery } from "@/store/api";

const TripRow = ({ t, now }: { t: Trip; now: number }) => {
  const s = states[t.state];
  const live = t.state === "CONFIRMED" && t.from <= today() && t.to >= today();
  const until = nights(today(), t.from);
  return (
    <li>
      <Link href={`/trips/${t.id}`} className="group ring-focus box flex gap-5 overflow-hidden p-3 transition-shadow hover:shadow-lift">
        <span className="relative h-32 w-28 shrink-0 overflow-hidden rounded-xl sm:w-44">
          <Photo src={t.photo} alt="" sizes="180px" />
        </span>
        <span className="flex min-w-0 flex-1 flex-col justify-center gap-0.5 py-1 leading-snug">
          <span className="flex items-center gap-2 text-sm text-soft">
            <span className="size-2.5 rounded-full" style={{ background: toneOf(t.place).wood }} /> {t.place}
          </span>
          <span className="truncate text-lg font-medium tracking-[-0.01em]">{t.home}</span>
          <span className="text-soft">
            {span(t.from, t.to)}, {plural(nights(t.from, t.to), "night")}
          </span>
          <span className="mt-2 flex flex-wrap items-center gap-2">
            <Tag tone={live ? "good" : s.tone}>{live ? "You are here now" : s.name}</Tag>
            {t.state === "HELD" && t.until && <span className="figure text-sm text-brass">{left(t.until, now)} left</span>}
            {t.state === "CONFIRMED" && !live && until > 0 && <span className="text-sm text-soft">in {plural(until, "day")}</span>}
            {t.state === "DONE" && !t.reviewed && <span className="text-sm text-zellige-ink">Tell others how it was</span>}
          </span>
        </span>
        <ArrowUpRight className="mt-2 mr-2 size-5 text-soft transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5 max-sm:hidden" aria-hidden />
      </Link>
    </li>
  );
};

export function TripsPage() {
  return (
    <Need title="Your trips are here" why="Sign in to see your nights, your bills and your keys.">
      {() => <Trips />}
    </Need>
  );
}

function Trips() {
  const { data } = useTripsQuery();
  const { data: lines = [] } = useWaitingQuery();
  const [leave] = useLeaveLineMutation();
  const now = useNow();
  const day = today();
  const parts: [string, Trip[]][] = [
    ["To finish", data?.filter((t) => t.state === "HELD" || t.state === "ASKED") ?? []],
    ["Now and next", data?.filter((t) => t.state === "CONFIRMED" && t.to >= day).sort((a, b) => a.from.localeCompare(b.from)) ?? []],
    ["Before", data?.filter((t) => !["HELD", "ASKED"].includes(t.state) && !(t.state === "CONFIRMED" && t.to >= day)) ?? []],
  ];
  return (
    <div className="wrap max-w-4xl pt-10">
      <h1 className="text-[2rem]">Your trips</h1>
      {!data && <Skeleton className="mt-8 h-38 rounded-2xl" />}
      {data && !data.length && (
        <Empty title="No trips yet" action={<Button nativeButton={false} render={<Link href="/search" />}>Find a home</Button>}>
          When you reserve a home, its dates, its bill and its key come here.
        </Empty>
      )}
      {parts.map(
        ([name, list]) =>
          list.length > 0 && (
            <section key={name} className="mt-9">
              <h2 className="text-lg">{name}</h2>
              <ul className="mt-4 grid grid-cols-1 gap-3.5">
                {list.map((t) => (
                  <TripRow key={t.id} t={t} now={now} />
                ))}
              </ul>
            </section>
          ),
      )}
      {lines.length > 0 && (
        <section className="mt-9">
          <h2 className="text-lg">Next in line</h2>
          <p className="mt-1 text-soft">When these nights become free, we hold them for you for two hours.</p>
          <ul className="mt-4 divide-y border-y">
            {lines.map((w) => (
              <li key={w.id} className="flex items-center gap-4 py-3.5">
                <span className="figure grid size-11 shrink-0 place-items-center rounded-full bg-brass-soft font-semibold text-brass">{w.tripId ? "!" : w.line}</span>
                <span className="min-w-0 flex-1 leading-snug">
                  <Link href={w.tripId ? `/trips/${w.tripId}` : `/stays/${w.homeId}?from=${w.from}&to=${w.to}&guests=${w.guests}`} className="ring-focus block truncate rounded-sm font-medium hover:underline hover:underline-offset-4">
                    {w.home}
                  </Link>
                  <span className="text-sm text-soft">
                    {w.place}, {span(w.from, w.to)}. {w.tripId ? "It is free and held for you now." : w.line === 1 ? "You are the first." : `${plural(w.line - 1, "person", "people")} before you.`}
                  </span>
                </span>
                <Button variant="ghost" size="icon-sm" aria-label={`Leave the line for ${w.home}`} onClick={() => act(leave(w.id), "You left the line")}>
                  <X />
                </Button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}

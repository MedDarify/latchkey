"use client";

import { ArrowRight, ChevronLeft, ChevronRight, Search } from "lucide-react";
import Link from "next/link";
import { useRef } from "react";
import { cn } from "cn";
import { CardGhost, HomeCard } from "@/components/home-card";
import { Button } from "@/components/ui/button";
import { span } from "@/lib/day";
import { write } from "@/lib/filter";
import { plural } from "@/lib/format";
import { themes, toneOf } from "@/lib/names";
import { type Filter, useHomesQuery, useTrendsQuery } from "@/store/api";

export function Themes() {
  return (
    <nav aria-label="Kinds of trips" className="quiet-scroll wrap flex gap-2 overflow-x-auto py-1">
      {themes.map(({ id, name, icon: Icon }) => (
        <Link key={id} href={`/search?theme=${id}`} className="ring-focus flex h-11 shrink-0 items-center gap-2.5 rounded-full border border-ink/20 px-4.5 transition-colors hover:border-ink/60 hover:bg-panel">
          <Icon className="size-4.5 text-zellige-ink" strokeWidth={1.8} />
          {name}
        </Link>
      ))}
    </nav>
  );
}

/** Homes side by side, as many as fit, and the rest behind an arrow. */
export function Row({ title, line, filter }: { title: string; line: string; filter: Filter }) {
  const strip = useRef<HTMLDivElement>(null);
  const { data } = useHomesQuery(filter);
  const turn = (n: number) => strip.current?.scrollBy({ left: n * strip.current.clientWidth * 0.8, behavior: "smooth" });
  if (data && !data.homes.length) return null;
  return (
    <section>
      <div className="wrap flex items-end justify-between gap-6">
        <div>
          <h2 className="text-[1.45rem]">
            <Link href={`/search${write(filter)}`} className="ring-focus rounded-sm hover:underline hover:decoration-2 hover:underline-offset-4">
              {title}
            </Link>
          </h2>
          <p className="mt-1 text-soft">{line}</p>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <Button variant="link" className="mr-2 max-sm:text-xs" nativeButton={false} render={<Link href={`/search${write(filter)}`} />}>
            {data ? `See all ${data.count}` : "See all"}
          </Button>
          <Button variant="outline" size="icon-sm" className="pointer-coarse:hidden" aria-label="Back" onClick={() => turn(-1)}>
            <ChevronLeft />
          </Button>
          <Button variant="outline" size="icon-sm" className="pointer-coarse:hidden" aria-label="More homes" onClick={() => turn(1)}>
            <ChevronRight />
          </Button>
        </div>
      </div>
      <div ref={strip} className="quiet-scroll mt-5 snap-x scroll-px-[max(clamp(1.1rem,4vw,3rem),calc((100vw-84rem)/2+3rem))] overflow-x-auto overscroll-x-contain">
        <div className="mx-auto flex w-max min-w-full gap-5 px-[max(clamp(1.1rem,4vw,3rem),calc((100vw-84rem)/2+3rem))]">
          {data ? data.homes.map((h) => <HomeCard key={h.id} home={h} filter={filter} className="w-[17.4rem] shrink-0 snap-start" sizes="280px" />) : Array.from({ length: 5 }, (_, i) => <CardGhost key={i} className="w-[17.4rem] shrink-0" />)}
        </div>
      </div>
    </section>
  );
}

/** What other people look for this week. It is counted from the real searches. */
export function Trends() {
  const { data = [] } = useTrendsQuery();
  if (data.length < 3) return null;
  return (
    <section className="wrap">
      <h2 className="text-[1.45rem]">Where people look this week</h2>
      <ul className="mt-5 grid gap-x-10 sm:grid-cols-2 lg:grid-cols-3">
        {data.slice(0, 6).map((t) => (
          <li key={`${t.place}-${t.from}`} className="border-t">
            <Link href={`/search${write({ place: t.place, from: t.from, to: t.to })}`} className="group ring-focus flex items-center gap-4 rounded-sm py-4">
              <span className="h-10 w-1.5 rounded-full" style={{ background: toneOf(t.place).wood }} />
              <span className="flex-1 leading-snug">
                <span className="block font-medium">{t.place}</span>
                <span className="text-sm text-soft">{t.from ? span(t.from, t.to) : "Any dates"}</span>
              </span>
              <span className="figure flex items-center gap-1.5 text-sm text-soft">
                <Search className="size-3.5" /> {plural(t.searches, "search", "searches")}
              </span>
              <ArrowRight className={cn("size-4 text-soft transition-transform group-hover:translate-x-1")} aria-hidden />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}

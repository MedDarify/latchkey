"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";
import { cn } from "cn";
import { Photo } from "@/components/photo";
import { Stars } from "@/components/small";
import { Skeleton } from "@/components/ui/skeleton";
import { Save } from "@/features/save";
import { stay } from "@/lib/filter";
import { mad, plural } from "@/lib/format";
import { kinds } from "@/lib/names";
import type { Card } from "@/lib/types";
import type { Filter } from "@/store/api";

/** One home in a row or a grid. You can look through its photos without opening it. */
export function HomeCard({ home, filter = {}, sizes = "(min-width: 1280px) 22vw, (min-width: 768px) 32vw, 90vw", eager, className, children, onHover }: { home: Card; filter?: Filter; sizes?: string; eager?: boolean; className?: string; children?: React.ReactNode; onHover?: (id: string) => void }) {
  const strip = useRef<HTMLDivElement>(null);
  const [at, setAt] = useState(0);
  const turn = (n: number) => strip.current?.scrollBy({ left: n * strip.current.clientWidth, behavior: "smooth" });
  const link = `/stays/${home.id}${stay(filter)}`;
  return (
    <article className={cn("group/card relative", className)} onPointerEnter={() => onHover?.(home.id)} onPointerLeave={() => onHover?.("")}>
      <div className="relative overflow-hidden rounded-xl bg-panel">
        <div ref={strip} onScroll={(e) => setAt(Math.round(e.currentTarget.scrollLeft / e.currentTarget.clientWidth))} className="quiet-scroll flex aspect-[4/4.6] snap-x snap-mandatory overflow-x-auto overscroll-x-contain">
          {home.photos.map((p, i) => (
            <Link key={p.url} href={link} tabIndex={-1} aria-hidden draggable={false} className="relative h-full w-full shrink-0 snap-center">
              {/* The others load when somebody starts to turn the pages. */}
              {(i <= at + 1 || i === 0) && <Photo src={p.url} alt="" sizes={sizes} eager={eager && i === 0} />}
            </Link>
          ))}
        </div>
        {home.loved && <span className="pointer-events-none absolute top-3 left-3 rounded-full bg-white px-3 py-1 text-xs font-medium text-[#0d2b22]">Guests love it</span>}
        <Save homeId={home.id} title={home.title} onPhoto className="absolute top-2 right-2" />
        {home.photos.length > 1 && (
          <>
            {([[-1, ChevronLeft, "left-2", "Photo before"], [1, ChevronRight, "right-2", "Next photo"]] as const).map(([n, Icon, side, name]) => (
              <button key={n} type="button" aria-label={name} onClick={() => turn(n)} className={cn("ring-focus absolute top-1/2 grid size-8 -translate-y-1/2 place-items-center rounded-full bg-white/92 text-[#0d2b22] opacity-0 transition-opacity focus-visible:opacity-100 pointer-coarse:hidden", side, (n < 0 ? at > 0 : at < home.photos.length - 1) && "group-hover/card:opacity-100")}>
                <Icon className="size-4.5" />
              </button>
            ))}
            <span className="pointer-events-none absolute inset-x-0 bottom-3 flex justify-center gap-1.5" aria-hidden>
              {home.photos.map((p, i) => (
                <span key={p.url} className={cn("h-1.5 rounded-full bg-white transition-all", i === at ? "w-4" : "w-1.5 opacity-60")} />
              ))}
            </span>
          </>
        )}
      </div>
      <div className="mt-3 leading-snug">
        <div className="flex items-start justify-between gap-3">
          <h3 className="min-w-0 truncate text-[0.98rem] leading-snug tracking-[-0.01em]">
            <Link href={link} className="ring-focus rounded-sm hover:underline hover:underline-offset-4">
              {home.title}
            </Link>
          </h3>
          <Stars rating={home.rating} className="text-sm" />
        </div>
        <p className="truncate text-sm text-soft">
          {kinds[home.kind]?.one} in {home.area}, {home.place}
        </p>
        <p className="figure mt-1 text-sm">
          {home.total ? (
            <>
              <strong>{mad(home.total)}</strong> <span className="text-soft">for {plural(home.nights, "night")}, all in</span>
            </>
          ) : (
            <>
              <strong>{mad(home.night)}</strong> <span className="text-soft">a night</span>
            </>
          )}
        </p>
        {children}
      </div>
    </article>
  );
}

export const CardGhost = ({ className }: { className?: string }) => (
  <div className={className} aria-hidden>
    <Skeleton className="aspect-[4/4.6] rounded-xl" />
    <Skeleton className="mt-3 h-4 w-3/4" />
    <Skeleton className="mt-2 h-4 w-1/2" />
  </div>
);

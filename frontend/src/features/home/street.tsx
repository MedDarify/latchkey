"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Door } from "@/components/door";
import { mad } from "@/lib/format";
import type { Town } from "@/lib/types";
import { useTownsQuery } from "@/store/api";

/**
 * Nine towns, nine doors. They open one after another when the page comes up. It is the one thing on the site that moves
 * by itself. The towns are in the page from the server, so the doors are there before any script runs. If the server
 * could not get them, the browser asks.
 */
export function Street({ towns: first }: { towns: Town[] }) {
  const { data: towns = first } = useTownsQuery(undefined, { skip: first.length > 0 });
  const [open, setOpen] = useState(false);
  useEffect(() => {
    const t = setTimeout(() => setOpen(true), 250);
    return () => clearTimeout(t);
  }, []);
  return (
    <div className="quiet-scroll snap-x overflow-x-auto overscroll-x-contain pt-1 max-lg:scroll-px-[clamp(1.1rem,4vw,3rem)]">
      <ul className="wrap flex gap-3.5 max-lg:w-max lg:gap-[1.35vw]">
        {towns.map((t, i) => (
          <li key={t.name} className="w-34 shrink-0 snap-start lg:w-0 lg:flex-1">
            <Link href={`/search?place=${encodeURIComponent(t.name)}`} className="group ring-focus block rounded-lg">
              <span className="relative block transition-transform duration-300 group-hover:-translate-y-1.5">
                <Door town={t.name} photo={t.photo} open={open} wait={i * 130} eager={i < 5} sizes="(min-width: 1024px) 13vw, 136px" />
              </span>
              {/* The doorstep, with the name of the town as it is written there */}
              <span lang="ar" className="block truncate rounded-b-md bg-panel py-1 text-center text-[0.8125rem] text-soft">
                {t.local}
              </span>
              <span className="mt-2.5 block truncate leading-tight font-medium">{t.name}</span>
              <span className="figure block text-[0.8125rem] text-soft">from {mad(t.from)}</span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}

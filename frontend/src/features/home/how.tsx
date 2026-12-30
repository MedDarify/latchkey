"use client";

import { KeyRound } from "lucide-react";
import Link from "next/link";
import { useState } from "react";
import { Door } from "@/components/door";
import { Face } from "@/components/photo";
import { Counter } from "@/components/search-bar";
import { Slide } from "@/components/slide";
import { Button } from "@/components/ui/button";
import { exact, mad } from "@/lib/format";

/** The three things that are different here, and you can try two of them right on the page. */
export function How() {
  const [open, setOpen] = useState(false);
  const [n, setN] = useState(4);
  const total = 486_000;
  const share = Math.floor(total / n);
  const names = ["You", "Adam", "Lina", "Yuki", "Tom", "Marta", "Luc", "Ines"].slice(0, n);
  return (
    <section id="how" className="wrap grid gap-x-16 gap-y-14 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1fr)]">
      <div className="flex flex-col-reverse gap-x-8 rounded-3xl bg-panel p-7 pb-0 sm:flex-row sm:items-end sm:p-10 sm:pb-0">
        <div className="mx-auto w-52 shrink-0 sm:w-[44%] sm:max-w-64">
          <Door town="Fes" photo="/homes/white-fountain-1.webp" alt="White courtyard with a fountain" open={open} sizes="260px" />
        </div>
        <div className="min-w-0 flex-1 pb-8 sm:self-center sm:pb-10">
          <KeyRound className="size-7 text-brass" strokeWidth={1.7} />
          <h2 className="mt-4 text-[1.6rem]">Your phone is the key</h2>
          <p className="mt-3 text-soft">The code for the door changes every five minutes and works only while you stay. Send it to the friends you travel with.</p>
          <div className="mt-6">
            {open ? (
              <Button variant="outline" className="h-15 w-full" onClick={() => setOpen(false)}>
                Close the door
              </Button>
            ) : (
              <Slide label="Slide to open" done="Come in" onSlide={() => new Promise((ok) => setTimeout(ok, 350))} onDone={() => setOpen(true)} />
            )}
          </div>
        </div>
      </div>
      <div className="flex flex-col justify-between gap-10">
        <div>
          <h2 className="text-[1.6rem]">One booking, a bill for each of you</h2>
          <p className="mt-3 max-w-[55ch] text-soft">Everybody gets a link and pays their own part. The home is held for a day, and when one of you cannot come, the parts change with one press.</p>
          <div className="mt-6 flex flex-wrap items-center gap-x-8 gap-y-4 border-y py-5">
            <Counter label="People who pay" value={n} min={1} max={8} onChange={setN} />
            <span className="flex -space-x-2">
              {names.map((x) => (
                <Face key={x} name={x} className="size-9 border-2 border-page" />
              ))}
            </span>
            <span className="figure ml-auto text-right leading-snug">
              <span className="block text-xl font-semibold">{exact(share)}</span>
              <span className="text-sm text-soft">each, of {mad(total)}</span>
            </span>
          </div>
        </div>
        <div className="grid gap-8 sm:grid-cols-2">
          <div>
            <h3 className="text-lg">Next in line</h3>
            <p className="mt-2 text-soft">The nights you want are taken? Stand in line. When they become free we hold them for you for two hours.</p>
          </div>
          <div>
            <h3 className="text-lg">Measured, not promised</h3>
            <p className="mt-2 text-soft">
              Wifi speed, noise at night and the number of stairs are on every page, and guests confirm them.{" "}
              <Link href="/search?noise=25&sort=QUIET" className="ring-focus rounded-sm text-zellige-ink underline underline-offset-4">
                Show the quietest homes
              </Link>
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}

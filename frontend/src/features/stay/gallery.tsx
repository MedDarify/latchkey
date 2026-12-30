"use client";

import { ChevronLeft, ChevronRight, Expand } from "lucide-react";
import { useRef, useState } from "react";
import { cn } from "cn";
import { Photo } from "@/components/photo";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import type { Photo as P } from "@/lib/types";

const shapes = ["aspect-[1.5]", "aspect-[0.78]", "aspect-[1.25]", "aspect-[0.78]", "aspect-[1.5]"];

/** The photos as one long strip, like walking through the house. A press shows one photo as large as the screen. */
export function Gallery({ photos }: { photos: P[] }) {
  const [at, setAt] = useState(-1);
  const strip = useRef<HTMLDivElement>(null);
  const roll = (n: number) => strip.current?.scrollBy({ left: n * strip.current.clientWidth * 0.6, behavior: "smooth" });
  const turn = (n: number) => setAt((i) => (i + n + photos.length) % photos.length);
  const now = photos[at];
  return (
    <div className="relative">
      <div ref={strip} className="quiet-scroll snap-x overflow-x-auto overscroll-x-contain">
        <div className="mx-auto flex h-[clamp(17rem,31vw,29rem)] w-max min-w-full gap-2.5 px-[max(clamp(1.1rem,4vw,3rem),calc((100vw-84rem)/2+3rem))] sm:gap-3.5">
          {photos.map((p, i) => (
            <button key={p.url} type="button" onClick={() => setAt(i)} aria-label={`${p.alt}. Show it large`} className={cn("group ring-focus relative h-full shrink-0 snap-center overflow-hidden rounded-xl bg-panel", shapes[i % shapes.length], "max-sm:max-w-[88vw]")}>
              <Photo src={p.url} alt={p.alt} eager={i < 2} sizes={i % 2 ? "(min-width: 640px) 25vw, 60vw" : "(min-width: 640px) 48vw, 90vw"} />
              <span className="absolute right-3 bottom-3 grid size-9 place-items-center rounded-full bg-white/92 text-[#0d2b22] opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
                <Expand className="size-4" />
              </span>
            </button>
          ))}
        </div>
      </div>
      <div className="wrap pointer-events-none absolute inset-0 flex items-center justify-between pointer-coarse:hidden">
        <Button variant="light" size="icon" className="pointer-events-auto -ml-5 shadow-lift" aria-label="Photos before" onClick={() => roll(-1)}>
          <ChevronLeft />
        </Button>
        <Button variant="light" size="icon" className="pointer-events-auto -mr-5 shadow-lift" aria-label="More photos" onClick={() => roll(1)}>
          <ChevronRight />
        </Button>
      </div>
      <Dialog open={!!now} onOpenChange={(o) => !o && setAt(-1)}>
        <DialogContent
          className="h-dvh w-screen max-w-none grid-rows-[minmax(0,1fr)_auto] rounded-none border-0 bg-[#04120d] p-4 text-white ring-0 sm:max-w-none sm:p-8 [&_[data-slot=dialog-close]]:text-white"
          onKeyDown={(e) => {
            if (e.key === "ArrowRight") turn(1);
            if (e.key === "ArrowLeft") turn(-1);
          }}
        >
          <DialogTitle className="sr-only">Photos</DialogTitle>
          <div className="relative">{now && <Photo src={now.url} alt={now.alt} sizes="100vw" className="object-contain" />}</div>
          <div className="flex items-center justify-between gap-4 pt-3">
            <Button variant="light" size="icon" aria-label="Photo before" onClick={() => turn(-1)}>
              <ChevronLeft />
            </Button>
            <DialogDescription className="text-center text-white/85">
              {now?.alt} <span className="figure text-white/60">({at + 1} of {photos.length})</span>
            </DialogDescription>
            <Button variant="light" size="icon" aria-label="Next photo" onClick={() => turn(1)}>
              <ChevronRight />
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

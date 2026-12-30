"use client";

import { KeyRound } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import SlideCommit from "@/components/bits/SlideCommit";

/** The brass slider that opens a door. As wide as its box. */
export function Slide({ label, done, error, onSlide, onDone, disabled }: { label: string; done: string; error?: string; onSlide: () => Promise<unknown>; onDone?: () => void; disabled?: boolean }) {
  const box = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const see = new ResizeObserver(([e]) => setWidth(Math.round(e!.contentRect.width)));
    if (box.current) see.observe(box.current);
    return () => see.disconnect();
  }, []);
  return (
    <div ref={box} className="h-15 w-full">
      {width > 0 && (
        <SlideCommit
          label={<span className="text-ink">{label}</span>}
          doneLabel={done}
          errorLabel={<span className="text-bad">{error}</span>}
          width={width}
          height={60}
          radius={30}
          trackColor="var(--well)"
          handleColor="#d9a441"
          successColor="#00704d"
          dangerColor="#b3321f"
          icon={<KeyRound className="size-5.5" />}
          onConfirm={onSlide}
          onDone={onDone}
          disabled={disabled}
        />
      )}
    </div>
  );
}

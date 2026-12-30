"use client";

import { Star } from "lucide-react";
import { useState } from "react";
import { Face } from "@/components/photo";
import { Button } from "@/components/ui/button";
import { monthYear, plural } from "@/lib/format";
import { useReviewsQuery } from "@/store/api";

export function Reviews({ id, rating, count }: { id: string; rating: number; count: number }) {
  const { data } = useReviewsQuery(id);
  const [all, setAll] = useState(false);
  const [word, setWord] = useState("");
  if (!count) return <section><h2 className="text-xl">No reviews yet</h2><p className="mt-2 text-soft">You could be the first to write one.</p></section>;
  const list = data?.reviews.filter((r) => !word || r.text.toLowerCase().includes(word.toLowerCase())) ?? [];
  const most = Math.max(1, ...(data?.stars ?? []));
  return (
    <section>
      <div className="grid gap-8 sm:grid-cols-[13rem_1fr]">
        <div>
          <h2 className="figure flex items-center gap-2 text-[2.1rem] leading-none">
            <Star className="size-7 fill-current" aria-hidden /> {rating.toFixed(2)}
          </h2>
          <p className="mt-2 text-sm text-soft">from {plural(count, "guest")} who stayed here</p>
        </div>
        <ul className="grid max-w-sm gap-1.5 self-center text-sm">
          {[5, 4, 3, 2, 1].map((s) => {
            const n = data?.stars[s - 1] ?? 0;
            return (
              <li key={s} className="figure flex items-center gap-3">
                <span className="w-2">{s}</span>
                <span className="h-1.5 flex-1 rounded-full bg-well">
                  <span className="block h-full rounded-full bg-zellige" style={{ width: `${(n / most) * 100}%` }} />
                </span>
                <span className="w-5 text-right text-soft">{n}</span>
              </li>
            );
          })}
        </ul>
      </div>
      {!!data?.words.length && (
        <div className="mt-7 flex flex-wrap items-center gap-2 text-sm" role="group" aria-label="Words that guests use">
          <span className="mr-1 text-soft">Guests talk about</span>
          {data.words.map((w) => (
            <button key={w.word} type="button" aria-pressed={word === w.word} onClick={() => setWord(word === w.word ? "" : w.word)} className="ring-focus figure rounded-full bg-panel px-3.5 py-1.5 hover:bg-well aria-pressed:bg-zellige-soft aria-pressed:text-zellige-ink">
              {w.word} <span className="text-soft">{w.count}</span>
            </button>
          ))}
        </div>
      )}
      <ul className="mt-8 grid gap-x-14 gap-y-9 sm:grid-cols-2">
        {list.slice(0, all || word ? undefined : 6).map((r) => (
          <li key={r.id}>
            <div className="flex items-center gap-3">
              <Face name={r.person} photo={r.photo} />
              <span className="leading-snug">
                <span className="block font-medium">{r.person}</span>
                <span className="text-sm text-soft">
                  {r.town ? `${r.town}, ` : ""}
                  {monthYear(r.at)}
                </span>
              </span>
              <span className="ml-auto flex gap-0.5" role="img" aria-label={`${r.stars} of 5 stars`}>
                {[1, 2, 3, 4, 5].map((s) => (
                  <Star key={s} className={s <= r.stars ? "size-3.5 fill-current" : "size-3.5 text-soft/50"} />
                ))}
              </span>
            </div>
            <p className="mt-3">{r.text}</p>
            {!r.right && <p className="mt-2 text-sm text-bad">Says that one of the measured facts is not right</p>}
          </li>
        ))}
      </ul>
      {!all && !word && list.length > 6 && (
        <Button variant="outline" className="mt-8" onClick={() => setAll(true)}>
          Show all {list.length} reviews
        </Button>
      )}
    </section>
  );
}

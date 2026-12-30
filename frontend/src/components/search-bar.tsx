"use client";

import { CalendarDays, MapPin, Minus, Plus, Search, Users } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { cn } from "cn";
import { Calendar } from "@/components/calendar";
import { DoorSign } from "@/components/door";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { nights, span } from "@/lib/day";
import { fromWish, write } from "@/lib/filter";
import { plural } from "@/lib/format";
import { useMedia } from "@/lib/hooks";
import { toneOf } from "@/lib/names";
import { act } from "@/lib/act";
import { type Filter, useLazyWishQuery, useTownsQuery } from "@/store/api";

export function Counter({ value, onChange, min = 1, max = 16, label }: { value: number; onChange: (n: number) => void; min?: number; max?: number; label: string }) {
  return (
    <span className="inline-flex items-center gap-3" role="group" aria-label={label}>
      <Button type="button" variant="outline" size="icon-sm" aria-label="One less" disabled={value <= min} onClick={() => onChange(value - 1)}>
        <Minus />
      </Button>
      <output className="figure w-5 text-center font-medium">{value}</output>
      <Button type="button" variant="outline" size="icon-sm" aria-label="One more" disabled={value >= max} onClick={() => onChange(value + 1)}>
        <Plus />
      </Button>
    </span>
  );
}

function Part({ icon: Icon, name, value, children, open, setOpen, wide, className }: { icon: typeof MapPin; name: string; value?: string; children: React.ReactNode; open: boolean; setOpen: (o: boolean) => void; wide?: boolean; className?: string }) {
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger className={cn("ring-focus flex h-14 min-w-0 items-center gap-3 rounded-full px-5 text-left max-sm:rounded-2xl sm:flex-1 transition-colors hover:bg-panel aria-expanded:bg-panel", className)}>
        <Icon className="size-4.5 shrink-0 text-soft" aria-hidden />
        <span className="min-w-0 leading-tight">
          <span className="block text-xs text-soft">{name}</span>
          <span className="block truncate font-medium">{value}</span>
        </span>
      </PopoverTrigger>
      <PopoverContent align="start" sideOffset={12} className={cn("max-w-[calc(100vw-2rem)] rounded-2xl p-5 shadow-lift", wide ? "w-[43rem]" : "w-80")}>
        {children}
      </PopoverContent>
    </Popover>
  );
}

/** Where, when and who. */
export function SearchBar({ start = {}, onSearch, className }: { start?: Filter; onSearch?: (f: Filter) => void; className?: string }) {
  const router = useRouter();
  const { data: towns = [] } = useTownsQuery();
  const [f, set] = useState<Filter>(start);
  const [open, setOpen] = useState<"" | "where" | "when" | "who">("");
  const small = !useMedia("(min-width: 640px)");
  const go = (next = f) => {
    setOpen("");
    if (onSearch) onSearch(next);
    else router.push(`/search${write(next)}`);
  };
  const part = (k: "where" | "when" | "who") => ({ open: open === k, setOpen: (o: boolean) => setOpen(o ? k : "") });
  return (
    <div className={cn("box flex flex-col p-1.5 shadow-lift sm:flex-row sm:items-center sm:rounded-full", className)}>
      <Part icon={MapPin} name="Where" value={f.place ?? "All of Morocco"} {...part("where")}>
        <div className="-m-2 grid">
          {[{ name: "", line: "Every town", local: "" }, ...towns].map((t) => (
            <button
              key={t.name || "all"}
              type="button"
              aria-pressed={(f.place ?? "") === t.name}
              onClick={() => {
                set({ ...f, place: t.name || undefined });
                setOpen(f.from ? "" : "when");
              }}
              className="ring-focus flex items-center gap-3.5 rounded-xl px-2.5 py-1.5 text-left hover:bg-panel aria-pressed:bg-zellige-soft"
            >
              {t.name ? <DoorSign town={t.name} /> : <MapPin className="size-6 text-soft" />}
              <span className="min-w-0 flex-1 leading-tight">
                <span className="block font-medium">{t.name || "All of Morocco"}</span>
                <span className="block truncate text-[0.8125rem] text-soft">{t.line}</span>
              </span>
              <span lang="ar" className="text-soft">
                {t.local}
              </span>
            </button>
          ))}
        </div>
      </Part>
      <span className="mx-5 h-px bg-line sm:mx-0 sm:h-7 sm:w-px" />
      <Part icon={CalendarDays} name="When" value={f.from && f.to ? span(f.from, f.to) : "Any dates"} wide {...part("when")}>
        <Calendar months={small ? 1 : 2} value={{ from: f.from ?? "", to: f.to ?? "" }} onChange={(r) => { set({ ...f, from: r.from || undefined, to: r.to || undefined }); if (r.to) setOpen("who"); }} />
        <div className="mt-2 flex items-center justify-between border-t pt-4 text-sm">
          <span className="text-soft">{f.from && f.to ? plural(nights(f.from, f.to), "night") : f.from ? "Now choose the day you leave" : "Choose the day you arrive"}</span>
          <Button variant="link" onClick={() => set({ ...f, from: undefined, to: undefined })}>
            Clear dates
          </Button>
        </div>
      </Part>
      <span className="mx-5 h-px bg-line sm:mx-0 sm:h-7 sm:w-px" />
      <Part icon={Users} name="Who" value={f.guests ? plural(f.guests, "guest") : "Any group"} {...part("who")}>
        <div className="flex items-center justify-between">
          <span>
            <span className="block font-medium">Guests</span>
            <span className="text-[0.8125rem] text-soft">Children count too</span>
          </span>
          <Counter label="Guests" value={f.guests ?? 0} min={0} onChange={(n) => set({ ...f, guests: n || undefined })} />
        </div>
      </Part>
      <Button size="lg" className="mt-1.5 h-14 px-7 sm:mt-0" onClick={() => go()}>
        <Search /> Search
      </Button>
    </div>
  );
}

/** One sentence instead of five menus. */
export function WishBar({ className, onFound }: { className?: string; onFound?: (f: Filter, heard: string[]) => void }) {
  const router = useRouter();
  const [ask, { isFetching }] = useLazyWishQuery();
  const [text, setText] = useState("");
  return (
    <form
      className={cn("box flex items-center gap-2 rounded-full p-1.5 shadow-lift", className)}
      onSubmit={(e) => {
        e.preventDefault();
        if (!text.trim()) return;
        void act({
          unwrap: async () => {
            const w = await ask(text.trim()).unwrap();
            const f = fromWish(w);
            if (onFound) onFound(f, w.heard);
            else router.push(`/search${write(f)}${write(f) ? "&" : "?"}said=${encodeURIComponent(text.trim())}`);
          },
        });
      }}
    >
      <input value={text} onChange={(e) => setText(e.target.value)} maxLength={300} aria-label="Say what you look for" placeholder="A quiet riad in Fes for four with a terrace, under 1200" className="h-14 min-w-0 flex-1 rounded-full bg-transparent px-5 outline-none placeholder:text-soft" />
      <Button type="submit" size="lg" className="h-14 px-7" disabled={isFetching} aria-label="Search">
        <Search /> <span className="max-sm:hidden">Search</span>
      </Button>
    </form>
  );
}

/** The one-line version in the header. */
export function SearchSummary({ f, onClick }: { f: Filter; onClick: () => void }) {
  return (
    <button type="button" onClick={onClick} className="ring-focus box flex h-11 min-w-0 items-center gap-3 rounded-full pr-1.5 pl-4 text-sm transition-shadow hover:shadow-lift">
      {f.place && <span className="size-2.5 shrink-0 rounded-full" style={{ background: toneOf(f.place).wood }} />}
      <span className="truncate font-medium">{f.place ?? "All of Morocco"}</span>
      <span className="h-5 w-px shrink-0 bg-line" />
      <span className="truncate text-soft">{f.from && f.to ? span(f.from, f.to) : "Any dates"}</span>
      <span className="h-5 w-px shrink-0 bg-line max-sm:hidden" />
      <span className="truncate text-soft max-sm:hidden">{f.guests ? plural(f.guests, "guest") : "Guests"}</span>
      <span className="grid size-8 shrink-0 place-items-center rounded-full bg-zellige text-zellige-on">
        <Search className="size-4" />
      </span>
    </button>
  );
}

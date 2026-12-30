"use client";

import { Bell as BellIcon, CalendarHeart, HandCoins, KeyRound, type LucideIcon, Luggage, Star, TrendingUp } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { cn } from "cn";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { ago } from "@/lib/format";
import { useNoticesQuery, useSeenMutation } from "@/store/api";

const icons: Record<string, LucideIcon> = { ASK: Luggage, YES: Luggage, NO: Luggage, OVER: Luggage, SOON: Luggage, CANCELLED: Luggage, BOOKED: CalendarHeart, NEXT: CalendarHeart, KEY: KeyRound, DOOR: KeyRound, PAID: HandCoins, MONEY: HandCoins, REVIEW: Star, STARS: Star, ADVICE: TrendingUp };

export function Bell() {
  const { data = [] } = useNoticesQuery();
  const [seen] = useSeenMutation();
  const [open, setOpen] = useState(false);
  const router = useRouter();
  const fresh = data.filter((n) => !n.read).length;
  return (
    <Popover
      open={open}
      onOpenChange={(o) => {
        setOpen(o);
        // Closing the list means that you have read it.
        if (!o && fresh) void seen();
      }}
    >
      <PopoverTrigger render={<Button variant="ghost" size="icon" className="relative" aria-label={fresh ? `News, ${fresh} new` : "News"} />}>
        <BellIcon />
        {fresh > 0 && <span className="absolute top-2 right-2 size-2.5 rounded-full border-2 border-page bg-zellige" />}
      </PopoverTrigger>
      <PopoverContent align="end" sideOffset={10} className="max-h-[min(34rem,75dvh)] w-96 max-w-[calc(100vw-1.5rem)] gap-0 overflow-y-auto rounded-2xl p-2 shadow-lift">
        <h2 className="px-3 py-2.5 text-base">News</h2>
        {!data.length && <p className="px-3 pb-4 text-soft">Nothing yet. News about your trips and homes comes here.</p>}
        {data.map((n) => {
          const Icon = icons[n.kind] ?? BellIcon;
          return (
            <button
              key={n.id}
              type="button"
              onClick={() => {
                setOpen(false);
                if (fresh) void seen();
                if (n.link) router.push(n.link);
              }}
              className="ring-focus flex w-full gap-3.5 rounded-xl p-3 text-left hover:bg-panel"
            >
              <span className={cn("grid size-9 shrink-0 place-items-center rounded-full", n.read ? "bg-panel text-soft" : "bg-zellige-soft text-zellige-ink")}>
                <Icon className="size-4.5" />
              </span>
              <span className="min-w-0 leading-snug">
                <span className="block font-medium">{n.title}</span>
                <span className="block text-[0.8125rem] text-soft">{n.text}</span>
                <span className="mt-0.5 block text-xs text-soft">{ago(n.at)}</span>
              </span>
            </button>
          );
        })}
      </PopoverContent>
    </Popover>
  );
}

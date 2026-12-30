"use client";

import { Check, Plus } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { cn } from "cn";
import PulseHeart from "@/components/bits/PulseHeart";
import { Photo } from "@/components/photo";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { act } from "@/lib/act";
import { plural } from "@/lib/format";
import { useMe } from "@/lib/me";
import { useAddListMutation, useKeepMutation, useListsQuery } from "@/store/api";

const skip = (yes: boolean) => ({ skip: yes });

/** The heart on a home. It is full when the home is on one of your lists. */
export function Save({ homeId, title, onPhoto, className }: { homeId: string; title: string; onPhoto?: boolean; className?: string }) {
  const { data: me } = useMe();
  const { data: lists = [] } = useListsQuery(undefined, skip(!me));
  const [open, setOpen] = useState(false);
  const router = useRouter();
  const saved = lists.some((l) => l.homes.some((h) => h.id === homeId));
  return (
    <>
      <span className={cn("grid size-10 place-items-center", className)}>
        <PulseHeart
          liked={saved}
          showCount={false}
          idleOutline
          size={21}
          corner={99}
          likedColor="#ff5b52"
          idleColor={onPhoto ? "#ffffff" : "currentColor"}
          pillColor={onPhoto ? "#0d2b2266" : "transparent"}
          textColor={onPhoto ? "#ffffff" : "currentColor"}
          label={saved ? `Lists with ${title}` : `Save ${title}`}
          onChange={() => (me ? setOpen(true) : router.push(`/login?next=${encodeURIComponent(location.pathname + location.search)}`))}
        />
      </span>
      {open && <Choose homeId={homeId} title={title} close={() => setOpen(false)} />}
    </>
  );
}

function Choose({ homeId, title, close }: { homeId: string; title: string; close: () => void }) {
  const { data: lists = [] } = useListsQuery();
  const [keep] = useKeepMutation();
  const [add, adding] = useAddListMutation();
  const [name, setName] = useState("");
  return (
    <Dialog open onOpenChange={(o) => !o && close()}>
      <DialogContent className="rounded-2xl p-6 sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="text-xl">Save to a list</DialogTitle>
          <DialogDescription>{title}</DialogDescription>
        </DialogHeader>
        <div className="-mx-2 grid max-h-80 overflow-y-auto">
          {lists.map((l) => {
            const on = l.homes.some((h) => h.id === homeId);
            return (
              <button key={l.id} type="button" aria-pressed={on} onClick={() => act(keep({ id: l.id, homeId, on: !on }), on ? `Taken off ${l.name}` : `Saved to ${l.name}`)} className="ring-focus flex items-center gap-3.5 rounded-xl p-2 text-left hover:bg-panel">
                <span className="relative size-13 shrink-0 overflow-hidden rounded-lg bg-panel">{l.homes[0] && <Photo src={l.homes[0].photos[0]?.url ?? ""} sizes="60px" />}</span>
                <span className="min-w-0 flex-1 leading-snug">
                  <span className="block truncate font-medium">{l.name}</span>
                  <span className="text-[0.8125rem] text-soft">
                    {plural(l.homes.length, "home")}
                    {l.people.length > 1 && `, ${l.people.length} people vote`}
                  </span>
                </span>
                <span className={cn("grid size-6 place-items-center rounded-full border", on ? "border-zellige bg-zellige text-zellige-on" : "border-ink/30")}>{on && <Check className="size-3.5" strokeWidth={3} />}</span>
              </button>
            );
          })}
        </div>
        <form
          className="flex gap-2"
          onSubmit={async (e) => {
            e.preventDefault();
            if (name.trim() && (await act(add({ name: name.trim(), homeId }), `Saved to ${name.trim()}`))) setName("");
          }}
        >
          <Input value={name} onChange={(e) => setName(e.target.value)} maxLength={60} placeholder="New list, for example Summer" aria-label="Name of a new list" />
          <Button type="submit" className="h-11" disabled={!name.trim() || adding.isLoading}>
            <Plus /> Add
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}

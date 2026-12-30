"use client";

import { ArrowLeft, Copy, DoorOpen, Link2, MapPin, Phone, Wifi, X } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Door } from "@/components/door";
import { Slide } from "@/components/slide";
import { Empty } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Ghost } from "@/features/need";
import { act } from "@/lib/act";
import { zone } from "@/lib/day";
import { left, moment, time } from "@/lib/format";
import { useNow } from "@/lib/hooks";
import { messageOf, statusOf } from "@/lib/problem";
import type { Key } from "@/lib/types";
import { useKeyQuery, useOpenMutation, useShareKeyMutation, useTakeKeyMutation } from "@/store/api";

const day = (iso: string) => new Intl.DateTimeFormat("en-GB", { weekday: "long", day: "numeric", month: "long", timeZone: zone }).format(new Date(iso));
const copy = async (text: string, said: string) => {
  await navigator.clipboard.writeText(text);
  toast.success(said);
};

/** The key of a trip. `at` is /trips/…/key for the guest, and /keys/… for a friend with a link. */
export function KeyPage({ at, trip }: { at: string; trip?: string }) {
  const { data: key, error, refetch } = useKeyQuery(at);
  const now = useNow();
  // A new code every five minutes. We ask for the next one when this one ends.
  const old = !!key?.until && Date.parse(key.until) <= now;
  useEffect(() => {
    if (old) void refetch();
  }, [old, refetch]);
  const starts = !!key && key.state === "EARLY" && Date.parse(key.opens) <= now;
  useEffect(() => {
    if (starts) void refetch();
  }, [starts, refetch]);

  if (error)
    return (
      <div className="wrap">
        <Empty title={statusOf(error) === 401 ? "Sign in to get your key" : "This key does not work"} action={trip && <Button nativeButton={false} render={<Link href={statusOf(error) === 401 ? `/login?next=/trips/${trip}/key` : `/trips/${trip}`} />}>{statusOf(error) === 401 ? "Sign in" : "Back to the trip"}</Button>}>
          {messageOf(error)}
        </Empty>
      </div>
    );
  if (!key) return <Ghost />;
  return (
    <div className="wrap pt-6">
      {trip && (
        <Button variant="ghost" className="-ml-4" nativeButton={false} render={<Link href={`/trips/${trip}`} />}>
          <ArrowLeft /> The trip
        </Button>
      )}
      <div className="mt-3 grid gap-x-20 gap-y-14 lg:grid-cols-[minmax(0,26rem)_minmax(0,1fr)]">
        <TheDoor k={key} at={at} now={now} />
        <div className="space-y-11 lg:pt-6">
          <Way guide={key.guide} k={key} />
          {key.mine && <Friends k={key} at={at} />}
          {key.log.length > 0 && (
            <section>
              <h2 className="text-lg">Who opened the door</h2>
              <ul className="mt-3 divide-y border-y text-sm">
                {key.log.slice(0, 6).map((o) => (
                  <li key={o.at + o.who} className="flex justify-between gap-4 py-2.5">
                    <span>{o.who}</span>
                    <span className="figure text-soft">{moment(o.at)}</span>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </div>
      </div>
    </div>
  );
}

function TheDoor({ k, at, now }: { k: Key; at: string; now: number }) {
  const [open, opening] = useOpenMutation();
  const [ajar, setAjar] = useState(false);
  useEffect(() => {
    if (!ajar) return;
    const t = setTimeout(() => setAjar(false), 9000); // the lock closes by itself
    return () => clearTimeout(t);
  }, [ajar]);
  const works = k.state === "READY";
  const seconds = k.until ? Math.max(0, (Date.parse(k.until) - now) / 1000) : 0;
  return (
    <section className="flex flex-col items-center text-center">
      <h1 className="text-[1.6rem]">{ajar ? "Welcome in" : k.home}</h1>
      <p className="mt-1 text-soft">
        {k.area}, {k.place}
        {!k.mine && `. This key is for ${k.holder}.`}
      </p>
      <Door town={k.place} home={k.home} photo={k.photo} alt={`${k.home}, seen through the open door`} open={ajar} sizes="300px" eager className="mt-5 w-[clamp(11rem,28vh,18rem)]" />
      <span className="h-3 w-[calc(clamp(11rem,28vh,18rem)+2rem)] rounded-b-md bg-well" aria-hidden />
      <div className="mt-6 w-full max-w-sm">
        {works ? (
          <>
            <p className="figure flex justify-center gap-2" aria-label={`The code is ${k.code.split("").join(" ")}`}>
              {[...k.code].map((c, i) => (
                <span key={i} className="grid h-14 w-11 place-items-center rounded-xl bg-brass-soft text-2xl font-semibold text-brass">
                  {c}
                </span>
              ))}
            </p>
            <div className="mx-auto mt-3 h-1 w-40 overflow-hidden rounded-full bg-well" aria-hidden>
              <span className="block h-full rounded-full bg-brass-lit transition-[width] duration-1000 ease-linear" style={{ width: `${(seconds / 300) * 100}%` }} />
            </div>
            <p className="figure mt-2 text-sm text-soft">Type it at the door, or slide. A new code comes in {k.until ? left(k.until, now) : "a moment"}.</p>
            <div className="mt-4">
              <Slide label="Slide to open the door" done="The door is open" error="The door did not answer. Try again" disabled={opening.isLoading || ajar} onSlide={() => open(at).unwrap()} onDone={() => setAjar(true)} />
            </div>
          </>
        ) : (
          <div className="rounded-2xl bg-panel p-5">
            <p className="font-medium">{k.state === "EARLY" ? `Works from ${time(k.opens)}, ${day(k.opens)}` : "This key has ended"}</p>
            <p className="mt-1 text-sm text-soft">{k.state === "EARLY" ? "The code comes here by itself. You can already send keys to your friends." : `It worked until ${time(k.closes)}, ${day(k.closes)}. Thank you for closing the door.`}</p>
          </div>
        )}
      </div>
    </section>
  );
}

function Way({ guide, k }: { guide: Key["guide"]; k: Key }) {
  if (!guide)
    return (
      <section>
        <h2 className="text-xl">The way to the door</h2>
        <p className="mt-2 text-soft">The address, the way and the wifi password come one day before you arrive.</p>
      </section>
    );
  return (
    <section>
      <h2 className="text-xl">The way to the door</h2>
      <p className="mt-3 flex gap-3">
        <MapPin className="mt-0.5 size-5 shrink-0 text-zellige-ink" aria-hidden />
        <a className="ring-focus rounded-sm underline underline-offset-4" target="_blank" rel="noreferrer" href={`https://www.openstreetmap.org/search?query=${encodeURIComponent(`${guide.address}, ${k.place}`)}`}>
          {guide.address}
        </a>
      </p>
      <ol className="mt-5 grid gap-3">
        {guide.steps.map((s, i) => (
          <li key={i} className="flex gap-4">
            <span className="figure grid size-7 shrink-0 place-items-center rounded-full bg-zellige-soft text-sm font-medium text-zellige-ink">{i + 1}</span>
            <span className="pt-0.5">{s}</span>
          </li>
        ))}
      </ol>
      <div className="mt-7 grid gap-3 sm:grid-cols-2">
        {guide.wifi && (
          <div className="rounded-2xl bg-panel p-5">
            <p className="flex items-center gap-2 text-sm text-soft">
              <Wifi className="size-4" /> Wifi
            </p>
            <p className="mt-1 font-medium">{guide.wifi}</p>
            <button type="button" onClick={() => copy(guide.pass, "Password copied")} className="ring-focus mt-1 inline-flex items-center gap-2 rounded-sm text-soft hover:text-ink">
              <span className="figure">{guide.pass}</span> <Copy className="size-3.5" aria-label="Copy the password" />
            </button>
          </div>
        )}
        {guide.phone && (
          <div className="rounded-2xl bg-panel p-5">
            <p className="flex items-center gap-2 text-sm text-soft">
              <Phone className="size-4" /> When something is wrong
            </p>
            <a href={`tel:${guide.phone.replace(/\s/g, "")}`} className="figure ring-focus mt-1 block rounded-sm font-medium underline underline-offset-4">
              {guide.phone}
            </a>
          </div>
        )}
      </div>
    </section>
  );
}

function Friends({ k, at }: { k: Key; at: string }) {
  const [share, { isLoading }] = useShareKeyMutation();
  const [take] = useTakeKeyMutation();
  const [name, setName] = useState("");
  if (k.state === "OVER") return null;
  return (
    <section>
      <h2 className="text-xl">Keys for your friends</h2>
      <p className="mt-1 text-soft">Each one gets their own link. It ends with the trip, and you can take it back at any time.</p>
      {k.shares.length > 0 && (
        <ul className="mt-4 divide-y border-y">
          {k.shares.map((s) => (
            <li key={s.token} className="flex items-center gap-2 py-2">
              <DoorOpen className="mr-1 size-5 text-zellige-ink" aria-hidden />
              <span className="flex-1 font-medium">{s.name}</span>
              <Button variant="secondary" size="sm" onClick={() => copy(`${location.origin}/keys/${s.token}`, `The key for ${s.name} is copied`)}>
                <Link2 /> Copy the link
              </Button>
              <Button variant="ghost" size="icon-sm" aria-label={`Take the key of ${s.name} back`} onClick={() => act(take({ at, token: s.token }), `The key of ${s.name} does not work any more`)}>
                <X />
              </Button>
            </li>
          ))}
        </ul>
      )}
      <form
        className="mt-4 flex max-w-sm gap-2"
        onSubmit={async (e) => {
          e.preventDefault();
          if (name.trim() && (await act(share({ at, name: name.trim() }), `A key for ${name.trim()} is ready`))) setName("");
        }}
      >
        <Input value={name} onChange={(e) => setName(e.target.value)} maxLength={40} aria-label="Name of your friend" placeholder="Name of your friend" />
        <Button type="submit" className="h-11" disabled={!name.trim() || isLoading}>
          Make a key
        </Button>
      </form>
    </section>
  );
}

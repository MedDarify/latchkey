"use client";

import { Link2, Plus, Trash2 } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { cn } from "cn";
import { HomeCard } from "@/components/home-card";
import { Face, Photo } from "@/components/photo";
import { Empty } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Ghost, Need } from "@/features/need";
import { act } from "@/lib/act";
import { firstName, plural } from "@/lib/format";
import { useMe } from "@/lib/me";
import { messageOf } from "@/lib/problem";
import type { List, ListHome, Voter } from "@/lib/types";
import { useAddListMutation, useDropListMutation, useInviteQuery, useJoinListMutation, useKeepMutation, useListQuery, useListsQuery, useVoteMutation } from "@/store/api";

export function ListsPage() {
  return (
    <Need title="Your lists are here" why="Sign in to save homes, and to choose one together with your friends.">
      {() => <Lists />}
    </Need>
  );
}

const Faces = ({ people }: { people: Voter[] }) => (
  <span className="flex -space-x-2">
    {people.slice(0, 5).map((p) => (
      <Face key={p.id} name={p.name} photo={p.photo} className="size-8 border-2 border-page" />
    ))}
  </span>
);

function Lists() {
  const { data } = useListsQuery();
  const [add, { isLoading }] = useAddListMutation();
  const [name, setName] = useState("");
  return (
    <div className="wrap pt-10">
      <div className="flex flex-wrap items-end justify-between gap-5">
        <div>
          <h1 className="text-[2rem]">Your lists</h1>
          <p className="mt-1.5 text-soft">Send a list to your friends, and everybody votes for the home they like.</p>
        </div>
        <form
          className="flex gap-2 max-sm:w-full"
          onSubmit={async (e) => {
            e.preventDefault();
            if (name.trim() && (await act(add({ name: name.trim(), homeId: "" }), "The list is ready"))) setName("");
          }}
        >
          <Input value={name} onChange={(e) => setName(e.target.value)} maxLength={60} aria-label="Name of a new list" placeholder="New list" className="sm:w-60" />
          <Button type="submit" className="h-11" disabled={!name.trim() || isLoading}>
            <Plus /> Add
          </Button>
        </form>
      </div>
      {data && !data.length && (
        <Empty title="No lists yet" action={<Button nativeButton={false} render={<Link href="/search" />}>Look at homes</Button>}>
          Press the heart on a home and it is saved here.
        </Empty>
      )}
      <ul className="mt-9 grid gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
        {!data && [0, 1, 2].map((i) => <Skeleton key={i} className="aspect-[1.5] rounded-2xl" />)}
        {data?.map((l) => (
          <li key={l.id}>
            <Link href={`/lists/${l.id}`} className="group ring-focus block rounded-2xl">
              <span className="grid aspect-[1.5] grid-cols-[2fr_1fr] grid-rows-2 gap-1.5 overflow-hidden rounded-2xl bg-panel">
                {[0, 1, 2].map((i) => (
                  <span key={i} className={cn("relative bg-well", i === 0 && "row-span-2")}>
                    {l.homes[i] && <Photo src={l.homes[i].photos[0]?.url ?? ""} alt="" sizes="(min-width: 1024px) 25vw, 60vw" />}
                  </span>
                ))}
              </span>
              <span className="mt-3.5 flex items-center justify-between gap-4">
                <span className="leading-snug">
                  <span className="block text-lg font-medium group-hover:underline group-hover:underline-offset-4">{l.name}</span>
                  <span className="text-sm text-soft">{plural(l.homes.length, "home")}</span>
                </span>
                {l.people.length > 1 && <Faces people={l.people} />}
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}

export function ListPage({ id }: { id: string }) {
  return (
    <Need title="Sign in to open this list" why="Lists belong to the people who are on them.">
      {(me) => <OneList id={id} me={me.id} />}
    </Need>
  );
}

const score = (h: ListHome) => h.yes.length - h.no.length;

function OneList({ id, me }: { id: string; me: string }) {
  const { data: l, error } = useListQuery(id);
  const [vote] = useVoteMutation();
  const [keep] = useKeepMutation();
  const [drop] = useDropListMutation();
  const router = useRouter();
  if (error)
    return (
      <div className="wrap">
        <Empty title="This list did not open" action={<Button nativeButton={false} render={<Link href="/lists" />}>All lists</Button>}>
          {messageOf(error)}
        </Empty>
      </div>
    );
  if (!l) return <Ghost />;
  const name = (x: string) => (x === me ? "You" : firstName(l.people.find((p) => p.id === x)?.name ?? "Somebody"));
  const best = Math.max(0, ...l.homes.map(score));
  const homes = l.homes.toSorted((a, b) => score(b) - score(a) || b.yes.length - a.yes.length);
  return (
    <div className="wrap pt-10">
      <div className="flex flex-wrap items-end justify-between gap-5">
        <div>
          <h1 className="text-[2rem]">{l.name}</h1>
          <div className="mt-2 flex items-center gap-3 text-soft">
            <Faces people={l.people} />
            {l.people.length > 1 ? l.people.map((p) => name(p.id)).join(", ") : "Only you so far"}
          </div>
        </div>
        <div className="flex gap-2">
          <Button
            size="lg"
            onClick={async () => {
              await navigator.clipboard.writeText(`${location.origin}/invites/${l.token}`);
              toast.success("Link copied. Whoever opens it can vote");
            }}
          >
            <Link2 /> Invite friends
          </Button>
          {l.mine && (
            <Button size="icon-lg" variant="ghost" aria-label="Delete this list" onClick={async () => confirm(`Delete the list ${l.name}?`) && (await act(drop(id), "The list is deleted")) && router.push("/lists")}>
              <Trash2 />
            </Button>
          )}
        </div>
      </div>
      {!homes.length && (
        <Empty title="Nothing on it yet" action={<Button nativeButton={false} render={<Link href="/search" />}>Look at homes</Button>}>
          Press the heart on a home to put it here.
        </Empty>
      )}
      <div className="mt-9 grid gap-x-6 gap-y-10 sm:grid-cols-2 lg:grid-cols-3">
        {homes.map((h) => {
          const mine = h.yes.includes(me) ? true : h.no.includes(me) ? false : null;
          return (
            <HomeCard key={h.id} home={h}>
              {score(h) === best && best > 0 && l.people.length > 1 && <p className="mt-2 text-sm font-medium text-zellige-ink">The favourite so far</p>}
              <div className="mt-3 flex items-center gap-2" role="group" aria-label={`Your vote for ${h.title}`}>
                {([[true, "Yes", h.yes], [false, "Rather not", h.no]] as const).map(([v, label, who]) => (
                  <button key={label} type="button" aria-pressed={mine === v} title={who.map(name).join(", ")} onClick={() => act(vote({ id, homeId: h.id, yes: mine === v ? null : v, me }))} className={cn("ring-focus figure flex h-10 flex-1 items-center justify-center gap-2 rounded-full border text-sm transition-colors", mine === v ? (v ? "border-zellige bg-zellige text-zellige-on" : "border-ink bg-ink text-page") : "border-ink/20 hover:border-ink/60")}>
                    {label} {who.length > 0 && <span className="opacity-75">{who.length}</span>}
                  </button>
                ))}
              </div>
              <div className="mt-2 flex items-center justify-between text-[0.8125rem] text-soft">
                <span className="truncate">{h.yes.length ? `Yes from ${h.yes.map(name).join(", ")}` : "No yes so far"}</span>
                <button type="button" className="ring-focus shrink-0 rounded-sm underline underline-offset-4 hover:text-ink" onClick={() => act(keep({ id, homeId: h.id, on: false }), "Taken off the list")}>
                  Take off
                </button>
              </div>
            </HomeCard>
          );
        })}
      </div>
    </div>
  );
}

/** What a friend sees who opens the link of a list. */
export function InvitePage({ token }: { token: string }) {
  const { data: l, error } = useInviteQuery(token);
  const { data: me } = useMe();
  const [join, { isLoading }] = useJoinListMutation();
  const router = useRouter();
  if (error)
    return (
      <div className="wrap">
        <Empty title="This invitation does not work">Ask your friend for a new link.</Empty>
      </div>
    );
  if (!l) return <Ghost />;
  const go = async () => {
    if (!me) return router.push(`/login?next=${encodeURIComponent(`/invites/${token}`)}`);
    const r = await join(token);
    if (r.data) router.replace(`/lists/${r.data.id}`);
    else toast.error(messageOf(r.error));
  };
  return <Invitation l={l} go={go} busy={isLoading} signed={!!me} />;
}

const Invitation = ({ l, go, busy, signed }: { l: List; go: () => void; busy: boolean; signed: boolean }) => (
  <div className="wrap max-w-5xl pt-12">
    <Faces people={l.people} />
    <h1 className="mt-5 max-w-[22ch] text-[clamp(1.8rem,4vw,2.6rem)]">Help to choose a home for {l.name}</h1>
    <p className="mt-3 text-soft">
      {l.people.map((p) => firstName(p.name)).join(" and ")} saved {plural(l.homes.length, "home")}. Say which one you like.
    </p>
    <Button size="lg" className="mt-6" disabled={busy} onClick={go}>
      {signed ? "Open the list and vote" : "Sign in and vote"}
    </Button>
    <ul className="mt-10 grid grid-cols-2 gap-4 sm:grid-cols-4">
      {l.homes.slice(0, 4).map((h) => (
        <li key={h.id}>
          <span className="relative block aspect-[4/5] overflow-hidden rounded-xl">
            <Photo src={h.photos[0]?.url ?? ""} alt={h.photos[0]?.alt} sizes="(min-width: 640px) 22vw, 45vw" />
          </span>
          <span className="mt-2 block text-sm font-medium">{h.title}</span>
          <span className="text-sm text-soft">{h.place}</span>
        </li>
      ))}
    </ul>
  </div>
);

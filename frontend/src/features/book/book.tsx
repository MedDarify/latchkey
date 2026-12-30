"use client";

import { Plus, Users, Wallet, X } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { cn } from "cn";
import { Photo } from "@/components/photo";
import { Empty, Stars } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Ghost, Need } from "@/features/need";
import { Breakdown } from "@/features/stay/box";
import { long, nights, short } from "@/lib/day";
import { read, write } from "@/lib/filter";
import { exact, firstName, plural } from "@/lib/format";
import { messageOf } from "@/lib/problem";
import { useBookMutation, useHomeQuery, useOfferQuery } from "@/store/api";

export function BookPage({ id }: { id: string }) {
  return (
    <Need title="Sign in to reserve" why="Then the trip, the bill and the key are in one place.">
      {() => <Book id={id} />}
    </Need>
  );
}

function Book({ id }: { id: string }) {
  const f = read(useSearchParams());
  const stay = { from: f.from ?? "", to: f.to ?? "", guests: f.guests ?? 2 };
  const router = useRouter();
  const { data: home, error } = useHomeQuery(id);
  const { data: offer, error: no } = useOfferQuery({ id, ...stay }, { skip: !stay.from || !stay.to });
  const [book, booking] = useBookMutation();
  const [split, setSplit] = useState(false);
  const [friends, setFriends] = useState([""]);
  const [note, setNote] = useState("");
  const back = `/stays/${id}${write(stay)}`;

  if (error || no || !stay.from || !stay.to)
    return (
      <div className="wrap">
        <Empty title="These dates do not work" action={<Button nativeButton={false} render={<Link href={back} />}>Choose other dates</Button>}>
          {error || no ? messageOf(error ?? no) : "Choose the days first."}
        </Empty>
      </div>
    );
  if (!home || !offer) return <Ghost />;

  const names = split ? friends.map((n) => n.trim()).filter(Boolean) : [];
  const most = Math.max(1, stay.guests - 1);
  const part = Math.floor(offer.price.total / (names.length + 1));
  const go = async () => {
    const r = await book({ homeId: id, ...stay, friends: names, note });
    if (r.data) router.replace(`/trips/${r.data.id}`);
  };

  return (
    <div className="wrap grid gap-x-20 gap-y-10 pt-8 lg:grid-cols-[minmax(0,1fr)_25rem]">
      <div>
        <h1 className="text-[clamp(1.6rem,3vw,2.15rem)]">{home.ask ? `Ask ${firstName(home.host.name)} for these nights` : "Reserve your nights"}</h1>
        <p className="mt-2 text-soft">
          {long(stay.from)} to {long(stay.to)}, {plural(stay.guests, "guest")}.{" "}
          <Link href={back} className="ring-focus rounded-sm underline underline-offset-4">
            Change
          </Link>
        </p>

        <h2 className="mt-9 text-lg">Who pays?</h2>
        <div className="mt-4 grid gap-3 sm:grid-cols-2" role="group" aria-label="Who pays">
          {([[false, Wallet, "I pay everything", "One card, done in a minute. The home is held for 30 minutes."], [true, Users, "We split it", "Everybody gets a link for their part. The home is held for 24 hours."]] as const).map(([v, Icon, name, line]) => (
            <button key={name} type="button" aria-pressed={split === v} disabled={v && stay.guests < 2} onClick={() => setSplit(v)} className={cn("ring-focus rounded-2xl border p-5 text-left transition-colors disabled:opacity-50", split === v ? "border-zellige bg-zellige-soft shadow-[inset_0_0_0_1px_var(--zellige)]" : "border-ink/20 hover:border-ink/60")}>
              <Icon className="size-5.5 text-zellige-ink" strokeWidth={1.8} />
              <span className="mt-3 block font-medium">{name}</span>
              <span className="mt-1 block text-sm text-soft">{line}</span>
            </button>
          ))}
        </div>
        {split && (
          <div className="mt-5 rounded-2xl bg-panel p-5">
            <p className="text-sm font-medium">Names of the others</p>
            <div className="mt-3 grid gap-2">
              {friends.map((n, i) => (
                <div key={i} className="flex gap-2">
                  <Input value={n} autoFocus={i > 0} maxLength={40} aria-label={`Friend ${i + 1}`} placeholder={["Adam", "Lina", "Yuki", "Tom"][i % 4]} className="bg-page" onChange={(e) => setFriends(friends.map((x, k) => (k === i ? e.target.value : x)))} />
                  {friends.length > 1 && (
                    <Button variant="ghost" size="icon" className="size-11" aria-label={`Take ${n || "this name"} off`} onClick={() => setFriends(friends.filter((_, k) => k !== i))}>
                      <X />
                    </Button>
                  )}
                </div>
              ))}
            </div>
            <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
              <Button variant="outline" size="sm" disabled={friends.length >= most} onClick={() => setFriends([...friends, ""])}>
                <Plus /> One more
              </Button>
              <p className="figure text-sm">
                {names.length ? (
                  <>
                    <strong>{exact(part)}</strong> <span className="text-soft">for each of {names.length + 1}. You can change the parts later.</span>
                  </>
                ) : (
                  <span className="text-soft">Write at least one name</span>
                )}
              </p>
            </div>
          </div>
        )}

        <h2 className="mt-9 text-lg">{home.ask ? `Tell ${firstName(home.host.name)} who is coming` : `A word for ${firstName(home.host.name)}`}</h2>
        <p className="mt-1 text-sm text-soft">{home.ask ? "Hosts say yes more often when they know a little about the trip." : "If you like. When do you arrive, and with whom?"}</p>
        <Textarea value={note} onChange={(e) => setNote(e.target.value)} maxLength={500} rows={3} aria-label="Message to the host" className="mt-3" placeholder="We come by train from Rabat and will be there at six." />

        <h2 className="mt-9 text-lg">If your plans change</h2>
        <p className="mt-1 text-soft">
          {offer.refunds}
          {offer.until && ` That is until ${short(offer.until)}.`}
        </p>

        {booking.error && <p className="mt-6 text-bad" role="alert">{messageOf(booking.error)}</p>}
        <Button size="lg" className="mt-8 w-full sm:w-auto" disabled={booking.isLoading || (split && !names.length)} onClick={go}>
          {home.ask ? "Send the question" : split ? "Hold it and make the links" : "Go to payment"}
        </Button>
      </div>
      <aside className="box h-fit p-5 max-lg:order-first lg:sticky lg:top-24">
        <div className="flex gap-4 border-b pb-5">
          <span className="relative h-24 w-22 shrink-0 overflow-hidden rounded-xl">
            <Photo src={home.photos[0]?.url ?? ""} alt="" sizes="100px" />
          </span>
          <div className="leading-snug">
            <p className="font-medium">{home.title}</p>
            <p className="text-sm text-soft">
              {home.area}, {home.place}
            </p>
            <Stars rating={home.rating} reviews={home.reviews} className="mt-1 text-sm" />
            <p className="mt-1 text-sm text-soft">{plural(nights(stay.from, stay.to), "night")}</p>
          </div>
        </div>
        <div className="pt-5">
          <Breakdown offer={offer} />
        </div>
      </aside>
    </div>
  );
}

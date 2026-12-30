"use client";

import { Share, Undo2 } from "lucide-react";
import dynamic from "next/dynamic";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useMemo, useState } from "react";
import { toast } from "sonner";
import { Calendar } from "@/components/calendar";
import { HomeCard } from "@/components/home-card";
import { Empty, Stars } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Skeleton } from "@/components/ui/skeleton";
import { BookingBox, type Stay, useNights } from "@/features/stay/box";
import { FactsPanel } from "@/features/stay/facts";
import { Gallery } from "@/features/stay/gallery";
import { Reviews } from "@/features/stay/reviews";
import { AskHome } from "@/features/stay/talk";
import { Save } from "@/features/save";
import { nights, span } from "@/lib/day";
import { read, write } from "@/lib/filter";
import { mad, plural } from "@/lib/format";
import { useMedia } from "@/lib/hooks";
import { kinds, perks } from "@/lib/names";
import { messageOf, statusOf } from "@/lib/problem";
import type { HomePage } from "@/lib/types";
import { useHomeQuery, useOfferQuery } from "@/store/api";

const Map = dynamic(() => import("@/components/map").then((m) => m.Map), { ssr: false });

export function StayPage({ id, first }: { id: string; first: HomePage | null }) {
  const { data, error } = useHomeQuery(id);
  const home = data ?? first;
  if (home) return <Page home={home} />;
  if (error)
    return (
      <div className="wrap">
        <Empty title={statusOf(error) === 404 ? "This home is not here" : "The home did not load"} action={<Button nativeButton={false} render={<Link href="/search" />}>Look at all homes</Button>}>
          {statusOf(error) === 404 ? "The host may have taken it down." : messageOf(error)}
        </Empty>
      </div>
    );
  return (
    <div className="wrap pt-8">
      <Skeleton className="h-9 w-80 rounded-lg" />
      <Skeleton className="mt-6 h-[29rem] rounded-xl" />
    </div>
  );
}

function Page({ home }: { home: HomePage }) {
  const params = useSearchParams();
  const router = useRouter();
  const f = read(params);
  const stay: Stay = { from: f.from ?? "", to: f.to ?? "", guests: Math.min(home.guests, f.guests ?? 2) };
  const set = (s: Stay) => router.replace(`/stays/${home.id}${write(s)}`, { scroll: false });
  const night = useNights(home.id);
  const wide = useMedia("(min-width: 1024px)");
  const two = useMedia("(min-width: 640px)");
  const [sheet, setSheet] = useState(false);
  const ready = !!(stay.from && stay.to);
  const { currentData: offer } = useOfferQuery({ id: home.id, ...stay }, { skip: !ready });
  const pins = useMemo(() => [{ id: home.id, lat: home.lat, lng: home.lng, text: home.area, name: home.title }], [home.id, home.lat, home.lng, home.area, home.title]);

  const share = async () => {
    const link = { title: home.title, url: `${location.origin}/stays/${home.id}${write(stay)}` };
    if (navigator.share && matchMedia("(pointer: coarse)").matches) return void navigator.share(link).catch(() => {});
    await navigator.clipboard.writeText(link.url);
    toast.success("Link copied");
  };

  return (
    <>
      <div className="wrap flex flex-wrap items-end justify-between gap-x-8 gap-y-3 pt-5 pb-5 sm:pt-7">
        <div>
          <h1 className="text-[clamp(1.6rem,3vw,2.15rem)]">{home.title}</h1>
          <p className="mt-1.5 flex flex-wrap items-center gap-x-4 gap-y-1">
            <Stars rating={home.rating} reviews={home.reviews} />
            <Link href={`/search?place=${home.place}`} className="ring-focus rounded-sm text-soft underline-offset-4 hover:underline">
              {kinds[home.kind]?.one} in {home.area}, {home.place}
            </Link>
            {home.loved && <span className="rounded-full bg-zellige-soft px-3 py-0.5 text-sm font-medium text-zellige-ink">Guests love it</span>}
          </p>
        </div>
        <div className="flex items-center gap-1">
          <Button variant="ghost" onClick={share}>
            <Share /> Share
          </Button>
          <Save homeId={home.id} title={home.title} />
        </div>
      </div>

      <Gallery photos={home.photos} />

      <div className="wrap mt-9 grid gap-x-16 lg:grid-cols-[minmax(0,1fr)_24.5rem]">
        <div className="min-w-0 space-y-12">
          <section>
            <p className="text-lg font-medium">
              {plural(home.guests, "guest")}, {plural(home.bedrooms, "bedroom")}, {plural(home.beds, "bed")}, {plural(home.baths, "bathroom")}
            </p>
            {home.about.split("\n\n").map((p) => (
              <p key={p} className="mt-4 max-w-[68ch] text-[1.02rem]">
                {p}
              </p>
            ))}
          </section>
          <FactsPanel facts={home.facts} />
          <section>
            <h2 className="text-xl">What the home has</h2>
            <ul className="mt-5 grid grid-cols-2 gap-x-8 gap-y-4 sm:grid-cols-3">
              {home.perks.map((p) => {
                const { name, icon: Icon } = perks[p] ?? {};
                return (
                  Icon && (
                    <li key={p} className="flex items-center gap-3.5">
                      <Icon className="size-5.5 text-zellige-ink" strokeWidth={1.7} aria-hidden /> {name}
                    </li>
                  )
                );
              })}
            </ul>
          </section>
          <section>
            <div className="flex flex-wrap items-baseline justify-between gap-3">
              <h2 className="text-xl">{ready ? `${plural(nights(stay.from, stay.to), "night")}, ${span(stay.from, stay.to)}` : "When do you want to come?"}</h2>
              {ready && (
                <Button variant="link" onClick={() => set({ ...stay, from: "", to: "" })}>
                  Clear dates
                </Button>
              )}
            </div>
            <Calendar className="mt-4 max-w-3xl" value={stay} months={two ? 2 : 1} taken={night.taken} price={night.price} minNights={night.min} onChange={(r) => set({ ...stay, ...r })} />
            <p className="mt-3 text-sm text-soft">The price of each night in MAD. Nights with a line through them are taken.</p>
          </section>
          <AskHome home={home} />
        </div>
        {wide && (
          <aside>
            <div className="box sticky top-24 max-h-[calc(100dvh-7rem)] overflow-y-auto p-6 shadow-lift">
              <BookingBox home={home} stay={stay} set={set} />
            </div>
          </aside>
        )}
      </div>

      <div className="wrap mt-14 space-y-14 border-t pt-12">
        <Reviews id={home.id} rating={home.rating} count={home.reviews} />
        <section>
          <h2 className="text-xl">
            {home.area}, {home.place}
          </h2>
          <p className="mt-1 text-soft">You see the exact address with your key, when the trip is booked.</p>
          <div className="mt-5 h-104 overflow-hidden rounded-2xl">
            <Map pins={pins} frame={home.id} name={`Map of ${home.area}`} />
          </div>
        </section>
        <section className="flex gap-5">
          <Undo2 className="mt-1 size-6 shrink-0 text-zellige-ink" aria-hidden />
          <div>
            <h2 className="text-xl">If your plans change</h2>
            <p className="mt-2 max-w-[62ch] text-soft">{offer?.refunds ?? { FLEXIBLE: "You get everything back until one day before you arrive.", MEDIUM: "You get everything back until five days before you arrive, and half after that.", FIRM: "You get everything back until fourteen days before you arrive, and half until seven days before." }[home.policy]}</p>
          </div>
        </section>
        {home.similar.length > 0 && (
          <section>
            <h2 className="text-xl">More homes like this one</h2>
            <div className="mt-5 grid gap-x-5 gap-y-9 sm:grid-cols-2 lg:grid-cols-4">
              {home.similar.slice(0, 4).map((h) => (
                <HomeCard key={h.id} home={h} filter={stay} sizes="(min-width: 1024px) 24vw, 45vw" />
              ))}
            </div>
          </section>
        )}
      </div>

      {!wide && (
        <div className="fixed inset-x-0 bottom-0 z-30 flex items-center justify-between gap-4 border-t bg-page px-5 py-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
          <span className="figure leading-tight">
            <span className="block font-semibold">{mad(offer ? offer.price.total : home.price.base)}</span>
            <span className="text-sm text-soft">{offer ? `${plural(nights(stay.from, stay.to), "night")}, ${span(stay.from, stay.to)}` : "a night"}</span>
          </span>
          <Button size="lg" onClick={() => setSheet(true)}>
            {!ready ? "Choose dates" : offer && !offer.free ? "Stand in line" : home.ask ? "Ask the host" : "Reserve"}
          </Button>
          <Sheet open={sheet} onOpenChange={setSheet}>
            <SheetContent side="bottom" className="max-h-[92dvh] gap-0 overflow-y-auto rounded-t-3xl p-6">
              <SheetHeader className="p-0 pb-5">
                <SheetTitle className="text-lg">{home.title}</SheetTitle>
                <SheetDescription className="sr-only">Dates, guests and the whole price</SheetDescription>
              </SheetHeader>
              <BookingBox home={home} stay={stay} set={set} />
            </SheetContent>
          </Sheet>
        </div>
      )}
    </>
  );
}

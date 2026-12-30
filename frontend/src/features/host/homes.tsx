"use client";

import { ImagePlus, Plus, X } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { cn } from "cn";
import { Photo } from "@/components/photo";
import { Counter } from "@/components/search-bar";
import { Empty, Field, Stars, Tag } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { HostPart } from "@/features/host/host";
import { act } from "@/lib/act";
import { mad, plural } from "@/lib/format";
import { kinds, noise, perks, speed, stairs, towns } from "@/lib/names";
import { errorOf, messageOf, otherError } from "@/lib/problem";
import type { Guide, Home, Photo as P, Policy } from "@/lib/types";
import { type Draft, useAddPhotoMutation, useGuideQuery, useMyHomesQuery, useSaveHomeMutation, useSetGuideMutation } from "@/store/api";

export function HostHomes() {
  return <HostPart>{() => <Homes />}</HostPart>;
}

function Homes() {
  const { data } = useMyHomesQuery();
  return (
    <>
      <div className="flex items-end justify-between gap-4">
        <h1 className="text-[1.8rem]">Your homes</h1>
        <Button size="lg" nativeButton={false} render={<Link href="/host/homes/new" />}>
          <Plus /> Add a home
        </Button>
      </div>
      {data && !data.length && <Empty title="No home yet">Add the first one. It takes about ten minutes.</Empty>}
      <ul className="mt-7 grid gap-x-6 gap-y-9 sm:grid-cols-2 lg:grid-cols-3">
        {!data && [0, 1, 2].map((i) => <Skeleton key={i} className="aspect-[1.4] rounded-2xl" />)}
        {data?.map((h) => (
          <li key={h.id}>
            <Link href={`/host/homes/${h.id}`} className="group ring-focus block rounded-2xl">
              <span className="relative block aspect-[1.4] overflow-hidden rounded-2xl bg-panel">
                <Photo src={h.photos[0]?.url ?? ""} alt="" sizes="(min-width: 1024px) 30vw, 90vw" />
                <Tag tone={h.live ? "good" : "wait"} className="absolute top-3 left-3">
                  {h.live ? "Online" : "Not online"}
                </Tag>
              </span>
              <span className="mt-3 flex items-baseline justify-between gap-3">
                <span className="truncate font-medium group-hover:underline group-hover:underline-offset-4">{h.title}</span>
                <Stars rating={h.rating} reviews={h.reviews} className="text-sm" />
              </span>
              <span className="figure block text-sm text-soft">
                {h.place}, {mad(h.price.base)} a night, {plural(h.price.minNights, "night")} or more
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </>
  );
}

const empty: Draft = { id: "", title: "", kind: "RIAD", place: "Marrakech", area: "", lat: 0, lng: 0, guests: 2, bedrooms: 1, beds: 1, baths: 1, about: "", photos: [], perks: [], facts: { wifi: 0, noise: 28, steps: 0, desk: false, walks: [], checked: 0, wrong: 0 }, base: 0, weekend: 0, cleaning: 0, min: 1, policy: "MEDIUM", ask: false, live: false };
const draftOf = (h: Home): Draft => ({ ...empty, ...h, base: h.price.base, weekend: h.price.weekend, cleaning: h.price.cleaning, min: h.price.minNights });

export function EditHome({ id }: { id?: string }) {
  return (
    <HostPart>
      {() => (id ? <Load id={id} /> : <Editor key="new" first={empty} />)}
    </HostPart>
  );
}
function Load({ id }: { id: string }) {
  const { data } = useMyHomesQuery();
  const h = data?.find((x) => x.id === id);
  if (!data) return <Skeleton className="h-96 rounded-2xl" />;
  if (!h) return <Empty title="This is not one of your homes" />;
  return <Editor key={h.id} first={draftOf(h)} />;
}

const Part = ({ title, line, children }: { title: string; line?: string; children: React.ReactNode }) => (
  <section className="grid gap-x-12 gap-y-5 border-t py-9 lg:grid-cols-[15rem_minmax(0,1fr)]">
    <div>
      <h2 className="text-lg">{title}</h2>
      {line && <p className="mt-1 text-sm text-soft">{line}</p>}
    </div>
    <div className="grid max-w-2xl gap-5">{children}</div>
  </section>
);

const Pick = <V extends string>({ options, value, onChange, label }: { options: [V, string][]; value: V; onChange: (v: V) => void; label: string }) => (
  <div className="flex flex-wrap gap-2" role="group" aria-label={label}>
    {options.map(([v, name]) => (
      <button key={v} type="button" aria-pressed={value === v} onClick={() => onChange(v)} className="ring-focus h-10 rounded-full border border-ink/20 px-4 text-sm hover:border-ink/60 aria-pressed:border-zellige aria-pressed:bg-zellige-soft aria-pressed:font-medium aria-pressed:text-zellige-ink">
        {name}
      </button>
    ))}
  </div>
);

/** Whole dirhams in the box, centimes in the API. */
const Money = ({ value, onChange, ...p }: { value: number; onChange: (n: number) => void } & Omit<React.ComponentProps<"input">, "value" | "onChange">) => (
  <span className="relative block">
    <Input {...p} inputMode="numeric" value={value ? String(value / 100) : ""} onChange={(e) => onChange((Number(e.target.value.replace(/\D/g, "")) || 0) * 100)} className="figure pr-14" />
    <span className="pointer-events-none absolute top-1/2 right-3.5 -translate-y-1/2 text-sm text-soft">MAD</span>
  </span>
);

/** Makes a photo small enough to send: 1600 pixels on the long side. */
async function shrink(file: File): Promise<string> {
  const img = await createImageBitmap(file);
  const k = Math.min(1, 1600 / Math.max(img.width, img.height));
  const c = document.createElement("canvas");
  c.width = Math.round(img.width * k);
  c.height = Math.round(img.height * k);
  c.getContext("2d")!.drawImage(img, 0, 0, c.width, c.height);
  img.close();
  return c.toDataURL("image/jpeg", 0.82).split(",")[1]!;
}

function Editor({ first }: { first: Draft }) {
  const [d, set] = useState(first);
  const [save, { error, isLoading }] = useSaveHomeMutation();
  const [add, adding] = useAddPhotoMutation();
  const router = useRouter();
  const put = (x: Partial<Draft>) => set({ ...d, ...x });
  const fact = (x: Partial<Draft["facts"]>) => put({ facts: { ...d.facts, ...x } });
  const number = (k: "wifi" | "noise" | "steps") => (e: React.ChangeEvent<HTMLInputElement>) => fact({ [k]: Number(e.target.value.replace(/\D/g, "")) || 0 });
  const walks = [...d.facts.walks, { to: "", minutes: 0 }].slice(0, 5);

  const photos = async (files: FileList | null) => {
    const made: P[] = [];
    for (const f of [...(files ?? [])].slice(0, 12 - d.photos.length)) {
      try {
        made.push({ ...(await add({ data: await shrink(f) }).unwrap()), alt: "" });
      } catch (e) {
        toast.error(e instanceof Error ? `${f.name} is not a photo we can read` : messageOf(e));
      }
    }
    set((now) => ({ ...now, photos: [...now.photos, ...made] }));
  };
  const go = async () => {
    const r = await save({ ...d, facts: { ...d.facts, walks: d.facts.walks.filter((w) => w.to.trim()) }, weekend: d.weekend || d.base });
    if (!r.data) return void toast.error(messageOf(r.error));
    toast.success(r.data.live ? "Saved and online" : "Saved");
    if (!d.id) router.replace(`/host/homes/${r.data.id}`);
  };
  const fields = ["title", "kind", "place", "area", "guests", "beds", "about", "photos", "perks", "facts", "base", "cleaning", "min", "policy", "live"];

  return (
    <div className="pb-24">
      <h1 className="text-[1.8rem]">{d.id ? first.title : "Add your home"}</h1>
      <div className="mt-7">
        <Part title="The home" line="What people read first">
          <Field label="Title" error={errorOf(error, "title")} hint="What will guests remember? The door, a tree, the view.">
            <Input value={d.title} onChange={(e) => put({ title: e.target.value })} maxLength={70} placeholder="House with the green windows" />
          </Field>
          <Pick label="Kind of home" value={d.kind} onChange={(kind) => put({ kind })} options={Object.entries(kinds).map(([k, v]) => [k, v.one])} />
          <div>
            <p className="mb-2 text-sm font-medium">Town</p>
            <Pick label="Town" value={d.place} onChange={(place) => put({ place, lat: 0, lng: 0 })} options={towns.map((t) => [t, t])} />
          </div>
          <Field label="Part of the town" error={errorOf(error, "area")}>
            <Input value={d.area} onChange={(e) => put({ area: e.target.value })} maxLength={60} placeholder="Mouassine" />
          </Field>
          <Field label="About the home" error={errorOf(error, "about")} hint="Write as you would tell a friend. An empty line starts a new part.">
            <Textarea value={d.about} onChange={(e) => put({ about: e.target.value })} rows={7} maxLength={3000} />
          </Field>
        </Part>
        <Part title="Size">
          {([["guests", "Guests", 1, 16], ["bedrooms", "Bedrooms", 0, 12], ["beds", "Beds", 1, 20], ["baths", "Bathrooms", 0, 12]] as const).map(([k, name, min, max]) => (
            <div key={k} className="flex items-center justify-between">
              <span>{name}</span>
              <Counter label={name} value={d[k]} min={min} max={max} onChange={(n) => put({ [k]: n })} />
            </div>
          ))}
          {errorOf(error, "guests", "beds") && <p role="alert" className="text-sm text-bad">{errorOf(error, "guests", "beds")}</p>}
        </Part>
        <Part title="Photos" line="The first one is the cover. Say in a few words what is on each photo, for people who do not see it.">
          <ul className="grid gap-4 sm:grid-cols-2">
            {d.photos.map((p, i) => (
              <li key={p.url}>
                <span className="relative block aspect-[1.4] overflow-hidden rounded-xl bg-panel">
                  <Photo src={p.url} alt="" sizes="320px" />
                  <Button variant="light" size="icon-sm" className="absolute top-2 right-2" aria-label={`Take photo ${i + 1} off`} onClick={() => put({ photos: d.photos.filter((x) => x !== p) })}>
                    <X />
                  </Button>
                  {i > 0 && (
                    <Button variant="light" size="xs" className="absolute bottom-2 left-2" onClick={() => put({ photos: [p, ...d.photos.filter((x) => x !== p)] })}>
                      Make it the cover
                    </Button>
                  )}
                </span>
                <Input value={p.alt} aria-label={`What is on photo ${i + 1}`} placeholder="Courtyard with an orange tree" maxLength={120} className="mt-2 h-10" onChange={(e) => put({ photos: d.photos.map((x) => (x === p ? { ...x, alt: e.target.value } : x)) })} />
              </li>
            ))}
            {d.photos.length < 12 && (
              <li>
                <label className={cn("grid aspect-[1.4] cursor-pointer place-content-center justify-items-center gap-2 rounded-xl border-2 border-dashed border-ink/20 text-soft hover:border-zellige hover:text-zellige-ink has-focus-visible:border-zellige", adding.isLoading && "animate-pulse")}>
                  <ImagePlus className="size-7" strokeWidth={1.6} />
                  {adding.isLoading ? "One moment" : "Add photos"}
                  <input type="file" accept="image/*" multiple className="sr-only" onChange={(e) => void photos(e.target.files).then(() => (e.target.value = ""))} />
                </label>
              </li>
            )}
          </ul>
          {errorOf(error, "photos") && <p role="alert" className="text-sm text-bad">{errorOf(error, "photos")}</p>}
        </Part>
        <Part title="Measured facts" line="Guests confirm them after their stay. Homes with right numbers are shown first.">
          <div className="grid gap-5 sm:grid-cols-3">
            <Field label="Noise at night, dB" hint={noise(d.facts.noise)}>
              <Input value={d.facts.noise || ""} onChange={number("noise")} inputMode="numeric" className="figure" />
            </Field>
            <Field label="Wifi, Mbps" hint={speed(d.facts.wifi)}>
              <Input value={d.facts.wifi || ""} onChange={number("wifi")} inputMode="numeric" placeholder="0" className="figure" />
            </Field>
            <Field label="Stairs" hint={stairs(d.facts.steps)}>
              <Input value={d.facts.steps || ""} onChange={number("steps")} inputMode="numeric" placeholder="0" className="figure" />
            </Field>
          </div>
          {errorOf(error, "facts") && <p role="alert" className="text-sm text-bad">{errorOf(error, "facts")}</p>}
          <label className="flex items-center justify-between gap-4">
            A desk with a real chair
            <Switch checked={d.facts.desk} onCheckedChange={(desk) => fact({ desk })} />
          </label>
          <div>
            <p className="mb-2 text-sm font-medium">On foot</p>
            <div className="grid gap-2">
              {walks.map((w, i) => (
                <div key={i} className="grid grid-cols-[1fr_7rem] gap-2">
                  <Input value={w.to} aria-label={`Place ${i + 1}`} placeholder={["Market", "Beach", "Bus stop", "Square", "Bakery"][i]} maxLength={60} onChange={(e) => fact({ walks: walks.map((x, k) => (k === i ? { ...x, to: e.target.value } : x)).filter((x) => x.to || x.minutes) })} />
                  <span className="relative">
                    <Input value={w.minutes || ""} aria-label={`Minutes to place ${i + 1}`} inputMode="numeric" className="figure pr-12" onChange={(e) => fact({ walks: walks.map((x, k) => (k === i ? { ...x, minutes: Number(e.target.value.replace(/\D/g, "")) || 0 } : x)).filter((x) => x.to || x.minutes) })} />
                    <span className="pointer-events-none absolute top-1/2 right-3.5 -translate-y-1/2 text-sm text-soft">min</span>
                  </span>
                </div>
              ))}
            </div>
          </div>
        </Part>
        <Part title="What it has">
          <div className="flex flex-wrap gap-2">
            {Object.entries(perks).map(([k, { name, icon: Icon }]) => {
              const has = d.perks.includes(k);
              return (
                <button key={k} type="button" aria-pressed={has} onClick={() => put({ perks: has ? d.perks.filter((p) => p !== k) : [...d.perks, k] })} className="ring-focus inline-flex h-10 items-center gap-2 rounded-full border border-ink/20 px-4 text-sm hover:border-ink/60 aria-pressed:border-zellige aria-pressed:bg-zellige-soft aria-pressed:font-medium aria-pressed:text-zellige-ink">
                  <Icon className="size-4" /> {name}
                </button>
              );
            })}
          </div>
        </Part>
        <Part title="Price and rules" line="Guests always see the whole price, with cleaning in it.">
          <div className="grid gap-5 sm:grid-cols-3">
            <Field label="A night" error={errorOf(error, "base")}>
              <Money value={d.base} onChange={(base) => put({ base })} />
            </Field>
            <Field label="Friday and Saturday" hint="Empty: the same">
              <Money value={d.weekend} onChange={(weekend) => put({ weekend })} />
            </Field>
            <Field label="Cleaning, once" error={errorOf(error, "cleaning")}>
              <Money value={d.cleaning} onChange={(cleaning) => put({ cleaning })} />
            </Field>
          </div>
          <div className="flex items-center justify-between">
            <span>Shortest stay, in nights</span>
            <Counter label="Shortest stay" value={d.min} max={30} onChange={(min) => put({ min })} />
          </div>
          <div>
            <p className="mb-2 text-sm font-medium">All money back until</p>
            <Pick<Policy> label="Refunds" value={d.policy} onChange={(policy) => put({ policy })} options={[["FLEXIBLE", "1 day before"], ["MEDIUM", "5 days before"], ["FIRM", "14 days before"]]} />
          </div>
          <label className="flex items-center justify-between gap-4">
            <span>
              I say yes to each guest myself
              <span className="block text-sm text-soft">Off: guests book at once</span>
            </span>
            <Switch checked={d.ask} onCheckedChange={(ask) => put({ ask })} />
          </label>
        </Part>
        {d.id && <GuidePart id={d.id} />}
      </div>
      <div className="fixed inset-x-0 bottom-0 z-20 border-t bg-page/95 backdrop-blur-md max-sm:bottom-16">
        <div className="wrap flex items-center justify-between gap-4 py-3">
          <label className="flex items-center gap-3">
            <Switch checked={d.live} onCheckedChange={(live) => put({ live })} />
            <span className="leading-tight">
              Online
              <span className="block text-xs text-soft max-sm:hidden">{d.live ? "Guests can find and book it" : "Only you see it"}</span>
            </span>
          </label>
          {otherError(error, fields) && <p className="text-sm text-bad max-sm:hidden">{otherError(error, fields)}</p>}
          <Button size="lg" disabled={isLoading || adding.isLoading} onClick={go}>
            {d.live && !first.live ? "Save and put online" : "Save"}
          </Button>
        </div>
      </div>
    </div>
  );
}

function GuidePart({ id }: { id: string }) {
  const { data } = useGuideQuery(id);
  return <Part title="The way to the door" line="Guests see it with their key, one day before they arrive.">{data ? <GuideForm id={id} first={data} /> : <Skeleton className="h-40 rounded-xl" />}</Part>;
}
function GuideForm({ id, first }: { id: string; first: Guide }) {
  const [g, set] = useState(first);
  const [save, { error, isLoading }] = useSetGuideMutation();
  const text = (k: "address" | "wifi" | "pass" | "phone") => ({ value: g[k], onChange: (e: React.ChangeEvent<HTMLInputElement>) => set({ ...g, [k]: e.target.value }) });
  return (
    <>
      <Field label="Address" error={errorOf(error, "address")}>
        <Input {...text("address")} maxLength={160} />
      </Field>
      <Field label="The way" hint="One step on each line" error={errorOf(error, "steps")}>
        <Textarea value={g.steps.join("\n")} onChange={(e) => set({ ...g, steps: e.target.value.split("\n") })} rows={5} />
      </Field>
      <div className="grid gap-5 sm:grid-cols-3">
        <Field label="Wifi name" error={errorOf(error, "wifi")}>
          <Input {...text("wifi")} maxLength={60} />
        </Field>
        <Field label="Wifi password" error={errorOf(error, "pass")}>
          <Input {...text("pass")} maxLength={60} />
        </Field>
        <Field label="Your phone" error={errorOf(error, "phone")}>
          <Input {...text("phone")} type="tel" maxLength={30} />
        </Field>
      </div>
      <Button variant="secondary" className="w-fit" disabled={isLoading} onClick={() => act(save({ id, ...g, steps: g.steps.map((s) => s.trim()).filter(Boolean) }), "The way is saved")}>
        Save the way
      </Button>
    </>
  );
}

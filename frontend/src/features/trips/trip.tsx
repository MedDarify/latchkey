"use client";

import { KeyRound, Link2, MessageCircle, SlidersHorizontal, Star } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import PeekRating from "@/components/bits/PeekRating";
import TearTicket from "@/components/bits/TearTicket";
import { Face, Photo } from "@/components/photo";
import { Empty, Tag } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Shares } from "@/features/book/pay";
import { Ghost, Need } from "@/features/need";
import { Breakdown } from "@/features/stay/box";
import { act } from "@/lib/act";
import { full, long, nights, span, today } from "@/lib/day";
import { exact, firstName, left, mad, moment, plural } from "@/lib/format";
import { useMedia, useNow } from "@/lib/hooks";
import { doorOf, states } from "@/lib/names";
import { messageOf, statusOf } from "@/lib/problem";
import type { Bill, TripPage as T } from "@/lib/types";
import { useAnswerMutation, useBillQuery, useCancelMutation, useDivideMutation, useReviewMutation, useTripQuery } from "@/store/api";

export function TripPage({ id }: { id: string }) {
  return (
    <Need title="Sign in to see this trip" why="Only the guest and the host can open it.">
      {() => <Trip id={id} />}
    </Need>
  );
}

function Trip({ id }: { id: string }) {
  const { data: t, error } = useTripQuery(id);
  const { data: bill } = useBillQuery(id, { skip: !t || t.state === "ASKED" || t.state === "DECLINED" });
  if (error)
    return (
      <div className="wrap">
        <Empty title={statusOf(error) === 404 ? "This trip is not here" : "The trip did not load"} action={<Button nativeButton={false} render={<Link href="/trips" />}>All your trips</Button>}>
          {messageOf(error)}
        </Empty>
      </div>
    );
  if (!t) return <Ghost />;
  const s = states[t.state];
  const other = t.mine ? t.host.name : t.guest;
  return (
    <div className="wrap grid gap-x-16 gap-y-10 pt-8 lg:grid-cols-[minmax(0,1fr)_23rem]">
      <div className="min-w-0 space-y-10">
        <header>
          <div className="flex flex-wrap items-center gap-3">
            <Tag tone={s.tone}>{s.name}</Tag>
            <span className="figure text-sm text-soft">Trip {t.code}</span>
          </div>
          <h1 className="mt-3 text-[clamp(1.7rem,3.4vw,2.4rem)]">{t.mine ? `${t.place}, ${span(t.from, t.to)}` : `${t.guest}, ${span(t.from, t.to)}`}</h1>
          <p className="mt-1.5 text-soft">
            <Link href={`/stays/${t.homeId}`} className="ring-focus rounded-sm text-ink underline underline-offset-4">
              {t.home}
            </Link>
            , {plural(nights(t.from, t.to), "night")} for {plural(t.guests, "guest")}
          </p>
        </header>

        {t.state === "ASKED" && (t.mine ? <Note title={`${firstName(t.host.name)} has your question`}>You get an answer within a day. Nothing is paid before a yes, and then the home is held for you for 24 hours.</Note> : <AnswerBox t={t} />)}
        {["DECLINED", "EXPIRED", "CANCELLED"].includes(t.state) && (
          <Note title={{ DECLINED: "The host cannot take you on these nights", EXPIRED: "The time to pay is over", CANCELLED: "This trip is cancelled" }[t.state as "DECLINED"]} action={t.mine && <Button nativeButton={false} render={<Link href={`/search?place=${t.place}&from=${t.from}&to=${t.to}&guests=${t.guests}`} />}>Other homes on these nights</Button>}>
            {t.why ? `${t.why} ` : ""}
            {t.refund > 0 ? `${mad(t.refund)} went back to the cards that paid.` : t.state === "CANCELLED" ? "" : "Nothing was charged."}
          </Note>
        )}
        {t.state === "HELD" && t.mine && (bill ? <PayPanel t={t} bill={bill} /> : <Note title="We are making the bill">It is here in a moment.</Note>)}
        {t.state === "CONFIRMED" && t.mine && <Ticket t={t} />}
        {t.state === "DONE" && t.mine && !t.reviewed && <Review t={t} />}

        {t.state !== "HELD" && bill && bill.shares.length > 1 && (
          <section>
            <h2 className="mb-4 text-lg">Who paid</h2>
            <Shares bill={bill} me={t.mine ? t.guest : undefined} />
          </section>
        )}

        <section>
          <h2 className="text-lg">What happened so far</h2>
          <ol className="mt-4 border-l pl-6">
            {t.steps.map((x, i) => (
              <li key={i} className="relative pb-4 last:pb-0">
                <span className="absolute top-2 -left-[1.79rem] size-2.5 rounded-full border-2 border-page bg-zellige ring-1 ring-zellige" />
                <span className="block leading-snug">{x.text}</span>
                <span className="figure text-sm text-soft">{moment(x.at)}</span>
              </li>
            ))}
          </ol>
        </section>
      </div>

      <aside className="space-y-5">
        <div className="box p-5">
          <div className="flex items-center gap-3.5">
            <Face name={other} photo={t.mine ? t.host.photo : ""} className="size-12" />
            <div className="leading-snug">
              <p className="font-medium">{other}</p>
              <p className="text-sm text-soft">{t.mine ? "Your host" : "Your guest"}</p>
            </div>
            <Button variant="secondary" size="icon" className="ml-auto" aria-label={`Write to ${other}`} nativeButton={false} render={<Link href={t.mine ? `/messages?home=${t.homeId}` : "/messages"} />}>
              <MessageCircle />
            </Button>
          </div>
        </div>
        <div className="box p-5">
          <h2 className="mb-4 text-lg">The bill</h2>
          <Breakdown offer={t} />
        </div>
        {(t.state === "CONFIRMED" || t.state === "HELD" || t.state === "ASKED") && t.from > today() && <CancelBox t={t} />}
      </aside>
    </div>
  );
}

const Note = ({ title, children, action }: { title: string; children: React.ReactNode; action?: React.ReactNode }) => (
  <section className="rounded-2xl bg-panel p-6">
    <h2 className="text-lg">{title}</h2>
    <p className="mt-1.5 max-w-[60ch] text-soft">{children}</p>
    {action && <div className="mt-4">{action}</div>}
  </section>
);

const copy = async (token: string, name: string) => {
  const url = `${location.origin}/pay/${token}`;
  if (navigator.share && matchMedia("(pointer: coarse)").matches) return void navigator.share({ title: "Your part of our trip", url }).catch(() => {});
  await navigator.clipboard.writeText(url);
  toast.success(`The link for ${name} is copied`);
};

function PayPanel({ t, bill }: { t: T; bill: Bill }) {
  const now = useNow();
  const [edit, setEdit] = useState(false);
  const mine = bill.shares[0]!;
  const others = bill.shares.slice(1);
  return (
    <section className="rounded-3xl bg-panel p-6 sm:p-8">
      <div className="flex flex-wrap items-baseline justify-between gap-3">
        <h2 className="text-xl">{bill.paid ? `${exact(bill.paid)} of ${exact(bill.total)} is here` : `${exact(bill.total)} to pay`}</h2>
        {t.until && <p className="figure text-brass">Held for you for {left(t.until, now)}</p>}
      </div>
      <div className="mt-6">
        <Shares bill={bill} me={t.guest} />
      </div>
      <div className="mt-6 flex flex-wrap gap-2.5">
        {mine.state === "OPEN" && (
          <Button size="lg" nativeButton={false} render={<Link href={`/pay/${mine.token}`} />}>
            Pay {others.length ? "your part, " : ""}
            {exact(mine.amount)}
          </Button>
        )}
        {others
          .filter((s) => s.state === "OPEN")
          .map((s) => (
            <Button key={s.token} size="lg" variant="outline" onClick={() => copy(s.token, s.name)}>
              <Link2 /> Link for {s.name}
            </Button>
          ))}
        {bill.shares.some((s) => s.state === "OPEN") && (
          <Button size="lg" variant="ghost" onClick={() => setEdit(true)}>
            <SlidersHorizontal /> Change the parts
          </Button>
        )}
      </div>
      {edit && <Divide bill={bill} close={() => setEdit(false)} />}
    </section>
  );
}

/** Only what is not paid yet can change. The new parts must be exactly the rest. */
function Divide({ bill, close }: { bill: Bill; close: () => void }) {
  const [divide, { error, isLoading }] = useDivideMutation();
  const open = bill.shares.filter((s) => s.state === "OPEN");
  const rest = open.reduce((n, s) => n + s.amount, 0);
  const [rows, setRows] = useState(open.map((s) => ({ name: s.name, amount: String(s.amount / 100) })));
  const cents = (v: string) => Math.round(Number(v.replace(",", ".")) * 100) || 0;
  const missing = rest - rows.reduce((n, r) => n + cents(r.amount), 0);
  const even = (list = rows) => {
    const each = Math.floor(rest / list.length);
    setRows(list.map((r, i) => ({ ...r, amount: String((each + (i === 0 ? rest - each * list.length : 0)) / 100) })));
  };
  return (
    <Dialog open onOpenChange={(o) => !o && close()}>
      <DialogContent className="rounded-2xl p-6 sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="text-xl">Change the parts</DialogTitle>
          <DialogDescription>{exact(rest)} is still open. Links that you sent before stop working when the parts change.</DialogDescription>
        </DialogHeader>
        <div className="grid gap-2">
          {rows.map((r, i) => (
            <div key={i} className="grid grid-cols-[1fr_8rem] gap-2">
              <Input value={r.name} aria-label={`Name ${i + 1}`} maxLength={40} onChange={(e) => setRows(rows.map((x, k) => (k === i ? { ...x, name: e.target.value } : x)))} />
              <span className="relative">
                <Input value={r.amount} inputMode="decimal" aria-label={`Part of ${r.name}`} className="figure pr-13 text-right" onChange={(e) => setRows(rows.map((x, k) => (k === i ? { ...x, amount: e.target.value } : x)))} />
                <span className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-sm text-soft">MAD</span>
              </span>
            </div>
          ))}
        </div>
        <div className="flex flex-wrap gap-2">
          <Button size="sm" variant="secondary" onClick={() => even()}>
            Split evenly
          </Button>
          <Button size="sm" variant="secondary" disabled={rows.length >= 10} onClick={() => even([...rows, { name: `Friend ${rows.length + 1}`, amount: "0" }])}>
            Add a person
          </Button>
          <Button size="sm" variant="secondary" disabled={rows.length < 2} onClick={() => even(rows.slice(0, -1))}>
            Take {rows.at(-1)?.name || "one"} off
          </Button>
        </div>
        <p className="figure text-sm" aria-live="polite">
          {missing === 0 ? <span className="text-zellige-ink">The parts are exactly the rest.</span> : <span className="text-bad">{missing > 0 ? `${exact(missing)} is missing` : `${exact(-missing)} too much`}</span>}
        </p>
        {error && <p role="alert" className="text-sm text-bad">{messageOf(error)}</p>}
        <Button size="lg" disabled={missing !== 0 || isLoading || rows.some((r) => !r.name.trim())} onClick={async () => !(await divide({ id: bill.tripId, parts: rows.map((r) => ({ name: r.name.trim(), amount: cents(r.amount) })) })).error && (toast.success("The parts are changed"), close())}>
          Save the parts
        </Button>
      </DialogContent>
    </Dialog>
  );
}

/** The ticket of a booked trip. Tear off the end to get to the key. */
function Ticket({ t }: { t: T }) {
  const router = useRouter();
  const wide = useMedia("(min-width: 768px)");
  const live = t.from <= today() && t.to >= today();
  const go = () => router.push(`/trips/${t.id}/key`);
  const cell = (name: string, value: string) => (
    <span className="leading-tight">
      <span className="block text-xs opacity-70">{name}</span>
      <span className="block font-medium">{value}</span>
    </span>
  );
  return (
    <section>
      <div className="-mx-1 flex justify-center sm:justify-start">
        <TearTicket
          key={String(wide)}
          orientation={wide ? "horizontal" : "vertical"}
          width={wide ? 640 : 330}
          height={wide ? 236 : 500}
          stubSize={wide ? 176 : 128}
          radius={20}
          background={doorOf(t.place, t.home).line}
          stubBackground="#d9a441"
          color="#ffffff"
          border={false}
          tilt={false}
          rotate={0}
          recenter={false}
          ariaLabel="Ticket. Tear off the end to open your key"
          onTear={() => setTimeout(go, 550)}
          stub={
            <span className="flex size-full flex-col items-center justify-center gap-1.5 p-4 text-center text-[#2b1e02]">
              <KeyRound className="size-9" strokeWidth={1.6} />
              <span className="leading-snug font-semibold">Tear off for your key</span>
              <span className="figure text-xs">{t.code}</span>
            </span>
          }
        >
          <span className={wide ? "grid size-full grid-cols-[13rem_1fr] gap-6 p-4" : "grid size-full grid-rows-[10rem_1fr] gap-4 p-4"}>
            <span className="relative overflow-hidden rounded-xl">
              <Photo src={t.photo} alt="" sizes="330px" />
            </span>
            <span className="flex flex-col justify-between py-1 text-white">
              <span>
                <span className="block text-[1.7rem] leading-tight font-semibold tracking-[-0.02em]">{t.place}</span>
                <span className="block text-sm opacity-80">{t.home}</span>
              </span>
              <span className="grid grid-cols-2 gap-x-4 gap-y-3 text-[0.9rem]">
                {cell("Arrive", long(t.from))}
                {cell("Leave", long(t.to))}
                {cell("Guests", String(t.guests))}
                {cell("Door", "from 15:00")}
              </span>
            </span>
          </span>
        </TearTicket>
      </div>
      <div className="mt-5 flex flex-wrap items-center gap-4">
        <Button size="lg" onClick={go}>
          <KeyRound /> {live ? "Open the door" : "See your key"}
        </Button>
        <p className="text-sm text-soft">{live ? `Your key works until 11:00 on ${full(t.to)}.` : `Your key works from 15:00 on ${full(t.from)}.`}</p>
      </div>
    </section>
  );
}

function CancelBox({ t }: { t: T }) {
  const [cancel, { isLoading }] = useCancelMutation();
  const [open, setOpen] = useState(false);
  const [why, setWhy] = useState("");
  const paid = t.state === "CONFIRMED";
  return (
    <>
      <Button variant="link" className="text-bad decoration-bad/40" onClick={() => setOpen(true)}>
        {t.mine ? "Cancel this trip" : "Cancel for the guest"}
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="rounded-2xl p-6 sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="text-xl">Cancel {t.place}?</DialogTitle>
            <DialogDescription>
              {paid ? (t.mine ? `You get ${mad(t.refundNow)} of ${mad(t.price.total)} back today, on the cards that paid.` : `${firstName(t.guest)} gets everything back, ${mad(t.price.total)}.`) : "Parts that are already paid go back in full."} The nights become free for others.
            </DialogDescription>
          </DialogHeader>
          <Textarea value={why} onChange={(e) => setWhy(e.target.value)} maxLength={300} rows={2} aria-label="Reason" placeholder={`A word for ${firstName(t.mine ? t.host.name : t.guest)}, if you like`} />
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => setOpen(false)}>
              Keep the trip
            </Button>
            <Button variant="destructive" disabled={isLoading} onClick={async () => (await act(cancel({ id: t.id, why: why.trim() }), "The trip is cancelled")) && setOpen(false)}>
              Cancel the trip
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}

export function AnswerBox({ t }: { t: { id: string; guest: string } }) {
  const [answer, { isLoading }] = useAnswerMutation();
  const [why, setWhy] = useState("");
  const [no, setNo] = useState(false);
  return (
    <section className="rounded-2xl bg-brass-soft p-5">
      <h2 className="text-lg">{t.guest} would like to stay</h2>
      <p className="mt-1 text-sm">Please answer within a day. After a yes, the home is held for 24 hours.</p>
      {no && <Textarea value={why} autoFocus onChange={(e) => setWhy(e.target.value)} maxLength={300} rows={2} aria-label="Why not" className="mt-3 bg-page" placeholder="A short reason helps the guest" />}
      <div className="mt-4 flex flex-wrap gap-2">
        {!no && (
          <Button disabled={isLoading} onClick={() => act(answer({ id: t.id, yes: true, why: "" }), `You said yes to ${firstName(t.guest)}`)}>
            Say yes
          </Button>
        )}
        <Button variant="outline" disabled={isLoading} onClick={() => (no ? act(answer({ id: t.id, yes: false, why: why.trim() }), "The guest knows") : setNo(true))}>
          {no ? "Send the no" : "Say no"}
        </Button>
        {no && (
          <Button variant="ghost" onClick={() => setNo(false)}>
            Back
          </Button>
        )}
      </div>
    </section>
  );
}

function Review({ t }: { t: T }) {
  const [review, { error, isLoading }] = useReviewMutation();
  const [stars, setStars] = useState(0);
  const [text, setText] = useState("");
  const [right, setRight] = useState(true);
  return (
    <section className="rounded-3xl bg-panel p-6 sm:p-8">
      <h2 className="text-xl">How was {t.home}?</h2>
      <p className="mt-1 text-soft">The next guests read it, and so does {firstName(t.host.name)}.</p>
      <div className="mt-4">
        <PeekRating value={stars} onChange={setStars} size={34} labels={["Not good", "It was fine", "Good", "Very good", "I would come back"]} activeColor="#d9a441" idleColor="color-mix(in srgb, var(--ink) 24%, transparent)" tipColor="var(--ink)" tipTextColor="var(--page)" ariaLabel="Stars" icon={<Star className="size-full fill-current" strokeWidth={0} />} />
      </div>
      <Textarea value={text} onChange={(e) => setText(e.target.value)} maxLength={1000} rows={3} aria-label="Your review" className="mt-5 bg-page" placeholder="What should the next guests know?" />
      <div className="mt-5" role="group" aria-label="Were the measured facts right?">
        <p className="text-sm font-medium">Were the noise, the wifi and the stairs as we said?</p>
        <div className="mt-2 flex gap-2">
          {[true, false].map((v) => (
            <button key={String(v)} type="button" aria-pressed={right === v} onClick={() => setRight(v)} className="ring-focus h-10 rounded-full border border-ink/20 px-4 text-sm aria-pressed:border-zellige aria-pressed:bg-zellige-soft aria-pressed:font-medium aria-pressed:text-zellige-ink">
              {v ? "Yes, all right" : "No, something was different"}
            </button>
          ))}
        </div>
      </div>
      {error && <p role="alert" className="mt-4 text-sm text-bad">{messageOf(error)}</p>}
      <Button size="lg" className="mt-6" disabled={!stars || !text.trim() || isLoading} onClick={() => act(review({ id: t.homeId, tripId: t.id, stars, text: text.trim(), right }), "Thank you. Your review is on the page")}>
        Send the review
      </Button>
    </section>
  );
}

"use client";

import { Check, CreditCard, Lock } from "lucide-react";
import { motion } from "motion/react";
import Link from "next/link";
import { useState } from "react";
import { cn } from "cn";
import { Photo } from "@/components/photo";
import { Empty, Field } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Ghost } from "@/features/need";
import { nights, span } from "@/lib/day";
import { exact, firstName, left, moment, plural } from "@/lib/format";
import { useNow } from "@/lib/hooks";
import { useMe } from "@/lib/me";
import { errorOf, messageOf, otherError, statusOf } from "@/lib/problem";
import type { Bill } from "@/lib/types";
import { usePayMutation, usePayPageQuery } from "@/store/api";

/** Who has paid and who has not. The bar fills as the money comes in. */
export function Shares({ bill, me }: { bill: Bill; me?: string }) {
  return (
    <div>
      <div className="flex h-2.5 gap-1 overflow-hidden rounded-full" aria-hidden>
        {bill.shares.map((s) => (
          <span key={s.token || s.name} className="relative overflow-hidden rounded-full bg-well" style={{ flexGrow: s.amount }}>
            <motion.span className="absolute inset-0 origin-left bg-zellige" initial={false} animate={{ scaleX: s.state === "PAID" ? 1 : 0 }} transition={{ duration: 0.7, ease: [0.3, 0.05, 0.15, 1] }} />
          </span>
        ))}
      </div>
      <ul className="mt-4 grid gap-2.5">
        {bill.shares.map((s) => (
          <li key={s.token || s.name} className="flex items-center gap-3 text-sm">
            <span className={cn("grid size-6 place-items-center rounded-full", s.state === "PAID" ? "bg-zellige text-zellige-on" : "border border-ink/30")}>{s.state === "PAID" && <Check className="size-3.5" strokeWidth={3} />}</span>
            <span className="flex-1">
              {s.name === me ? "You" : s.name}
              {s.state === "BACK" && <span className="text-soft">, got {exact(s.back)} back</span>}
            </span>
            <span className="figure">{exact(s.amount)}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

const groups = (s: string) => s.replace(/\D/g, "").slice(0, 16).replace(/(\d{4})(?=\d)/g, "$1 ");
const expiry = (s: string) => {
  const d = s.replace(/\D/g, "").slice(0, 4);
  return d.length > 2 ? `${d.slice(0, 2)} / ${d.slice(2)}` : d;
};

/** One person pays one part. Friends do not need an account for it. */
export function PayPage({ token }: { token: string }) {
  const { data, error } = usePayPageQuery(token);
  const { data: me } = useMe();
  const now = useNow();
  if (error)
    return (
      <div className="wrap">
        <Empty title={statusOf(error) === 404 ? "This link does not work" : "The bill did not load"}>{statusOf(error) === 404 ? "Ask the person who sent it for a new one. The parts may have changed." : messageOf(error)}</Empty>
      </div>
    );
  if (!data) return <Ghost />;
  const { bill, share } = data;
  const mine = me?.id === bill.guestId;
  const waiting = bill.shares.filter((s) => s.state === "OPEN");
  return (
    <div className="wrap grid gap-x-20 gap-y-10 pt-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,27rem)]">
      <div className="lg:order-2">
        {share.state === "PAID" ? (
          <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }}>
            <span className="grid size-14 place-items-center rounded-full bg-zellige text-zellige-on">
              <Check className="size-7" strokeWidth={2.5} />
            </span>
            <h1 className="mt-5 text-[1.9rem]">{waiting.length ? "Your part is paid" : `${bill.place} is yours`}</h1>
            <p className="mt-3 text-soft">
              {waiting.length ? `Still open: ${waiting.map((s) => s.name).join(", ")}. As soon as everybody has paid, the nights are booked.` : "Everybody has paid and the nights are booked. The key comes on the day you arrive."}
            </p>
            {share.paidAt && (
              <p className="figure mt-4 text-sm text-soft">
                {exact(share.amount)} with the card that ends in {share.card}, {moment(share.paidAt)}
              </p>
            )}
            {mine && (
              <Button size="lg" className="mt-7" nativeButton={false} render={<Link href={`/trips/${bill.tripId}`} />}>
                Open the trip
              </Button>
            )}
          </motion.div>
        ) : share.state === "OPEN" && bill.state === "OPEN" ? (
          <CardForm token={token} amount={share.amount} title={bill.shares.length > 1 ? `Your part, ${share.name === me?.name ? firstName(me.name) : share.name}` : "Pay for your nights"} until={bill.until ? left(bill.until, now) : ""} />
        ) : (
          <Empty title="There is nothing to pay here" className="py-0" action={<Button nativeButton={false} render={<Link href="/search" />}>Look for a home</Button>}>
            {share.state === "BACK" ? `${exact(share.back)} went back to the card that ends in ${share.card}.` : "The time to pay is over, or the trip was cancelled. No money was taken."}
          </Empty>
        )}
      </div>
      <div className="overflow-hidden rounded-3xl bg-panel">
        <div className="relative aspect-[16/8]">
          <Photo src={bill.photo} alt="" eager sizes="(min-width: 1024px) 55vw, 100vw" />
        </div>
        <div className="p-6 sm:p-8">
          <h2 className="text-xl">{bill.home}</h2>
          <p className="mt-1 text-soft">
            {bill.place}, {span(bill.from, bill.to)}, {plural(nights(bill.from, bill.to), "night")}
            {!mine && `. ${firstName(bill.guest)} has reserved it for you all.`}
          </p>
          <div className="mt-6">
            <Shares bill={bill} />
          </div>
          <p className="figure mt-5 flex justify-between border-t pt-4 font-semibold">
            <span>All together</span>
            <span>{exact(bill.total)}</span>
          </p>
        </div>
      </div>
    </div>
  );
}

function CardForm({ token, amount, title, until }: { token: string; amount: number; title: string; until: string }) {
  const [pay, { error, isLoading }] = usePayMutation();
  const [number, setNumber] = useState("");
  const [date, setDate] = useState("");
  const [code, setCode] = useState("");
  const [m, y] = date.split(" / ").map(Number);
  return (
    <form
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        void pay({ token, number: number.replace(/ /g, ""), month: m || 0, year: y ? 2000 + y : 0, code });
      }}
    >
      <h1 className="text-[1.7rem]">{title}</h1>
      <p className="mt-2 text-soft">{until ? <span className="figure">The home is held for you for {until}.</span> : "The home is held for you."}</p>
      <div className="mt-7 grid gap-5">
        <Field label="Card number" error={errorOf(error, "number")}>
          <span className="relative block">
            <CreditCard className="absolute top-1/2 left-3.5 size-5 -translate-y-1/2 text-soft" aria-hidden />
            <Input value={number} onChange={(e) => setNumber(groups(e.target.value))} inputMode="numeric" autoComplete="cc-number" placeholder="4242 4242 4242 4242" className="figure h-12 pl-12" aria-invalid={!!errorOf(error, "number")} />
          </span>
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Good until" error={errorOf(error, "month", "year")}>
            <Input value={date} onChange={(e) => setDate(expiry(e.target.value))} inputMode="numeric" autoComplete="cc-exp" placeholder="MM / YY" className="figure h-12" aria-invalid={!!errorOf(error, "month", "year")} />
          </Field>
          <Field label="Code on the back" error={errorOf(error, "code")}>
            <Input value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 4))} inputMode="numeric" autoComplete="cc-csc" placeholder="123" className="figure h-12" aria-invalid={!!errorOf(error, "code")} />
          </Field>
        </div>
      </div>
      {otherError(error, ["number", "month", "year", "code"]) && (
        <p className="mt-5 rounded-xl bg-bad-soft p-4 text-sm text-bad" role="alert">
          {otherError(error, ["number", "month", "year", "code"])}
        </p>
      )}
      <Button type="submit" size="lg" className="mt-7 h-13 w-full" disabled={isLoading}>
        <Lock /> {isLoading ? "One moment" : `Pay ${exact(amount)}`}
      </Button>
      <p className="mt-4 text-sm text-soft">A practice site: never type a real card here. The card 4242 4242 4242 4242 with any later date and any code works, and nothing is charged.</p>
    </form>
  );
}

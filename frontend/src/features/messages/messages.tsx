"use client";

import { ArrowLeft, Send } from "lucide-react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { cn } from "cn";
import { Face, Photo } from "@/components/photo";
import { Empty } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Need } from "@/features/need";
import { act } from "@/lib/act";
import { ago, firstName, moment } from "@/lib/format";
import { useHomeQuery, useReplyMutation, useThreadQuery, useThreadsQuery, useWriteMutation } from "@/store/api";

export function MessagesPage() {
  return (
    <Need title="Your messages are here" why="Sign in to talk to hosts and guests.">
      {(me) => <Messages me={me.id} />}
    </Need>
  );
}

function Messages({ me }: { me: string }) {
  const params = useSearchParams();
  const router = useRouter();
  const { data: threads } = useThreadsQuery();
  const home = params.get("home") ?? "";
  // A link from a trip names the home. When there is a conversation about it already, that one opens.
  const at = params.get("with") ?? threads?.find((t) => t.homeId === home)?.id ?? "";
  const open = (id: string) => router.replace(`/messages${id && `?with=${id}`}`, { scroll: false });
  const chosen = !!at || !!home;
  if (threads && !threads.length && !home)
    return (
      <div className="wrap">
        <Empty title="No messages yet" action={<Button nativeButton={false} render={<Link href="/search" />}>Look at homes</Button>}>
          Ask a question on the page of a home, and the host answers here.
        </Empty>
      </div>
    );
  return (
    <div className="mx-auto grid h-[calc(100dvh-4.5rem)] max-w-[84rem] border-t max-sm:h-[calc(100dvh-8.6rem)] md:grid-cols-[22rem_minmax(0,1fr)] md:border-x">
      <section aria-label="Conversations" className={cn("overflow-y-auto md:border-r", chosen && "max-md:hidden")}>
        <h1 className="px-5 pt-6 pb-3 text-xl">Messages</h1>
        {!threads && [0, 1, 2].map((i) => <Skeleton key={i} className="mx-4 my-2 h-18 rounded-xl" />)}
        <ul className="px-2.5 pb-4">
          {threads?.map((t) => (
            <li key={t.id}>
              <button type="button" onClick={() => open(t.id)} aria-current={t.id === at} className="ring-focus flex w-full items-center gap-3.5 rounded-xl p-2.5 text-left hover:bg-panel aria-[current=true]:bg-zellige-soft">
                <span className="relative size-13 shrink-0">
                  <span className="relative block size-13 overflow-hidden rounded-xl">
                    <Photo src={t.photo} alt="" sizes="60px" />
                  </span>
                  <Face name={t.with.name} photo={t.with.photo} className="absolute -right-1.5 -bottom-1.5 size-6 border-2 border-page text-[0.55rem]" />
                </span>
                <span className="min-w-0 flex-1 leading-snug">
                  <span className="flex items-baseline justify-between gap-2">
                    <span className={cn("truncate", t.unread ? "font-semibold" : "font-medium")}>{t.with.name}</span>
                    <span className="shrink-0 text-xs text-soft">{ago(t.at)}</span>
                  </span>
                  <span className="block truncate text-[0.8125rem] text-soft">{t.home}</span>
                  <span className={cn("block truncate text-sm", t.unread ? "text-ink" : "text-soft")}>{t.last}</span>
                </span>
                {t.unread > 0 && <span className="figure grid h-5 min-w-5 place-items-center rounded-full bg-zellige px-1 text-xs font-semibold text-zellige-on">{t.unread}</span>}
              </button>
            </li>
          ))}
        </ul>
      </section>
      {at ? <Talk key={at} id={at} me={me} back={() => open("")} /> : home && threads ? <First homeId={home} back={() => open("")} open={open} /> : <div className="grid place-items-center text-soft max-md:hidden">Choose a conversation</div>}
    </div>
  );
}

function Writer({ onSend, name }: { onSend: (t: string) => Promise<boolean>; name: string }) {
  const [text, setText] = useState("");
  const send = async () => {
    const t = text.trim();
    if (!t) return;
    setText("");
    if (!(await onSend(t))) setText(t);
  };
  return (
    <form
      className="flex items-end gap-2 border-t p-3 sm:p-4"
      onSubmit={(e) => {
        e.preventDefault();
        void send();
      }}
    >
      <textarea
        value={text}
        rows={1}
        maxLength={2000}
        aria-label={`Message to ${name}`}
        placeholder={`Write to ${name}`}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
            e.preventDefault();
            void send();
          }
        }}
        className="ring-focus field-sizing-content max-h-40 min-h-11 flex-1 resize-none rounded-3xl bg-panel px-5 py-2.5"
      />
      <Button type="submit" size="icon" className="size-11" aria-label="Send" disabled={!text.trim()}>
        <Send />
      </Button>
    </form>
  );
}

const Top = ({ back, photo, title, line, href }: { back: () => void; photo: string; title: string; line: string; href: string }) => (
  <header className="flex items-center gap-3.5 border-b px-4 py-3">
    <Button variant="ghost" size="icon" className="md:hidden" aria-label="All conversations" onClick={back}>
      <ArrowLeft />
    </Button>
    <span className="relative size-11 shrink-0 overflow-hidden rounded-xl">
      <Photo src={photo} alt="" sizes="60px" />
    </span>
    <span className="min-w-0 leading-snug">
      <span className="block font-medium">{title}</span>
      <Link href={href} className="ring-focus block truncate rounded-sm text-sm text-soft hover:underline hover:underline-offset-4">
        {line}
      </Link>
    </span>
  </header>
);

function Talk({ id, me, back }: { id: string; me: string; back: () => void }) {
  const { data: t } = useThreadQuery(id);
  const [reply] = useReplyMutation();
  const end = useRef<HTMLDivElement>(null);
  const n = t?.messages.length ?? 0;
  useEffect(() => {
    end.current?.scrollIntoView({ block: "end" });
  }, [n]);
  if (!t) return <div />;
  return (
    <section aria-label={`Conversation with ${t.with.name}`} className="flex min-h-0 flex-col">
      <Top back={back} photo={t.photo} title={t.with.name} line={t.home} href={`/stays/${t.homeId}`} />
      <div className="flex-1 overflow-y-auto px-4 py-6 sm:px-7">
        <ul className="grid gap-1.5" aria-live="polite">
          {t.messages.map((m, i) => {
            const mine = m.from === me;
            const before = t.messages[i - 1];
            const later = !before || Date.parse(m.at) - Date.parse(before.at) > 36e5;
            return (
              <li key={m.id} className={cn("flex flex-col", mine ? "items-end" : "items-start")}>
                {later && <span className="figure my-3 self-center text-xs text-soft">{moment(m.at)}</span>}
                <span className={cn("max-w-[min(34rem,82%)] rounded-3xl px-4.5 py-2.5 whitespace-pre-wrap", mine ? "rounded-br-lg bg-zellige text-zellige-on" : "rounded-bl-lg bg-panel")}>{m.text}</span>
                {m.auto && <span className="mt-1 mb-1.5 px-2 text-xs text-soft">Answered from the page of the home</span>}
              </li>
            );
          })}
        </ul>
        <div ref={end} />
      </div>
      <Writer name={firstName(t.with.name)} onSend={(text) => act(reply({ id, text }))} />
    </section>
  );
}

function First({ homeId, back, open }: { homeId: string; back: () => void; open: (id: string) => void }) {
  const { data: h } = useHomeQuery(homeId);
  const [write] = useWriteMutation();
  if (!h) return <div />;
  const name = firstName(h.host.name);
  return (
    <section aria-label={`Write to ${name}`} className="flex min-h-0 flex-col">
      <Top back={back} photo={h.photos[0]?.url ?? ""} title={h.host.name} line={h.title} href={`/stays/${h.id}`} />
      <p className="flex-1 px-7 py-8 text-soft">Say hello to {name}. Simple questions about the home get an answer at once.</p>
      <Writer
        name={name}
        onSend={async (text) => {
          const r = await write({ homeId, text });
          if (r.data) open(r.data.id);
          return !r.error;
        }}
      />
    </section>
  );
}

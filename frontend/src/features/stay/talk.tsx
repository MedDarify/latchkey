"use client";

import { MessageCircleQuestion, Send } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Face } from "@/components/photo";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { act } from "@/lib/act";
import { firstName, monthYear } from "@/lib/format";
import { useMe } from "@/lib/me";
import { messageOf } from "@/lib/problem";
import type { HomePage } from "@/lib/types";
import { useLazyAskQuery, useWriteMutation } from "@/store/api";

const usual = ["Is there parking?", "When can I come in?", "Can I bring a dog?", "How fast is the wifi?"];

/** A question gets an answer from the page itself when the page knows it. The rest goes to the host. */
export function AskHome({ home }: { home: HomePage }) {
  const { data: me } = useMe();
  const router = useRouter();
  const [ask, { data, error, isFetching, originalArgs }] = useLazyAskQuery();
  const [write, writing] = useWriteMutation();
  const [text, setText] = useState("");
  const name = firstName(home.host.name);
  const go = (t: string) => t.trim() && void ask({ id: home.id, text: t.trim() });
  const toHost = async () => {
    const t = originalArgs?.text ?? text;
    if (!me) return router.push(`/login?next=${encodeURIComponent(`/stays/${home.id}`)}`);
    if (await act(write({ homeId: home.id, text: t }), `Sent to ${name}`)) router.push("/messages");
  };
  return (
    <section>
      <div className="flex items-center gap-4">
        <Face name={home.host.name} photo={home.host.photo} className="size-14" />
        <div className="leading-snug">
          <h2 className="text-xl">Your host is {name}</h2>
          <p className="text-sm text-soft">
            From {home.host.town}. Speaks {home.host.languages.join(", ")}. Host since {monthYear(home.host.since)}.
          </p>
        </div>
      </div>
      {home.host.about && <p className="mt-4 max-w-[65ch]">{home.host.about}</p>}
      <form
        className="mt-5 flex max-w-xl gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          go(text);
        }}
      >
        <Input value={text} onChange={(e) => setText(e.target.value)} maxLength={500} aria-label="Your question about the home" placeholder="Ask something about the home" />
        <Button type="submit" className="h-11" disabled={!text.trim() || isFetching}>
          Ask
        </Button>
      </form>
      <div className="mt-3 flex flex-wrap gap-2">
        {usual.map((q) => (
          <button key={q} type="button" onClick={() => { setText(q); go(q); }} className="ring-focus rounded-full bg-panel px-3.5 py-1.5 text-sm hover:bg-well">
            {q}
          </button>
        ))}
      </div>
      <div aria-live="polite">
        {error && <p role="alert" className="mt-4 text-sm text-bad">{messageOf(error)}</p>}
        {data && (
          <div className="mt-5 max-w-xl rounded-2xl rounded-tl-sm bg-zellige-soft p-5">
            <p className="flex gap-3">
              <MessageCircleQuestion className="mt-0.5 size-5 shrink-0 text-zellige-ink" aria-hidden />
              <span>{data.text || `The page does not say it. ${name} knows.`}</span>
            </p>
            <Button variant={data.text ? "link" : "default"} size={data.text ? undefined : "sm"} className="mt-3 ml-8" disabled={writing.isLoading} onClick={toHost}>
              {!data.text && <Send />} Send the question to {name}
            </Button>
          </div>
        )}
      </div>
    </section>
  );
}

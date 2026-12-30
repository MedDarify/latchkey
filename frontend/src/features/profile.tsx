"use client";

import { Monitor, Moon, Sun } from "lucide-react";
import { useTheme } from "next-themes";
import { useState } from "react";
import { Face } from "@/components/photo";
import { Field } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Need } from "@/features/need";
import { act } from "@/lib/act";
import { monthYear } from "@/lib/format";
import { useReady } from "@/lib/hooks";
import { errorOf } from "@/lib/problem";
import type { Me } from "@/lib/types";
import { useChangeMeMutation } from "@/store/api";

export function ProfilePage() {
  return (
    <Need
      title="Your profile"
      why="Sign in to change what hosts and guests see about you."
    >
      {(me) => <Profile me={me} />}
    </Need>
  );
}

function Profile({ me }: { me: Me }) {
  const [change, { error, isLoading }] = useChangeMeMutation();
  const [f, set] = useState({
    name: me.name,
    town: me.town,
    about: me.about,
    languages: me.languages.join(", "),
  });
  const { theme, setTheme } = useTheme();
  const ready = useReady();
  return (
    <div className="wrap max-w-3xl pt-10">
      <div className="flex items-center gap-5">
        <Face name={me.name} photo={me.photo} className="size-20 text-2xl" />
        <div>
          <h1 className="text-[1.9rem]">{me.name}</h1>
          <p className="text-soft">
            {me.email}, here since {monthYear(me.since)}
          </p>
        </div>
      </div>
      <form
        className="mt-10 grid gap-5"
        onSubmit={(e) => {
          e.preventDefault();
          void act(
            change({
              ...f,
              languages: f.languages
                .split(",")
                .map((l) => l.trim())
                .filter(Boolean),
            }),
            "Saved",
          );
        }}
      >
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label="Name" error={errorOf(error, "name")}>
            <Input
              value={f.name}
              onChange={(e) => set({ ...f, name: e.target.value })}
              maxLength={60}
            />
          </Field>
          <Field label="Where you live" error={errorOf(error, "town")}>
            <Input
              value={f.town}
              onChange={(e) => set({ ...f, town: e.target.value })}
              maxLength={60}
            />
          </Field>
        </div>
        <Field
          label="Languages"
          hint="With a comma between them"
          error={errorOf(error, "languages")}
        >
          <Input
            value={f.languages}
            onChange={(e) => set({ ...f, languages: e.target.value })}
          />
        </Field>
        <Field label="About you" error={errorOf(error, "about")}>
          <Textarea
            value={f.about}
            onChange={(e) => set({ ...f, about: e.target.value })}
            rows={4}
            maxLength={600}
          />
        </Field>
        <Button
          type="submit"
          className="w-fit"
          disabled={isLoading || !f.name.trim()}
        >
          Save
        </Button>
      </form>
      <section className="mt-12 border-t pt-8">
        <h2 className="text-lg">How Latchkey looks</h2>
        <div
          className="mt-4 flex flex-wrap gap-2"
          role="group"
          aria-label="Look"
        >
          {(
            [
              ["light", "Light", Sun],
              ["dark", "Dark", Moon],
              ["system", "Like my device", Monitor],
            ] as const
          ).map(([v, name, Icon]) => (
            <button
              key={v}
              type="button"
              aria-pressed={ready && theme === v}
              onClick={() => setTheme(v)}
              className="ring-focus flex h-11 items-center gap-2.5 rounded-full border border-ink/20 px-5 aria-pressed:border-zellige aria-pressed:bg-zellige-soft aria-pressed:font-medium aria-pressed:text-zellige-ink"
            >
              <Icon className="size-4.5" /> {name}
            </button>
          ))}
        </div>
      </section>
    </div>
  );
}

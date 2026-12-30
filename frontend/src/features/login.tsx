"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { Door } from "@/components/door";
import { Field } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useMe } from "@/lib/me";
import { errorOf, otherError } from "@/lib/problem";
import { useStoreDispatch } from "@/store";
import { api, useEnterMutation, useJoinMutation } from "@/store/api";

/** Only pages of this site: a link from outside must not send anybody away after they sign in. */
const safe = (next: string | null) => (next && /^\/(?![/\\])/.test(next) ? next : "/");

export function LoginPage() {
  const params = useSearchParams();
  const router = useRouter();
  const dispatch = useStoreDispatch();
  const next = safe(params.get("next"));
  const [fresh, setFresh] = useState(params.get("new") === "1");
  const { data: me } = useMe();
  const [enter, entering] = useEnterMutation();
  const [join, joining] = useJoinMutation();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [open, setOpen] = useState(false);
  const { error, isLoading } = fresh ? joining : entering;

  useEffect(() => {
    if (me && !open) router.replace(next);
  }, [me, open, next, router]);

  const go = async (e: React.SyntheticEvent) => {
    e.preventDefault();
    const r = fresh ? await join({ name, email, password }) : await enter({ email, password });
    if (!r.data) return;
    // The door opens first, then the page behind it comes.
    setOpen(true);
    setTimeout(() => {
      void dispatch(api.util.upsertQueryData("me", undefined, r.data!));
      dispatch(api.util.invalidateTags(["Trip", "List", "Thread", "Notice", "Waiting", "Key"]));
      router.replace(next);
    }, matchMedia("(prefers-reduced-motion: reduce)").matches ? 0 : 950);
  };

  return (
    <div className="wrap grid items-center gap-x-20 gap-y-10 pt-8 sm:pt-14 md:grid-cols-[minmax(0,25rem)_minmax(0,1fr)] lg:pl-[8vw]">
      <form noValidate onSubmit={go}>
        <h1 className="text-[2rem]">{fresh ? "Make your key" : "Welcome back"}</h1>
        <p className="mt-2 text-soft">{fresh ? "One account to travel, and to rent out your own home." : "Sign in to open your trips, lists and keys."}</p>
        <div className="mt-8 grid gap-5">
          {fresh && (
            <Field label="Your name" error={errorOf(error, "name")}>
              <Input value={name} onChange={(e) => setName(e.target.value)} autoComplete="name" className="h-12" aria-invalid={!!errorOf(error, "name")} />
            </Field>
          )}
          <Field label="Email" error={errorOf(error, "email")}>
            <Input type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" className="h-12" aria-invalid={!!errorOf(error, "email")} />
          </Field>
          <Field label="Password" hint={fresh ? "At least 8 characters" : undefined} error={errorOf(error, "password")}>
            <Input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete={fresh ? "new-password" : "current-password"} className="h-12" aria-invalid={!!errorOf(error, "password")} />
          </Field>
        </div>
        {otherError(error, ["name", "email", "password"]) && (
          <p role="alert" className="mt-5 rounded-xl bg-bad-soft p-4 text-sm text-bad">
            {otherError(error, ["name", "email", "password"])}
          </p>
        )}
        <Button type="submit" size="lg" className="mt-7 h-13 w-full" disabled={isLoading || open || !email || !password || (fresh && !name)}>
          {fresh ? "Create the account" : "Sign in"}
        </Button>
        <p className="mt-6 text-sm text-soft">
          {fresh ? "You have an account?" : "New here?"}{" "}
          <Button type="button" variant="link" onClick={() => setFresh(!fresh)}>
            {fresh ? "Sign in" : "Create an account"}
          </Button>
        </p>
      </form>
      <div className="flex items-end justify-center gap-[2.5vw] max-md:hidden">
        <Door town="Chefchaouen" photo="/homes/orange-tree-1.webp" open={open} wait={120} sizes="180px" className="w-[13%] min-w-24 opacity-95" />
        <Door town="Marrakech" photo="/homes/red-courtyard-1.webp" open={open} sizes="320px" eager className="w-[34%] min-w-52" />
        <Door town="Fes" photo="/homes/green-windows-1.webp" open={open} wait={200} sizes="180px" className="w-[13%] min-w-24 opacity-95" />
      </div>
    </div>
  );
}

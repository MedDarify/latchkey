"use client";

import { CalendarRange, Compass, Heart, Home, KeyRound, LogOut, Luggage, Menu, MessageCircle, Moon, Sun, User } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useTheme } from "next-themes";
import { Suspense, useState } from "react";
import { cn } from "cn";
import { Logo, Mark } from "@/components/logo";
import { Face } from "@/components/photo";
import { SearchBar, SearchSummary } from "@/components/search-bar";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Bell } from "@/features/bell";
import { act } from "@/lib/act";
import { read, write } from "@/lib/filter";
import { useReady } from "@/lib/hooks";
import { useMe } from "@/lib/me";
import { towns } from "@/lib/names";
import { useStoreDispatch } from "@/store";
import { api, type Filter, useLeaveMutation, useThreadsQuery } from "@/store/api";

export function ThemeButton({ className }: { className?: string }) {
  const { resolvedTheme, setTheme } = useTheme();
  const dark = useReady() && resolvedTheme === "dark";
  return (
    <Button variant="ghost" size="icon" className={className} aria-label={dark ? "Use the light look" : "Use the dark look"} onClick={() => setTheme(dark ? "light" : "dark")}>
      {dark ? <Sun /> : <Moon />}
    </Button>
  );
}

const useUnread = () => {
  const { data: me } = useMe();
  const { data = [] } = useThreadsQuery(undefined, { skip: !me });
  return data.reduce((n, t) => n + t.unread, 0);
};

function Dot({ n }: { n: number }) {
  if (!n) return null;
  return (
    <span className="figure absolute -top-1 -right-1.5 grid h-4.5 min-w-4.5 place-items-center rounded-full bg-zellige px-1 text-[0.68rem] font-semibold text-zellige-on">
      {n}
      <span className="sr-only"> new</span>
    </span>
  );
}

function You() {
  const { data: me, isLoading } = useMe();
  const [leave] = useLeaveMutation();
  const dispatch = useStoreDispatch();
  const router = useRouter();
  const unread = useUnread();
  if (isLoading) return <span className="size-10" />;
  if (!me)
    return (
      <Button variant="soft" nativeButton={false} render={<Link href="/login" />}>
        Sign in
      </Button>
    );
  const links = [
    { href: "/trips", name: "Trips", icon: Luggage },
    { href: "/lists", name: "Lists", icon: Heart },
    { href: "/messages", name: "Messages", icon: MessageCircle, n: unread },
    { href: "/profile", name: "Profile", icon: User },
  ];
  const host = [
    { href: "/host", name: "Hosting", icon: KeyRound },
    { href: "/host/homes", name: "Your homes", icon: Home },
    { href: "/host/calendar", name: "Calendar", icon: CalendarRange },
  ];
  const item = ({ href, name, icon: Icon, n }: { href: string; name: string; icon: typeof Heart; n?: number }) => (
    <DropdownMenuItem key={href} className="h-10 gap-3 rounded-lg px-3" onClick={() => router.push(href)}>
      <Icon className="size-4.5 text-soft" />
      <span className="flex-1">{name}</span>
      {n ? <span className="figure text-xs text-soft">{n} new</span> : null}
    </DropdownMenuItem>
  );
  return (
    <DropdownMenu>
      <DropdownMenuTrigger aria-label="Your menu" className="ring-focus flex h-11 items-center gap-2.5 rounded-full border border-ink/20 pr-1 pl-3.5 transition-colors hover:bg-panel aria-expanded:bg-panel">
        <Menu className="size-4.5" />
        <Face name={me.name} photo={me.photo} className="size-8.5" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" sideOffset={8} className="w-60 rounded-2xl p-2 shadow-lift">
        {links.map(item)}
        <DropdownMenuSeparator />
        {me.host ? host.map(item) : item({ href: "/host", name: "Rent out your home", icon: KeyRound })}
        <DropdownMenuSeparator />
        <DropdownMenuItem
          className="h-10 gap-3 rounded-lg px-3"
          onClick={async () => {
            if (!(await act(leave()))) return;
            // Nothing of this person stays in the memory of the page.
            dispatch(api.util.resetApiState());
            router.push("/");
          }}
        >
          <LogOut className="size-4.5 text-soft" /> Sign out
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

/** Pages where you are not looking for a home. */
const noSearch = (path: string) => path === "/" || path === "/login" || path.startsWith("/host") || path.startsWith("/book") || /^\/(pay|keys)\//.test(path);

function HeaderSearch() {
  const params = useSearchParams();
  const path = usePathname();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const f = read(params);
  if (noSearch(path)) return null;
  const search = (next: Filter) => {
    setOpen(false);
    router.push(`/search${write({ ...(path === "/search" ? f : {}), north: undefined, south: undefined, east: undefined, west: undefined, ...next })}`);
  };
  return (
    <>
      <SearchSummary f={f} onClick={() => setOpen(true)} />
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent showCloseButton={false} className="top-24 w-[min(54rem,calc(100vw-2rem))] max-w-none translate-y-0 border-0 bg-transparent p-0 shadow-none ring-0 sm:max-w-none">
          <DialogTitle className="sr-only">Change your search</DialogTitle>
          <DialogDescription className="sr-only">Choose a town, dates and the number of guests</DialogDescription>
          <SearchBar start={{ place: f.place, from: f.from, to: f.to, guests: f.guests }} onSearch={(n) => search({ place: undefined, from: undefined, to: undefined, guests: undefined, ...n })} />
        </DialogContent>
      </Dialog>
    </>
  );
}

function Header() {
  const { data: me } = useMe();
  const path = usePathname();
  return (
    <header className="sticky top-0 z-30 border-b border-transparent bg-page/92 backdrop-blur-md [:root:has(.has-line)_&]:border-line">
      <div className="wrap flex h-18 items-center gap-3 sm:grid sm:grid-cols-[1fr_auto_1fr]">
        <span className={cn(!noSearch(path) && "max-sm:hidden")}>
          <Logo />
        </span>
        <div className={cn("min-w-0 max-sm:flex-1", noSearch(path) && "max-sm:hidden")}>
          <Suspense>
            <HeaderSearch />
          </Suspense>
        </div>
        <div className="flex items-center justify-end gap-1.5 max-sm:ml-auto">
          <Button variant="ghost" className="max-lg:hidden" nativeButton={false} render={<Link href="/host" />}>
            {me?.host ? "Hosting" : "Rent out your home"}
          </Button>
          <ThemeButton />
          {me && <Bell />}
          <span className="ml-1 max-sm:hidden">
            <You />
          </span>
        </div>
      </div>
    </header>
  );
}

/** On a phone the five main places are at the bottom, where the thumb is. */
function PhoneBar() {
  const path = usePathname();
  const { data: me } = useMe();
  const unread = useUnread();
  const items = [
    { href: "/", name: "Explore", icon: Compass, on: path === "/" || path.startsWith("/search") || path.startsWith("/stays") },
    { href: "/lists", name: "Lists", icon: Heart, on: path.startsWith("/lists") },
    { href: "/trips", name: "Trips", icon: Luggage, on: path.startsWith("/trips") },
    { href: "/messages", name: "Messages", icon: MessageCircle, on: path.startsWith("/messages"), n: unread },
    me?.host ? { href: "/host", name: "Hosting", icon: KeyRound, on: path.startsWith("/host") } : { href: me ? "/profile" : "/login", name: me ? "Profile" : "Sign in", icon: User, on: path === "/profile" || path === "/login" },
  ];
  // These pages have their own button at the bottom.
  if (/^\/(stays|book|pay|keys)\//.test(path) || path.endsWith("/key") || /^\/messages\/./.test(path)) return null;
  return (
    <nav aria-label="Main" className="fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 border-t bg-page pb-[env(safe-area-inset-bottom)] sm:hidden">
      {items.map(({ href, name, icon: Icon, on, n }) => (
        <Link key={href} href={href} aria-current={on ? "page" : undefined} className="ring-focus grid h-16 place-content-center justify-items-center gap-1 text-[0.7rem] text-soft aria-[current]:font-medium aria-[current]:text-zellige-ink">
          <span className="relative">
            <Icon className="size-5.5" strokeWidth={on ? 2.2 : 1.8} />
            <Dot n={n ?? 0} />
          </span>
          {name}
        </Link>
      ))}
    </nav>
  );
}

function Footer() {
  // A conversation fills the whole window.
  if (usePathname() === "/messages") return null;
  return (
    <footer className="mt-24 border-t bg-panel max-sm:pb-20">
      <div className="wrap grid gap-10 py-14 sm:grid-cols-[1.3fr_1.4fr_1fr]">
        <div>
          <span className="flex items-center gap-2.5 text-[1.2rem] font-semibold tracking-[-0.03em]">
            <Mark /> Latchkey
          </span>
          <p className="mt-4 max-w-xs text-sm text-soft">A practice project. The homes and the people are made up, and no real card is ever charged. Photos from Unsplash.</p>
        </div>
        <nav aria-label="Towns">
          <h2 className="text-sm">Towns</h2>
          <ul className="mt-4 grid grid-cols-2 gap-x-6 gap-y-2.5 text-sm text-soft">
            {towns.map((t) => (
              <li key={t}>
                <Link className="ring-focus rounded-sm hover:text-ink hover:underline hover:underline-offset-4" href={`/search?place=${t}`}>
                  {t}
                </Link>
              </li>
            ))}
          </ul>
        </nav>
        <nav aria-label="Latchkey">
          <h2 className="text-sm">Latchkey</h2>
          <ul className="mt-4 grid gap-y-2.5 text-sm text-soft">
            {[["/#how", "How it works"], ["/host", "Rent out your home"], ["/trips", "Your trips"], ["/api/docs", "The API"]].map(([href, name]) => (
              <li key={href}>
                <a className="ring-focus rounded-sm hover:text-ink hover:underline hover:underline-offset-4" href={href}>
                  {name}
                </a>
              </li>
            ))}
          </ul>
        </nav>
      </div>
    </footer>
  );
}

export function Shell({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col">
      <a href="#main" className="sr-only z-50 rounded-full bg-zellige px-4 py-2 text-zellige-on focus:not-sr-only focus:absolute focus:top-3 focus:left-3">
        Skip to the page
      </a>
      <Header />
      <main id="main" className="flex-1 max-sm:pb-16">
        {children}
      </main>
      <Footer />
      <PhoneBar />
    </div>
  );
}

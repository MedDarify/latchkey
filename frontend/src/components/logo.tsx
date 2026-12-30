import Link from "next/link";
import { cn } from "cn";

/** An arch with a keyhole. */
export const Mark = ({ className }: { className?: string }) => (
  <svg viewBox="0 0 24 30" className={cn("h-7 w-auto", className)} aria-hidden>
    <path d="M0 30V11.1C0 6.3 3.1 3.9 7 2.8C9.6 2 11.3 1.1 12 0C12.7 1.1 14.4 2 17 2.8C20.9 3.9 24 6.3 24 11.1V30Z" fill="var(--zellige)" />
    <circle cx="12" cy="14.6" r="3.7" fill="var(--page)" />
    <path d="M10.7 16.8H13.3L14.8 24H9.2Z" fill="var(--page)" />
  </svg>
);

export const Logo = () => (
  <Link href="/" className="ring-focus flex items-center gap-2.5 rounded-md text-[1.2rem] font-semibold tracking-[-0.03em]">
    <Mark />
    Latchkey
  </Link>
);

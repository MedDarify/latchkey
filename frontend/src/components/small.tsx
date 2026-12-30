import { Star } from "lucide-react";
import { cn } from "cn";

/** Small things that every page needs. */
export function Stars({ rating, reviews, className }: { rating: number; reviews?: number; className?: string }) {
  if (!rating) return <span className={cn("text-soft", className)}>New</span>;
  return (
    <span className={cn("figure inline-flex items-center gap-1 whitespace-nowrap", className)}>
      <Star className="size-3.5 fill-current" aria-hidden />
      <span className="sr-only">Rating</span>
      {rating.toFixed(2)}
      {reviews !== undefined && <span className="text-soft">({reviews})</span>}
    </span>
  );
}

export function Field({ label, hint, error, children, className }: { label: string; hint?: React.ReactNode; error?: string; children: React.ReactNode; className?: string }) {
  return (
    <label className={cn("block", className)}>
      <span className="mb-1.5 block text-sm font-medium">{label}</span>
      {children}
      {(error || hint) && <span role={error ? "alert" : undefined} className={cn("mt-1.5 block text-[0.8125rem]", error ? "text-bad" : "text-soft")}>{error ?? hint}</span>}
    </label>
  );
}

export function Empty({ title, children, action, className }: { title: string; children?: React.ReactNode; action?: React.ReactNode; className?: string }) {
  return (
    <div className={cn("max-w-md py-10", className)}>
      <h2 className="text-xl">{title}</h2>
      {children && <p className="mt-2 text-soft">{children}</p>}
      {action && <div className="mt-5">{action}</div>}
    </div>
  );
}

export function Tag({ tone = "off", children, className }: { tone?: "good" | "wait" | "off" | "bad"; children: React.ReactNode; className?: string }) {
  const looks = { good: "bg-zellige-soft text-zellige-ink", wait: "bg-brass-soft text-brass", off: "bg-panel text-soft", bad: "bg-bad-soft text-bad" };
  return <span className={cn("inline-flex h-6 items-center rounded-full px-2.5 text-xs font-medium whitespace-nowrap", looks[tone], className)}>{children}</span>;
}

/** A row of a bill. */
export const Line = ({ name, children, strong }: { name: React.ReactNode; children: React.ReactNode; strong?: boolean }) => (
  <div className={cn("flex items-baseline justify-between gap-4", strong ? "border-t pt-3 font-semibold" : "text-soft")}>
    <span>{name}</span>
    <span className={cn("figure whitespace-nowrap", !strong && "text-ink")}>{children}</span>
  </div>
);

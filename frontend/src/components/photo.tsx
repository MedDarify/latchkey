import Image from "next/image";
import { cn } from "cn";
import { initials } from "@/lib/format";
import type { Photo as P } from "@/lib/types";

/** A photo that fills its box. Photos that hosts add come from the API and are already small. */
export function Photo({ src, alt = "", sizes = "33vw", className, eager }: { src: string; alt?: string; sizes?: string; className?: string; eager?: boolean }) {
  if (!src) return <span className={cn("absolute inset-0 bg-panel", className)} />;
  return <Image src={src} alt={alt} fill sizes={sizes} unoptimized={src.startsWith("/api/")} className={cn("object-cover", className)} {...(eager ? { loading: "eager" as const, fetchPriority: "high" as const } : {})} />;
}
export const first = (photos: P[]) => photos[0] ?? { url: "", alt: "" };

const grounds = ["#00704d", "#a8432f", "#2f62c4", "#96690f", "#1b7f8f", "#6d4a33"];
/** A round picture of a person, or their initials. */
export function Face({ name, photo, className }: { name: string; photo?: string; className?: string }) {
  const n = [...name].reduce((s, c) => s + c.charCodeAt(0), 0);
  return (
    <span className={cn("relative grid size-10 shrink-0 place-items-center overflow-hidden rounded-full text-[0.8em] font-semibold text-white", className)} style={{ background: grounds[n % grounds.length] }} aria-hidden>
      {photo ? <Photo src={photo} sizes="96px" /> : initials(name)}
    </span>
  );
}

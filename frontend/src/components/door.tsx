import Image from "next/image";
import { cn } from "cn";
import { doorOf, type Tone, toneOf } from "@/lib/names";

/** The arch over every door in the project, as a shape that fits any box. */
const ARCH = "M0 1V.37C0 .21 .13 .13 .29 .092C.4 .066 .47 .036 .5 0C.53 .036 .6 .066 .71 .092C.87 .13 1 .21 1 .37V1Z";

/** Put once in the page. The class "arch" cuts with it. */
export const ArchShape = () => (
  <svg width="0" height="0" className="absolute" aria-hidden>
    <clipPath id="arch" clipPathUnits="objectBoundingBox">
      <path d={ARCH} />
    </clipPath>
  </svg>
);

const star = (x: number, y: number, r: number) =>
  Array.from({ length: 16 }, (_, i) => {
    const a = (i * Math.PI) / 8;
    const d = i % 2 ? r * 0.72 : r;
    return `${(x + d * Math.sin(a)).toFixed(2)},${(y - d * Math.cos(a)).toFixed(2)}`;
  }).join(" ");

/** One leaf, drawn as the left one. Three kinds of carpenter. */
function Leaf({ tone, right }: { tone: Tone; right?: boolean }) {
  const { wood, line, stud, look } = tone;
  const dots = (y: number, r = 1.5) => [9, 21, 33, 45].map((x) => <circle key={`${x}-${y}`} cx={x} cy={y} r={r} fill={stud} />);
  return (
    <span className={cn("door-leaf", right ? "door-right" : "door-left")}>
      <svg viewBox="0 0 54 180" preserveAspectRatio="none" className={cn("size-full", right && "-scale-x-100")} aria-hidden>
        <rect width="54" height="180" fill={wood} />
        {look === 0 && (
          <>
            {/* Two frames and an eight-pointed star */}
            <g fill="none" stroke={line} strokeWidth="1.6">
              <rect x="8" y="62" width="38" height="46" />
              <rect x="8" y="124" width="38" height="44" />
              <rect x="11.5" y="127.5" width="31" height="37" />
              <polygon points={star(27, 85, 17)} />
              <polygon points={star(27, 85, 10)} fill={line} />
            </g>
            <circle cx="27" cy="85" r="3" fill={stud} />
            {dots(54)}
            {dots(116)}
            {dots(174)}
          </>
        )}
        {look === 1 && (
          <>
            {/* A tall arch in the wood, with nails around it */}
            <path d="M9 170V74C9 62 23 60 27 50C31 60 45 62 45 74V170Z" fill={line} />
            <path d="M14 165V78C14 69 24 68 27 60C30 68 40 69 40 78V165Z" fill={wood} />
            <path d="M14 104H40M14 134H40" stroke={line} strokeWidth="2.4" />
            {[82, 119, 150].map((y) => (
              <polygon key={y} points={star(27, y, 6)} fill={stud} />
            ))}
          </>
        )}
        {look === 2 && (
          <>
            {/* Planks held by two iron bars */}
            {[13.5, 27, 40.5].map((x) => (
              <path key={x} d={`M${x} 0V180`} stroke={line} strokeWidth="1.1" />
            ))}
            {[62, 146].map((y) => (
              <g key={y}>
                <rect y={y} width="54" height="9" fill={line} />
                {dots(y + 4.5, 1.7)}
              </g>
            ))}
          </>
        )}
        {/* The edge where the leaves meet, and the ring to knock with */}
        <rect x="51" width="3" height="180" fill={line} />
        <circle cx="46" cy="112" r="1.8" fill={stud} />
        <ellipse cx="46" cy="117.4" rx="3.3" ry="4.6" fill="none" stroke={stud} strokeWidth="1.5" />
      </svg>
    </span>
  );
}

/** A door with a room behind it. `wait` is the time before it moves, in milliseconds. */
export function Door({ town, home, photo, alt = "", open, wait = 0, sizes = "14vw", eager, className, children }: { town: string; home?: string; photo: string; alt?: string; open: boolean; wait?: number; sizes?: string; eager?: boolean; className?: string; children?: React.ReactNode }) {
  const tone = doorOf(town, home);
  return (
    <span className={cn("arch block aspect-[3/5] p-[4%] pb-0", className)} style={{ background: tone.line, "--wait": `${wait}ms` } as React.CSSProperties}>
      <span className="arch relative block size-full overflow-hidden bg-[#04120d] [perspective:760px]" data-open={open}>
        <span className="door-room absolute inset-0">
          <Image src={photo} alt={alt} fill sizes={sizes} className="object-cover" {...(eager ? { loading: "eager" as const, fetchPriority: "high" as const } : {})} />
        </span>
        {children}
        <Leaf tone={tone} />
        <Leaf tone={tone} right />
      </span>
    </span>
  );
}

/** A small closed door, as a sign for a town. */
export function DoorSign({ town, className }: { town: string; className?: string }) {
  const tone = toneOf(town);
  return (
    <span className={cn("arch relative block aspect-[3/5] w-6 shrink-0 overflow-hidden", className)} style={{ background: tone.line }} aria-hidden>
      <span className="absolute inset-0" data-open={false}>
        <Leaf tone={tone} />
        <Leaf tone={tone} right />
      </span>
    </span>
  );
}

import Image from "next/image";
import Link from "next/link";
import { connection } from "next/server";
import { Button } from "@/components/ui/button";
import { Finder } from "@/features/home/finder";
import { How } from "@/features/home/how";
import { Row, Themes, Trends } from "@/features/home/rows";
import { Street } from "@/features/home/street";
import { townsNow } from "@/lib/server";

export default async function Home() {
  await connection(); // the towns come from the database, which is not there when the image is built
  const towns = await townsNow();
  return (
    <div className="pb-6">
      <section className="wrap pt-7 sm:pt-10">
        <h1 className="max-w-[24ch] text-[clamp(2.05rem,4.2vw,3.2rem)] leading-[1.08]">Behind every door in Morocco, a different house</h1>
        <p className="mt-4 max-w-[52ch] text-[1.05rem] text-soft">Riads, sea houses, desert camps and mountain cabins in nine towns. You see the whole price from the start.</p>
        <div className="mt-7 max-w-4xl">
          <Finder />
        </div>
      </section>
      <div className="mt-10">
        <Street towns={towns} />
      </div>
      <div className="mt-14 space-y-14">
        <Themes />
        <Row title="Riads in Marrakech" line="Plain walls outside, palms and water inside" filter={{ place: "Marrakech" }} />
        <Row title="Where the nights are silent" line="The quietest homes we have measured, most of them in the dunes and the mountains" filter={{ noise: 25, sort: "QUIET" }} />
      </div>
      <div className="mt-20">
        <How />
      </div>
      <div className="mt-20 space-y-14">
        <Row title="By the sea" line="From the walls of Essaouira to the waves of Taghazout" filter={{ theme: "SEA" }} />
        <Row title="Good places to work from" line="A real desk and wifi that we have tested" filter={{ theme: "WORK" }} />
        <Trends />
      </div>
      <section className="wrap mt-20">
        <div className="relative isolate flex min-h-96 items-end overflow-hidden rounded-3xl p-7 text-white sm:p-12">
          <Image src="/homes/orange-trees-2.webp" alt="" fill sizes="(min-width: 1344px) 1250px, 100vw" className="-z-10 object-cover" />
          <span className="absolute inset-0 -z-10 bg-[linear-gradient(75deg,rgb(4_18_13/0.86),rgb(4_18_13/0.35)_60%,transparent)]" />
          <div className="max-w-md">
            <h2 className="text-[clamp(1.6rem,3vw,2.2rem)]">Your house has a door too</h2>
            <p className="mt-3 text-white/85">Put it on Latchkey in ten minutes. You see how many people look for each night, and get a fair price for it.</p>
            <Button variant="light" size="lg" className="mt-6" nativeButton={false} render={<Link href="/host" />}>
              Rent out your home
            </Button>
          </div>
        </div>
      </section>
    </div>
  );
}

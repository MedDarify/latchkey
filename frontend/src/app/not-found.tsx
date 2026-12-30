import Link from "next/link";
import { Door } from "@/components/door";
import { Shell } from "@/components/shell";
import { Button } from "@/components/ui/button";

export const metadata = { title: "No door here" };

export default function NotFound() {
  return (
    <Shell>
      <div className="wrap flex flex-wrap items-center gap-x-16 gap-y-10 pt-14">
        <Door town="Fes" photo="/homes/white-fountain-1.webp" open={false} sizes="260px" className="w-56" />
        <div className="max-w-md">
          <h1 className="text-[2rem] leading-tight">There is no door at this address</h1>
          <p className="mt-3 text-soft">The link may be old, or a letter is missing. All homes are still where they were.</p>
          <Button size="lg" className="mt-7" nativeButton={false} render={<Link href="/search" />}>
            See all homes
          </Button>
        </div>
      </div>
    </Shell>
  );
}

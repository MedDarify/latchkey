"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Empty } from "@/components/small";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useMe } from "@/lib/me";
import type { Me } from "@/lib/types";

/** A page for people who are signed in. `why` says what they get there. */
export function Need({ title, why, children }: { title: string; why: string; children: (me: Me) => React.ReactNode }) {
  const { data: me, isLoading } = useMe();
  const path = usePathname();
  if (isLoading) return <Ghost />;
  if (!me)
    return (
      <div className="wrap">
        <Empty
          title={title}
          action={
            <Button size="lg" nativeButton={false} render={<Link href={`/login?next=${encodeURIComponent(path)}`} />}>
              Sign in
            </Button>
          }
        >
          {why}
        </Empty>
      </div>
    );
  return children(me);
}

export const Ghost = () => (
  <div className="wrap pt-10" aria-hidden>
    <Skeleton className="h-9 w-64 rounded-lg" />
    <Skeleton className="mt-8 h-40 rounded-2xl" />
    <Skeleton className="mt-4 h-40 rounded-2xl" />
  </div>
);

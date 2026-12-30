import type { Metadata } from "next";
import { KeyPage } from "@/features/trips/key";

export const metadata: Metadata = { title: "Your key", robots: { index: false }, referrer: "no-referrer" };

export default async function Page({ params }: { params: Promise<{ token: string }> }) {
  return <KeyPage at={`/keys/${(await params).token}`} />;
}

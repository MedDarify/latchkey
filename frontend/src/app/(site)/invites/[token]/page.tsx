import type { Metadata } from "next";
import { InvitePage } from "@/features/lists/lists";

export const metadata: Metadata = { title: "Choose together", robots: { index: false }, referrer: "no-referrer" };

export default async function Page({ params }: { params: Promise<{ token: string }> }) {
  return <InvitePage token={(await params).token} />;
}

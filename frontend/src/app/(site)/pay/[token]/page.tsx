import type { Metadata } from "next";
import { PayPage } from "@/features/book/pay";

// The link is the secret, so search engines and other sites must not see it.
export const metadata: Metadata = { title: "Pay your part", robots: { index: false }, referrer: "no-referrer" };

export default async function Page({ params }: { params: Promise<{ token: string }> }) {
  return <PayPage token={(await params).token} />;
}

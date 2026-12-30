import type { Metadata } from "next";
import { KeyPage } from "@/features/trips/key";

export const metadata: Metadata = { title: "Your key" };

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <KeyPage at={`/trips/${id}/key`} trip={id} />;
}

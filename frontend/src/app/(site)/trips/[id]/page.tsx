import type { Metadata } from "next";
import { TripPage } from "@/features/trips/trip";

export const metadata: Metadata = { title: "Your trip" };

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  return <TripPage id={(await params).id} />;
}

import type { Metadata } from "next";
import { TripsPage } from "@/features/trips/trips";

export const metadata: Metadata = { title: "Your trips" };

export default function Page() {
  return <TripsPage />;
}

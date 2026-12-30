import type { Metadata } from "next";
import { HostToday } from "@/features/host/host";

export const metadata: Metadata = { title: "Hosting" };

export default function Page() {
  return <HostToday />;
}

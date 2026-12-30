import type { Metadata } from "next";
import { HostHomes } from "@/features/host/homes";

export const metadata: Metadata = { title: "Your homes" };

export default function Page() {
  return <HostHomes />;
}

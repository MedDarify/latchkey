import type { Metadata } from "next";
import { EditHome } from "@/features/host/homes";

export const metadata: Metadata = { title: "Change your home" };

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  return <EditHome id={(await params).id} />;
}

import type { Metadata } from "next";
import { EditHome } from "@/features/host/homes";

export const metadata: Metadata = { title: "Add your home" };

export default function Page() {
  return <EditHome />;
}

import type { Metadata } from "next";
import { ListPage } from "@/features/lists/lists";

export const metadata: Metadata = { title: "List" };

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  return <ListPage id={(await params).id} />;
}

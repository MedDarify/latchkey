import type { Metadata } from "next";
import { ListsPage } from "@/features/lists/lists";

export const metadata: Metadata = { title: "Your lists" };

export default function Page() {
  return <ListsPage />;
}

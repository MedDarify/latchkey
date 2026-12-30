import type { Metadata } from "next";
import { Suspense } from "react";
import { SearchPage } from "@/features/search/search";

export const metadata: Metadata = { title: "Find a home" };

export default function Page() {
  return (
    <Suspense>
      <SearchPage />
    </Suspense>
  );
}

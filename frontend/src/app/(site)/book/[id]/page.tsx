import type { Metadata } from "next";
import { Suspense } from "react";
import { BookPage } from "@/features/book/book";

export const metadata: Metadata = { title: "Reserve" };

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  return (
    <Suspense>
      <BookPage id={(await params).id} />
    </Suspense>
  );
}

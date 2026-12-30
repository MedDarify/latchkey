import type { Metadata } from "next";
import { Suspense } from "react";
import { HostCalendar } from "@/features/host/calendar";

export const metadata: Metadata = { title: "Calendar" };

export default function Page() {
  return (
    <Suspense>
      <HostCalendar />
    </Suspense>
  );
}

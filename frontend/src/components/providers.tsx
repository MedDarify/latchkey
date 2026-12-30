"use client";

import { useRouter } from "next/navigation";
import { MotionConfig } from "motion/react";
import { ThemeProvider } from "next-themes";
import { useEffect, useState } from "react";
import { Provider } from "react-redux";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { makeStore, useStoreDispatch } from "@/store";
import { listen, useMeQuery } from "@/store/api";

function Live() {
  const { data: me, isSuccess } = useMeQuery();
  const dispatch = useStoreDispatch();
  const router = useRouter();
  // Signing in or out opens a new line, because the gateway sends everybody their own news.
  const id = isSuccess ? (me?.id ?? "") : null;
  useEffect(() => (id === null ? undefined : listen(dispatch, router.push)), [id, dispatch, router]);
  return null;
}

export function Providers({ children }: { children: React.ReactNode }) {
  const [store] = useState(makeStore);
  return (
    <ThemeProvider attribute="class" defaultTheme="system" enableSystem disableTransitionOnChange>
      <MotionConfig reducedMotion="user">
        <Provider store={store}>
          <Live />
          <TooltipProvider>{children}</TooltipProvider>
          <Toaster position="bottom-center" />
        </Provider>
      </MotionConfig>
    </ThemeProvider>
  );
}

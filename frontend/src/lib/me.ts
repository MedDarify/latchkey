"use client";

import { useReady } from "@/lib/hooks";
import type { Me } from "@/lib/types";
import { useMeQuery } from "@/store/api";

/**
 * Who is signed in. The server does not know it, so the first picture in the browser must not know it either,
 * even when the answer is here already: React needs both to be the same.
 */
export function useMe(): { data?: Me | null; isLoading: boolean } {
  const { data, isLoading } = useMeQuery();
  return useReady() ? { data, isLoading } : { data: undefined, isLoading: true };
}

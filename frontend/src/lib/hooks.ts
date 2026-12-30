"use client";

import { useEffect, useState, useSyncExternalStore } from "react";

/** The time now, again every second. For countdowns. */
export function useNow(every = 1000) {
  const [now, set] = useState(() => Date.now());
  useEffect(() => {
    const t = setInterval(() => set(Date.now()), every);
    return () => clearInterval(t);
  }, [every]);
  return now;
}

/** False on the server and for the first picture, then true. For things only the browser knows. */
export const useReady = () => useSyncExternalStore(() => () => {}, () => true, () => false);

export function useMedia(query: string) {
  return useSyncExternalStore(
    (again) => {
      const m = matchMedia(query);
      m.addEventListener("change", again);
      return () => m.removeEventListener("change", again);
    },
    () => matchMedia(query).matches,
    () => false,
  );
}

/** The value after it has been still for a moment. */
export function useStill<T>(value: T, ms = 350) {
  const [still, set] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => set(value), ms);
    return () => clearTimeout(t);
  }, [value, ms]);
  return still;
}

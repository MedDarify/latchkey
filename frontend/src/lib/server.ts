import "server-only";
import type { HomePage, Town } from "@/lib/types";

const at = process.env.API_URL ?? "http://127.0.0.1:5100";

/** For the first picture of a page. When the back end is not there the page still comes, and asks again from the browser. */
async function ask<T>(path: string, seconds: number): Promise<T | null> {
  try {
    const r = await fetch(`${at}/api${path}`, { next: { revalidate: seconds }, signal: AbortSignal.timeout(2500) });
    if (r.ok) return (await r.json()) as T;
    if (r.status !== 404) console.error(`${path} answered ${r.status}`);
  } catch (e) {
    console.error(`${path} did not answer at ${at}:`, e instanceof Error ? e.message : e);
  }
  return null;
}
export const townsNow = async () => (await ask<Town[]>("/towns", 300)) ?? [];
export const homeNow = (id: string) => ask<HomePage>(`/homes/${encodeURIComponent(id)}`, 60);

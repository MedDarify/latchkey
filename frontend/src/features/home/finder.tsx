"use client";

import { useState } from "react";
import { SearchBar, WishBar } from "@/components/search-bar";

/** Two ways to look for a home: with menus, or with a sentence. */
export function Finder() {
  const [say, setSay] = useState(false);
  return (
    <div>
      <div className="mb-3 flex gap-1.5 text-sm" role="group" aria-label="How to search">
        {[false, true].map((v) => (
          <button key={String(v)} type="button" aria-pressed={say === v} onClick={() => setSay(v)} className="ring-focus rounded-full px-3.5 py-1.5 text-soft hover:text-ink aria-pressed:bg-zellige-soft aria-pressed:font-medium aria-pressed:text-zellige-ink">
            {v ? "Say it in your words" : "Choose"}
          </button>
        ))}
      </div>
      {say ? <WishBar /> : <SearchBar />}
    </div>
  );
}

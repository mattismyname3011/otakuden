"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { postsURL } from "@/lib/api";

/**
 * Searches as you type: 400 ms after the last key, the list updates.
 * Without JavaScript it is a normal form that loads /posts?q=…
 */
export function SearchBox({ initial }: { initial: string }) {
  const router = useRouter();
  const [q, setQ] = useState(initial);
  const first = useRef(true);

  useEffect(() => {
    if (first.current) {
      first.current = false;
      return;
    }
    const t = setTimeout(() => router.replace(postsURL("", q.trim(), 1), { scroll: false }), 400);
    return () => clearTimeout(t);
  }, [q, router]);

  return (
    <form
      action="/posts"
      method="get"
      role="search"
      onSubmit={(e) => {
        e.preventDefault();
        router.replace(postsURL("", q.trim(), 1), { scroll: false });
      }}
      className="flex min-w-0 flex-[0_1_320px] flex-col gap-1.5"
    >
      <label htmlFor="q" className="text-sm font-bold text-muted">
        Search posts
      </label>
      <input
        id="q"
        name="q"
        type="search"
        value={q}
        onChange={(e) => setQ(e.target.value)}
        placeholder="Try a series name…"
        className="rounded-full border-2 border-line2 bg-panel px-[18px] py-3.5 text-base text-paper"
      />
    </form>
  );
}

"use client";

import { usePathname, useSearchParams } from "next/navigation";
import { useEffect, useRef } from "react";

/**
 * Tells Go about each page view, for the admin Statistics page. It runs in the
 * browser so Go sees the visitor's real IP and browser, and can skip you while
 * you're logged in to the admin. Typing in the search box doesn't count.
 */
export function PageViewTracker() {
  const path = usePathname();
  const params = useSearchParams();
  const last = useRef<{ key: string; url: string } | null>(null);

  useEffect(() => {
    const p = new URLSearchParams(params.toString());
    p.delete("q");
    const key = path + "?" + p.toString();
    if (last.current?.key === key) return;

    const url = window.location.href;
    // First page: where the visitor came from. After that: the previous page.
    const referrer = last.current ? last.current.url : document.referrer;
    last.current = { key, url };

    const qs = params.toString();
    fetch("/api/track", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path: path + (qs ? `?${qs}` : ""), referrer }),
      keepalive: true,
    }).catch(() => {});
  }, [path, params]);

  return null;
}

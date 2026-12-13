"use client";

import { useState, type FormEvent } from "react";

/**
 * Newsletter sign-up. With JavaScript it posts to /api/subscribe and shows the
 * result in place; without it, the plain form post to /subscribe still works.
 */
export function SubscribeForm({ subscribed, error }: { subscribed: boolean; error: boolean }) {
  const [done, setDone] = useState(subscribed);
  const [msg, setMsg] = useState(error ? "That email doesn't look right — try again?" : "");
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const email = new FormData(e.currentTarget).get("email");
    setBusy(true);
    setMsg("");
    try {
      const res = await fetch("/api/subscribe", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email }),
      });
      const data = await res.json().catch(() => ({}));
      if (res.ok) setDone(true);
      else setMsg(data.error ?? "Something went wrong. Please try again.");
    } catch {
      setMsg("Couldn't reach the server. Please try again.");
    } finally {
      setBusy(false);
    }
  }

  if (done) {
    return (
      <p className="rounded-2xl bg-ink px-6 py-5 text-lg font-bold text-paper" role="status">
        You&apos;re in! Watch your inbox for the next Den drop.
      </p>
    );
  }
  return (
    <form action="/subscribe" method="post" onSubmit={onSubmit} className="flex flex-col gap-2">
      <label htmlFor="email" className="text-[15px] font-bold">
        Email address
      </label>
      <div className="flex flex-wrap gap-2.5">
        <input
          id="email"
          name="email"
          type="email"
          required
          autoComplete="email"
          placeholder="you@example.com"
          className="min-w-0 flex-[1_1_200px] rounded-full border-2 border-ink bg-white px-[18px] py-3.5 text-base text-ink"
        />
        <button
          type="submit"
          disabled={busy}
          className="cursor-pointer rounded-full bg-ink px-6 py-3.5 text-base font-bold text-paper disabled:opacity-60"
        >
          {busy ? "Subscribing…" : "Subscribe"}
        </button>
      </div>
      {msg && (
        <p className="text-[15px] font-bold" role="alert">
          {msg}
        </p>
      )}
    </form>
  );
}

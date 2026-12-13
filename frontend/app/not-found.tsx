import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = { title: "Page not found", robots: { index: false } };

export default function NotFound() {
  return (
    <section className="mx-auto flex max-w-[760px] flex-col items-center gap-6 px-6 py-32 text-center">
      <p className="font-display text-[96px] leading-none text-accent">404</p>
      <h1 className="font-display text-4xl font-normal">This page got isekai&apos;d.</h1>
      <p className="text-lg text-muted">It&apos;s off in another world somewhere. Let&apos;s get you back to the Den.</p>
      <Link href="/" className="rounded-full bg-accent px-7 py-4 font-bold text-ink">
        Back to home
      </Link>
    </section>
  );
}

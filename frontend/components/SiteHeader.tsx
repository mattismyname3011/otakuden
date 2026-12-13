import Link from "next/link";
import { followHref, type Site } from "@/lib/api";
import { LogoMark } from "./LogoMark";
import { NavLinks } from "./NavLinks";

export function SiteHeader({ site }: { site: Site }) {
  return (
    <header className="border-b border-line">
      <div className="mx-auto flex max-w-[1200px] flex-wrap items-center justify-between gap-4 px-6 py-5">
        <Link href="/" className="flex items-center gap-2.5 text-paper no-underline">
          <LogoMark className="h-10 w-10 text-lg" />
          <span className="font-display text-xl">My Otaku Den</span>
        </Link>
        <nav aria-label="Main" className="flex flex-wrap items-center gap-2">
          <NavLinks />
          <a
            href={followHref(site)}
            className="rounded-full bg-accent px-5 py-3 text-[15px] font-bold text-ink hover:bg-accent2"
          >
            Follow us
          </a>
        </nav>
      </div>
    </header>
  );
}

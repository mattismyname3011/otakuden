"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

// Highlights the link for the page you are on.
export function NavLinks() {
  const path = usePathname();
  const links = [
    { href: "/", label: "Home", active: path === "/" },
    { href: "/posts", label: "Posts", active: path.startsWith("/posts") },
    { href: "/#community", label: "Newsletter", active: false },
  ];
  return links.map((l) => (
    <Link
      key={l.label}
      href={l.href}
      aria-current={l.active ? "page" : undefined}
      className={`px-3.5 py-3 text-[15px] no-underline ${l.active ? "font-bold text-paper" : "text-muted hover:text-paper"}`}
    >
      {l.label}
    </Link>
  ));
}

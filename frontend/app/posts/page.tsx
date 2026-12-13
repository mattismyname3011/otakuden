import type { Metadata } from "next";
import Link from "next/link";
import { PostCard } from "@/components/PostCard";
import { SearchBox } from "@/components/SearchBox";
import { getPosts, postsURL } from "@/lib/api";

type SP = Promise<{ category?: string; q?: string; page?: string }>;

async function read(searchParams: SP) {
  const sp = await searchParams;
  return {
    category: (sp.category ?? "").trim(),
    q: (sp.q ?? "").trim().slice(0, 100),
    page: Math.max(1, Number.parseInt(sp.page ?? "1", 10) || 1),
  };
}

export async function generateMetadata({ searchParams }: { searchParams: SP }): Promise<Metadata> {
  const { category, q, page } = await read(searchParams);
  const data = await getPosts(category, q, page);
  const cat = data.categories.find((c) => c.slug === category);
  const title = (cat ? cat.name : "All posts") + (page > 1 ? ` (page ${page})` : "");
  const description = cat
    ? `${cat.name} from My Otaku Den.`
    : "Every review, pick and haul from My Otaku Den.";
  return {
    title,
    description,
    // Search results aren't pages Google should list; categories and pages are.
    alternates: { canonical: postsURL(category, "", page) },
    robots: q ? { index: false, follow: true } : undefined,
    openGraph: { title, description, url: postsURL(category, "", page) },
  };
}

export default async function Posts({ searchParams }: { searchParams: SP }) {
  const { category, q, page } = await read(searchParams);
  const d = await getPosts(category, q, page);

  return (
    <>
      <section className="mx-auto flex max-w-[1200px] flex-col gap-7 px-6 pb-6 pt-16">
        <div className="flex flex-wrap items-end justify-between gap-6">
          <div className="flex flex-col gap-2.5">
            <h1 className="font-display text-[clamp(40px,6vw,64px)] font-normal leading-[1.05]">All posts</h1>
            <p className="text-lg text-muted">Every review, pick and haul from the Den.</p>
          </div>
          <SearchBox initial={q} />
        </div>
      </section>
      <section className="mx-auto max-w-[1200px] px-6 pb-16">
        <nav aria-label="Filter by category" className="mb-8 flex flex-wrap gap-2.5">
          <FilterPill label="All" href={postsURL("", "", 1)} active={category === ""} />
          {d.categories.map((c) => (
            <FilterPill key={c.slug} label={c.name} href={postsURL(c.slug, "", 1)} active={category === c.slug} />
          ))}
        </nav>
        {d.posts.length === 0 ? (
          <p className="rounded-[18px] border border-dashed border-line2 p-10 text-center text-muted">
            {q ? `Nothing matches "${q}" yet.` : "No posts here yet."}
          </p>
        ) : (
          <div className="grid grid-cols-[repeat(auto-fill,minmax(300px,1fr))] gap-7">
            {d.posts.map((p) => (
              <PostCard key={p.slug} post={p} />
            ))}
          </div>
        )}
        {d.totalPages > 1 && (
          <nav aria-label="Pages" className="mt-14 flex justify-center gap-2">
            {d.page > 1 && (
              <Link
                href={postsURL(category, q, d.page - 1)}
                rel="prev"
                className="flex h-11 items-center rounded-xl border border-line2 px-[18px] font-bold text-paper"
              >
                ← Prev
              </Link>
            )}
            {Array.from({ length: d.totalPages }, (_, i) => i + 1).map((n) => (
              <Link
                key={n}
                href={postsURL(category, q, n)}
                aria-current={n === d.page ? "page" : undefined}
                className={`flex h-11 min-w-11 items-center justify-center rounded-xl font-bold ${
                  n === d.page ? "bg-accent text-ink" : "border border-line2 text-paper"
                }`}
              >
                {n}
              </Link>
            ))}
            {d.page < d.totalPages && (
              <Link
                href={postsURL(category, q, d.page + 1)}
                rel="next"
                className="flex h-11 items-center rounded-xl border border-line2 px-[18px] font-bold text-paper"
              >
                Next →
              </Link>
            )}
          </nav>
        )}
      </section>
    </>
  );
}

function FilterPill({ label, href, active }: { label: string; href: string; active: boolean }) {
  return (
    <Link
      href={href}
      scroll={false}
      aria-current={active ? "page" : undefined}
      className={`flex min-h-11 items-center rounded-full border-2 px-[18px] text-[15px] font-bold ${
        active ? "border-accent bg-accent text-ink" : "border-line2 text-muted hover:text-paper"
      }`}
    >
      {label}
    </Link>
  );
}

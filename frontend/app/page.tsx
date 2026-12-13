import type { Metadata } from "next";
import Link from "next/link";
import { HeroCards } from "@/components/HeroCards";
import { PostCard } from "@/components/PostCard";
import { SubscribeForm } from "@/components/SubscribeForm";
import { followHref, getFeaturedPosts, getSite, SITE_NAME, SITE_URL } from "@/lib/api";
import { toJsonLd } from "@/lib/jsonld";

export async function generateMetadata(): Promise<Metadata> {
  const site = await getSite();
  const description = site.heroText || "Reviews, recommendations, hauls and hot takes for anime and manga fans.";
  return {
    title: { absolute: `${SITE_NAME} — anime, manga & figures` },
    description,
    alternates: { canonical: "/" },
    openGraph: {
      title: SITE_NAME,
      description,
      url: "/",
      images: [site.heroImageFront || "/static/logo.png"],
    },
  };
}

const blurbs = [
  ["01", "Anime reviews", "Honest takes on what is airing now and the classics worth revisiting."],
  ["02", "Manga recommendations", "Hidden gems and must-reads, sorted by mood and genre."],
  ["03", "Figure & merch hauls", "Unboxings, shelf tours and what is actually worth the money."],
  ["04", "Seasonal watchlists", "Our picks each season so you know what to start first."],
  ["05", "News & announcements", "Trailers, sequels and release dates, rounded up quickly."],
  ["06", "Memes & fan culture", "The jokes, debates and moments only fellow fans will get."],
];

export default async function Home({ searchParams }: { searchParams: Promise<Record<string, string>> }) {
  const [site, latest, sp] = await Promise.all([getSite(), getFeaturedPosts(), searchParams]);

  // Tells Google the site's name and where its social profiles are.
  const jsonLd = {
    "@context": "https://schema.org",
    "@type": "WebSite",
    name: SITE_NAME,
    url: SITE_URL + "/",
    logo: SITE_URL + "/static/logo.png",
    sameAs: site.social.map((l) => l.url),
  };

  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: toJsonLd(jsonLd) }} />
      <section className="mx-auto flex max-w-[1200px] flex-wrap items-center gap-14 px-6 pb-20 pt-24">
        <div className="flex min-w-0 flex-[999_1_520px] flex-col gap-6">
          <p className="text-sm font-bold uppercase tracking-[0.12em] text-sun">Anime · Manga · Figures · Culture</p>
          <h1 className="font-display text-[clamp(44px,7vw,84px)] font-normal leading-[1.02]">{site.heroTitle}</h1>
          {site.heroText && <p className="max-w-[560px] text-xl leading-relaxed text-muted">{site.heroText}</p>}
          <div className="flex flex-wrap gap-3">
            <a
              href={followHref(site)}
              className="rounded-full bg-accent px-7 py-4 text-[17px] font-bold text-ink hover:bg-accent2"
            >
              Join the Den
            </a>
            <Link
              href="/posts"
              className="rounded-full border-2 border-line2 px-[26px] py-3.5 text-[17px] font-bold text-paper hover:border-muted"
            >
              See latest posts
            </Link>
          </div>
        </div>
        <HeroCards site={site} />
      </section>

      <section id="posts" className="border-y border-line bg-panel">
        <div className="mx-auto flex max-w-[1200px] flex-col gap-10 px-6 py-[88px]">
          <div className="flex max-w-[640px] flex-col gap-3">
            <h2 className="font-display text-[44px] font-normal leading-tight">What we post</h2>
            <p className="text-lg leading-relaxed text-muted">
              Something for every kind of fan, from first-timers to collectors with a shelf problem.
            </p>
          </div>
          <div className="grid grid-cols-[repeat(auto-fit,minmax(240px,1fr))] gap-5">
            {blurbs.map(([num, title, text]) => (
              <div key={num} className="flex flex-col gap-3 rounded-[20px] border border-line bg-card p-7">
                <span className="font-display text-[15px] text-accent">{num}</span>
                <h3 className="text-[22px] font-bold">{title}</h3>
                <p className="text-base leading-normal text-muted">{text}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      <section id="latest" className="mx-auto flex max-w-[1200px] flex-col gap-10 px-6 py-[88px]">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <h2 className="font-display text-[44px] font-normal leading-tight">Fresh from the Den</h2>
          <Link href="/posts" className="py-3 text-base font-bold text-accent hover:text-accent2">
            View all posts →
          </Link>
        </div>
        {latest.length === 0 ? (
          <p className="rounded-[18px] border border-dashed border-line2 p-10 text-center text-muted">
            No posts yet — the first one is coming soon.
          </p>
        ) : (
          <div className="grid grid-cols-[repeat(auto-fit,minmax(300px,1fr))] gap-6">
            {latest.map((p) => (
              <PostCard key={p.slug} post={p} />
            ))}
          </div>
        )}
      </section>

      <section id="community" className="mx-auto max-w-[1200px] px-6 pb-[88px]">
        <div className="flex flex-wrap items-center justify-between gap-10 rounded-[28px] bg-accent px-12 py-14 text-ink">
          <div className="flex min-w-0 flex-[999_1_420px] flex-col gap-3">
            <h2 className="font-display text-[40px] font-normal leading-tight">Get the weekly Den drop</h2>
            <p className="text-lg leading-normal">
              New episodes worth watching, manga worth reading and figures worth saving up for — once a week, no spam.
            </p>
          </div>
          <div className="min-w-0 flex-[1_1_340px]">
            <SubscribeForm subscribed={sp.subscribed === "1"} error={sp.subscribe_error === "1"} />
          </div>
        </div>
      </section>

      {site.social.length > 0 && (
        <section id="follow" className="border-t border-line bg-panel">
          <div className="mx-auto flex max-w-[1200px] flex-col items-center gap-8 px-6 py-[88px] text-center">
            <h2 className="font-display text-[44px] font-normal leading-tight">Find us everywhere</h2>
            <p className="text-lg text-muted">Follow My Otaku Den on your favourite platform.</p>
            <div className="flex flex-wrap justify-center gap-3.5">
              {/* Change these in the admin area under Social links. */}
              {site.social.map((l) => (
                <a
                  key={l.url + l.name}
                  href={l.url}
                  rel="noopener"
                  className="rounded-full border-2 border-line2 px-[22px] py-3.5 font-bold text-paper hover:border-accent"
                >
                  {l.name}
                </a>
              ))}
            </div>
          </div>
        </section>
      )}
    </>
  );
}


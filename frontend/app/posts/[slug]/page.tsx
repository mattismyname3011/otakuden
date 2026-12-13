import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { LogoMark } from "@/components/LogoMark";
import { PostThumb } from "@/components/PostCard";
import { getPost, SITE_NAME, SITE_URL } from "@/lib/api";
import { toJsonLd } from "@/lib/jsonld";

type Params = Promise<{ slug: string }>;

export async function generateMetadata({ params }: { params: Params }): Promise<Metadata> {
  const post = await getPost((await params).slug);
  if (!post) return { title: "Page not found" };
  const url = `/posts/${post.slug}`;
  return {
    title: post.title,
    description: post.summary || undefined,
    alternates: { canonical: url },
    openGraph: {
      type: "article",
      title: post.title,
      description: post.summary || undefined,
      url,
      images: post.coverUrl ? [post.coverUrl] : undefined,
      publishedTime: post.publishedAt ?? undefined,
      modifiedTime: post.updatedAt,
      section: post.category || undefined,
    },
    twitter: { card: post.coverUrl ? "summary_large_image" : "summary", title: post.title },
  };
}

export default async function PostPage({ params }: { params: Params }) {
  const post = await getPost((await params).slug);
  if (!post) notFound();

  const url = `${SITE_URL}/posts/${post.slug}`;
  // Structured data: lets Google show the date, image and score in results.
  const jsonLd = {
    "@context": "https://schema.org",
    "@type": "BlogPosting",
    headline: post.title,
    description: post.summary || undefined,
    image: post.coverUrl ? [new URL(post.coverUrl, SITE_URL).toString()] : undefined,
    datePublished: post.publishedAt ?? undefined,
    dateModified: post.updatedAt,
    articleSection: post.category || undefined,
    mainEntityOfPage: url,
    author: { "@type": "Organization", name: SITE_NAME, url: SITE_URL + "/" },
    publisher: {
      "@type": "Organization",
      name: SITE_NAME,
      url: SITE_URL + "/",
      logo: { "@type": "ImageObject", url: SITE_URL + "/static/logo.png" },
    },
  };
  const shareText = encodeURIComponent(post.title);
  const shareUrl = encodeURIComponent(url);

  return (
    <>
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: toJsonLd(jsonLd) }} />
      <article>
        <header className="mx-auto flex max-w-[760px] flex-col gap-6 px-6 pb-8 pt-14">
          <nav aria-label="Breadcrumb" className="flex flex-wrap gap-2 text-sm text-faint">
            <Link href="/posts" className="text-muted hover:text-paper">
              Posts
            </Link>
            {post.category && (
              <>
                <span aria-hidden="true">/</span>
                <Link href={`/posts?category=${encodeURIComponent(post.categorySlug)}`} className="hover:text-paper">
                  {post.category}
                </Link>
              </>
            )}
          </nav>
          {post.category && (
            <span className="self-start rounded-full bg-sun px-3 py-1.5 text-[13px] font-bold uppercase tracking-[0.08em] text-ink">
              {post.category}
            </span>
          )}
          <h1 className="font-display text-[clamp(34px,5vw,52px)] font-normal leading-[1.1]">{post.title}</h1>
          {post.summary && <p className="text-xl leading-normal text-muted">{post.summary}</p>}
          <div className="flex items-center gap-3 text-[15px] text-faint">
            <LogoMark className="h-10 w-10 rounded-full" />
            <span>
              {post.publishedAt ? <time dateTime={post.publishedAt}>{post.date}</time> : post.date} · {post.readMin}{" "}
              min read
            </span>
          </div>
        </header>
        {post.coverUrl && (
          <div className="mx-auto max-w-[1000px] px-6">
            <img src={post.coverUrl} alt="" className="aspect-video w-full rounded-3xl object-cover" />
          </div>
        )}
        <div className="mx-auto flex max-w-[760px] flex-col gap-8 px-6 py-12">
          {/* Go turns the Markdown into HTML and doesn't allow raw HTML in posts. */}
          <div className="post-body" dangerouslySetInnerHTML={{ __html: post.bodyHtml }} />
          {post.score !== null && (
            <div className="flex flex-wrap items-center gap-6 rounded-[20px] border-2 border-accent p-7">
              <div className="flex h-24 w-24 flex-col items-center justify-center rounded-[20px] bg-accent text-ink">
                <span className="font-display text-[34px] leading-none">{post.score}</span>
                <span className="text-[13px] font-bold">/ 10</span>
              </div>
              <div className="flex flex-col gap-1.5">
                <span className="text-sm font-bold uppercase tracking-[0.08em] text-sun">The verdict</span>
                <span className="text-lg">Our score for this one.</span>
              </div>
            </div>
          )}
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="mr-1 text-[15px] text-faint">Share:</span>
            <a
              href={`https://twitter.com/intent/tweet?text=${shareText}&url=${shareUrl}`}
              rel="noopener"
              target="_blank"
              className="rounded-full border border-line2 px-4 py-2.5 text-[15px] text-paper"
            >
              X / Twitter
            </a>
            <a
              href={`https://wa.me/?text=${shareText}%20${shareUrl}`}
              rel="noopener"
              target="_blank"
              className="rounded-full border border-line2 px-4 py-2.5 text-[15px] text-paper"
            >
              WhatsApp
            </a>
          </div>
        </div>
      </article>
      {post.related.length > 0 && (
        <section className="border-t border-line bg-panel">
          <div className="mx-auto flex max-w-[1200px] flex-col gap-7 px-6 py-16">
            <h2 className="font-display text-[32px] font-normal">Keep reading</h2>
            <div className="grid grid-cols-[repeat(auto-fit,minmax(280px,1fr))] gap-6">
              {post.related.map((p) => (
                <Link key={p.slug} href={`/posts/${p.slug}`} className="group flex flex-col gap-2.5 text-paper">
                  <PostThumb post={p} ratio="aspect-[16/10]" />
                  <span className="text-[13px] font-bold uppercase tracking-[0.08em] text-sun">{p.category}</span>
                  <span className="text-[19px] font-bold group-hover:text-accent2">{p.title}</span>
                </Link>
              ))}
            </div>
          </div>
        </section>
      )}
    </>
  );
}

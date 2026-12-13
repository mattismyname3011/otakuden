import { cache } from "react";

// The Go backend. Pages are rendered on the server, which asks Go directly.
const API_URL = process.env.API_URL ?? "http://localhost:8080";

/** The site's public address, used for links in SEO tags and the sitemap. */
export const SITE_URL = (process.env.SITE_URL ?? "http://localhost:8080").replace(/\/$/, "");
export const SITE_NAME = "My Otaku Den";

export type SocialLink = { name: string; url: string };

export type Site = {
  heroTitle: string;
  heroText: string;
  footerText: string;
  contactEmail: string;
  heroImageFront: string;
  heroImageBack: string;
  heroTextColor: string; // "#rrggbb", or "" for automatic
  social: SocialLink[];
};

export type PostCard = {
  title: string;
  slug: string;
  summary: string;
  coverUrl: string;
  category: string;
  categorySlug: string;
  date: string;
  publishedAt: string | null;
  readMin: number;
};

export type Category = { name: string; slug: string };

export type PostList = {
  posts: PostCard[];
  categories: Category[];
  page: number;
  totalPages: number;
};

export type Post = PostCard & {
  bodyHtml: string; // Markdown already turned into safe HTML by Go
  score: number | null;
  updatedAt: string;
  related: PostCard[];
};

export type SitemapEntry = { slug: string; updatedAt: string };

/** get fetches JSON from Go. Returns null for "not found". */
async function get<T>(path: string): Promise<T | null> {
  // no-store: always show what the admin saved, never a stale copy.
  const res = await fetch(API_URL + path, { cache: "no-store" });
  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`API ${path} answered ${res.status}`);
  return res.json() as Promise<T>;
}

// cache(): a page and its SEO tags share one request instead of two.
export const getSite = cache(async (): Promise<Site> => (await get<Site>("/api/site"))!);

export const getFeaturedPosts = cache(
  async (): Promise<PostCard[]> => (await get<PostCard[]>("/api/posts/featured")) ?? [],
);

export const getPosts = cache(async (category: string, q: string, page: number): Promise<PostList> => {
  const params = new URLSearchParams();
  if (category) params.set("category", category);
  if (q) params.set("q", q);
  if (page > 1) params.set("page", String(page));
  const qs = params.toString();
  return (await get<PostList>("/api/posts" + (qs ? `?${qs}` : "")))!;
});

export const getPost = cache(
  async (slug: string): Promise<Post | null> => get<Post>(`/api/posts/${encodeURIComponent(slug)}`),
);

export const getSitemap = async (): Promise<SitemapEntry[]> =>
  (await get<SitemapEntry[]>("/api/sitemap")) ?? [];

/** postsURL builds a link to the post list with filters. */
export function postsURL(category: string, q: string, page: number): string {
  const params = new URLSearchParams();
  if (category) params.set("category", category);
  if (q) params.set("q", q);
  if (page > 1) params.set("page", String(page));
  const qs = params.toString();
  return qs ? `/posts?${qs}` : "/posts";
}

/** followHref: the social links on the home page, or the newsletter if there are none. */
export function followHref(site: Site): string {
  return site.social.length > 0 ? "/#follow" : "/#community";
}

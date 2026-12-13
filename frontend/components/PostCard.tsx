import Link from "next/link";
import type { PostCard as Post } from "@/lib/api";

/** PostThumb shows the cover image, or a tinted box when there is none. */
export function PostThumb({ post, ratio }: { post: Post; ratio: string }) {
  if (post.coverUrl) {
    return (
      <img
        src={post.coverUrl}
        alt=""
        loading="lazy"
        className={`w-full rounded-[18px] border border-line object-cover ${ratio}`}
      />
    );
  }
  return (
    <div className={`flex w-full items-end rounded-[18px] border border-line bg-card p-4 ${ratio}`}>
      <span className="font-display text-[15px] text-faint">{post.category}</span>
    </div>
  );
}

export function PostCard({ post }: { post: Post }) {
  return (
    <Link href={`/posts/${post.slug}`} className="group flex flex-col gap-3 text-paper no-underline">
      <PostThumb post={post} ratio="aspect-[4/3]" />
      {post.category && (
        <span className="text-[13px] font-bold uppercase tracking-[0.08em] text-sun">{post.category}</span>
      )}
      <span className="text-[21px] font-bold leading-snug group-hover:text-accent2">{post.title}</span>
      {post.summary && <span className="text-base leading-normal text-muted">{post.summary}</span>}
      <span className="text-sm text-faint">
        {post.date} · {post.readMin} min read
      </span>
    </Link>
  );
}

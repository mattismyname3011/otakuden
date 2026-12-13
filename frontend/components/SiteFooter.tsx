import type { Site } from "@/lib/api";

export function SiteFooter({ site }: { site: Site }) {
  return (
    <footer className="border-t border-line">
      <div className="mx-auto flex max-w-[1200px] flex-wrap justify-between gap-4 px-6 py-8 text-sm text-faint">
        {site.footerText && <span>{site.footerText}</span>}
        {site.social.length > 0 && (
          <nav aria-label="Social media" className="flex flex-wrap gap-x-4 gap-y-1">
            {site.social.map((l) => (
              <a key={l.url + l.name} href={l.url} rel="noopener" className="text-muted hover:text-paper">
                {l.name}
              </a>
            ))}
          </nav>
        )}
        {site.contactEmail && (
          <span>
            Contact:{" "}
            <a href={`mailto:${site.contactEmail}`} className="text-muted hover:text-paper">
              {site.contactEmail}
            </a>
          </span>
        )}
      </div>
    </footer>
  );
}

/** JSON for a <script type="application/ld+json"> tag; "<" is escaped so text can't close the tag. */
export function toJsonLd(v: unknown): string {
  return JSON.stringify(v).replace(/</g, "\\u003c");
}

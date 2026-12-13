import type { Metadata } from "next";
import { Suspense } from "react";
import { PageViewTracker } from "@/components/PageViewTracker";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { getSite, SITE_NAME, SITE_URL } from "@/lib/api";
import "./globals.css";

// Every page shows live data from Go, so pages are rendered on each request.
export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: { default: `${SITE_NAME} — anime, manga & figures`, template: `%s — ${SITE_NAME}` },
  description: "Reviews, recommendations, hauls and hot takes for anime and manga fans.",
  applicationName: SITE_NAME,
  icons: {
    icon: [
      { url: "/favicon.ico", sizes: "48x48" },
      { url: "/static/favicon-32.png", type: "image/png", sizes: "32x32" },
      { url: "/static/icon-192.png", type: "image/png", sizes: "192x192" },
    ],
    apple: "/static/apple-touch-icon.png",
  },
  // The full logo is the picture shown when a page without its own image is shared.
  openGraph: {
    siteName: SITE_NAME,
    type: "website",
    locale: "en_US",
    images: [{ url: "/static/logo.png", width: 1200, height: 1200, alt: SITE_NAME }],
  },
  twitter: { card: "summary_large_image" },
};

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const site = await getSite();
  return (
    <html lang="en">
      <head>
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link rel="preconnect" href="https://fonts.gstatic.com" crossOrigin="" />
        <link
          rel="stylesheet"
          href="https://fonts.googleapis.com/css2?family=Dela+Gothic+One&family=Space+Grotesk:wght@400;500;700&display=swap"
        />
      </head>
      <body className="min-h-screen bg-ink font-sans text-paper antialiased">
        <SiteHeader site={site} />
        <main>{children}</main>
        <SiteFooter site={site} />
        <Suspense>
          <PageViewTracker />
        </Suspense>
      </body>
    </html>
  );
}

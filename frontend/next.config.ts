import type { NextConfig } from "next";

// Where the Go backend runs. In Docker this is the "app" service.
const apiURL = process.env.API_URL ?? "http://localhost:8080";
const dev = process.env.NODE_ENV !== "production";

// Same rules as the Go admin pages, except that Next.js needs inline
// scripts to start the page (and eval while developing).
const csp = [
  "default-src 'self'",
  "img-src 'self' https: data:",
  "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
  "font-src https://fonts.gstatic.com",
  `script-src 'self' 'unsafe-inline'${dev ? " 'unsafe-eval'" : ""}`,
  "connect-src 'self'",
  "frame-ancestors 'none'",
  "base-uri 'self'",
  "form-action 'self'",
].join("; ");

const config: NextConfig = {
  output: "standalone", // small self-contained server for the Docker image
  poweredByHeader: false,
  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          { key: "Content-Security-Policy", value: csp },
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "X-Frame-Options", value: "DENY" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
        ],
      },
    ];
  },
  // Only used when running `npm run dev` on its own: send these paths to Go.
  // In Docker, Caddy sends them to Go before they ever reach Next.js.
  async rewrites() {
    return ["/api/:path*", "/uploads/:path*", "/static/:path*", "/subscribe"].map((source) => ({
      source,
      destination: `${apiURL}${source}`,
    }));
  },
};

export default config;

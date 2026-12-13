import type { Site } from "@/lib/api";

/**
 * The two tilted cards next to the home page headline. Pictures and the
 * text colour are set by the admin under Settings → Home page cards.
 */
export function HeroCards({ site }: { site: Site }) {
  const color = site.heroTextColor ? { color: site.heroTextColor } : undefined;
  return (
    <div className="relative h-[420px] min-w-0 flex-[1_1_360px]" aria-hidden="true">
      {site.heroImageBack ? (
        <img
          src={site.heroImageBack}
          alt=""
          className="absolute right-0 top-0 h-[78%] w-[78%] rotate-[4deg] rounded-3xl border-2 border-line bg-card object-cover"
        />
      ) : (
        <div className="absolute right-0 top-0 h-[78%] w-[78%] rotate-[4deg] rounded-3xl border-2 border-line bg-card" />
      )}
      {site.heroImageFront ? (
        <div
          className="absolute bottom-0 left-0 h-[82%] w-[82%] -rotate-3 overflow-hidden rounded-3xl bg-sun text-white"
          style={color}
        >
          <img src={site.heroImageFront} alt="" className="absolute inset-0 h-full w-full object-cover" />
          {/* Dark fade so the text stays readable on any picture. */}
          <div className="absolute inset-0 bg-gradient-to-t from-black/85 via-black/40 to-black/20" />
          <div className="relative flex h-full flex-col justify-between p-8 [text-shadow:0_2px_8px_rgba(0,0,0,0.6)]">
            <WelcomeContent />
          </div>
        </div>
      ) : (
        <div
          className="absolute bottom-0 left-0 flex h-[82%] w-[82%] -rotate-3 flex-col justify-between rounded-3xl bg-sun p-8 text-ink"
          style={color}
        >
          <WelcomeContent />
        </div>
      )}
    </div>
  );
}

function WelcomeContent() {
  return (
    <>
      <svg
        width="56"
        height="56"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
        className="drop-shadow-[0_2px_6px_rgba(0,0,0,0.35)]"
      >
        <path d="M3 10.5 12 4l9 6.5" />
        <path d="M5 9.5V20h14V9.5" />
        <path d="M10 20v-5h4v5" />
      </svg>
      <div className="flex flex-col gap-2">
        <p className="font-display text-[40px] leading-none">ようこそ</p>
        <p className="text-lg font-medium">Welcome to the Den — come in, the kettle&apos;s on.</p>
      </div>
    </>
  );
}

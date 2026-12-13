/** The cave-and-character logo, without the "MOD" text. */
export function LogoMark({ className = "" }: { className?: string }) {
  return (
    <img
      src="/static/logo-mark.png"
      alt=""
      aria-hidden="true"
      width={40}
      height={40}
      className={`shrink-0 object-cover ${className.includes("rounded-") ? "" : "rounded-[10px]"} ${className}`}
    />
  );
}

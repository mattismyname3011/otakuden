export function LogoMark({ className = "" }: { className?: string }) {
  return (
    <span
      className={`flex items-center justify-center rounded-[10px] bg-accent font-display text-ink ${className}`}
      aria-hidden="true"
    >
      OD
    </span>
  );
}

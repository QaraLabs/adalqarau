import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

/**
 * AdalQarau mark: two opposing frame corners around one square cell. The
 * analyst brings a record into focus for review; the frame decides nothing.
 * Mirrors `branding/icon.svg`, but draws with theme tokens so it inverts with
 * light and dark mode.
 */
export function BrandMark({ className, ...props }: ComponentProps<"svg">) {
  return (
    <svg
      viewBox="0 0 64 64"
      aria-hidden="true"
      className={cn("shrink-0", className)}
      {...props}
    >
      <rect width="64" height="64" rx="14" className="fill-foreground" />
      <path
        d="M12 12H32V20H20V32H12ZM52 52H32V44H44V32H52ZM28 28H36V36H28Z"
        className="fill-background"
      />
    </svg>
  );
}

/** Mark and wordmark, as used in page headers and footers. */
export function BrandLockup({
  className,
  markClassName,
}: {
  className?: string;
  markClassName?: string;
}) {
  return (
    <span className={cn("flex min-w-0 items-center gap-2", className)}>
      <BrandMark className={cn("size-7", markClassName)} />
      <span className="truncate font-semibold tracking-tight">AdalQarau</span>
    </span>
  );
}

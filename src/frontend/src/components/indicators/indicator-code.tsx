import { cn } from "@/lib/utils";

/**
 * An indicator's catalog number as a small fixed-width tile. It sits before
 * the indicator's name everywhere, so the same number always points to the
 * same indicator. Counts belong at the end of the row, never in this slot.
 */
export function IndicatorCode({
  code,
  className,
}: {
  code: number;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex h-5 min-w-6 shrink-0 items-center justify-center rounded-sm border bg-muted px-1 font-mono text-xs leading-none text-muted-foreground tabular-nums",
        className,
      )}
    >
      {code}
    </span>
  );
}

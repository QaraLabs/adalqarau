import { Slider } from "@/components/ui/slider";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

/** Year labels shown under the track before they start to collide. */
const MAX_TICK_LABELS = 8;

/**
 * Picks one financial year by dragging a handle along the available years.
 * `years` is a contiguous range, oldest first, so every slider step is a year.
 */
export function YearScrubber({
  id,
  years,
  value,
  onChange,
  className,
}: {
  id: string;
  years: readonly number[];
  value: number;
  onChange: (year: number) => void;
  className?: string;
}) {
  const first = years[0] ?? value;
  const last = years.at(-1) ?? value;
  const labelStep = Math.ceil(years.length / MAX_TICK_LABELS);

  return (
    <div className={cn("flex min-w-0 flex-col gap-2", className)}>
      <div className="flex items-baseline justify-between gap-3 text-sm">
        <span id={id} className="text-muted-foreground">
          {m.visualization_year_label()}
        </span>
        <span className="font-medium tabular-nums">{value}</span>
      </div>
      {last > first ? (
        <>
          <Slider
            aria-labelledby={id}
            min={first}
            max={last}
            step={1}
            value={[value]}
            onValueChange={([next]) => {
              if (next != null && next !== value) onChange(next);
            }}
          />
          {/* The thumb travels the track inset by its own half width, so the
              labels use the same inset to stay under their stops. */}
          <div
            aria-hidden="true"
            className="relative mx-2 h-4 text-xs text-muted-foreground tabular-nums"
          >
            {years.map((year, index) =>
              (years.length - 1 - index) % labelStep === 0 ? (
                <span
                  key={year}
                  className={cn(
                    "absolute -translate-x-1/2 whitespace-nowrap",
                    year === value && "font-medium text-foreground",
                  )}
                  style={{ left: `${(index / (years.length - 1)) * 100}%` }}
                >
                  {year}
                </span>
              ) : null,
            )}
          </div>
        </>
      ) : null}
    </div>
  );
}

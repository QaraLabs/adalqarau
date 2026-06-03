import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

interface IndicatorFiltersPanelProps extends ComponentProps<"div"> {}

export function IndicatorFiltersPanel({
  className,
  ...props
}: IndicatorFiltersPanelProps) {
  return (
    <div
      className={cn(
        "surface-panel overflow-visible rounded-xl border border-border/70 px-4 py-4 sm:px-5 sm:py-5",
        className,
      )}
      {...props}
    />
  );
}

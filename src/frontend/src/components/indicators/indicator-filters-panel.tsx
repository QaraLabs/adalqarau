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
        "surface-panel overflow-visible rounded-xl border border-border/70 px-5 py-5 sm:px-6 sm:py-6",
        className,
      )}
      {...props}
    />
  );
}

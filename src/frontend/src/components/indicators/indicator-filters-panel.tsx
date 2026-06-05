import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

interface IndicatorFiltersPanelProps extends ComponentProps<"div"> {}

export function IndicatorFiltersPanel({
  className,
  ...props
}: IndicatorFiltersPanelProps) {
  return <div className={cn("overflow-visible", className)} {...props} />;
}

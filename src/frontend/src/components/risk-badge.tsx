import type { ReactNode } from "react";
import { Progress } from "@/components/ui/progress";
import { cn } from "@/lib/utils";

type RiskTone = "default" | "low" | "medium" | "high";

interface RiskBadgeProps {
  tone?: RiskTone;
  className?: string;
  children: ReactNode;
}

interface RiskProgressProps {
  value: number;
}

/**
 * Risk level as a colored dot plus text. The tint stays on the dot and the
 * text so a table of scores reads as data, not as a wall of colored pills.
 */
function RiskBadge({ tone = "default", className, children }: RiskBadgeProps) {
  const toneClassName = {
    default: "text-muted-foreground before:bg-muted-foreground/60",
    low: "text-emerald-700 before:bg-emerald-500 dark:text-emerald-400",
    medium: "text-amber-700 before:bg-amber-500 dark:text-amber-400",
    high: "text-red-700 before:bg-red-500 dark:text-red-400",
  }[tone];

  return (
    <span
      data-risk-tone={tone}
      className={cn(
        "inline-flex h-5 w-fit shrink-0 items-center gap-1.5 text-xs font-medium whitespace-nowrap tabular-nums before:size-1.5 before:shrink-0 before:rounded-full before:content-['']",
        toneClassName,
        className,
      )}
    >
      {children}
    </span>
  );
}

function RiskProgress({ value }: RiskProgressProps) {
  return <Progress value={Math.min(100, Math.max(0, value))} />;
}

export { RiskBadge, RiskProgress };

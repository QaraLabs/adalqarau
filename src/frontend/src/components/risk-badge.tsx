import type { ReactNode } from "react";
import { Badge } from "@/components/ui/badge";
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

function RiskBadge({ tone = "default", className, children }: RiskBadgeProps) {
  const toneClassName = {
    default: "border-border bg-muted text-muted-foreground",
    low: "border-emerald-500/25 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300",
    medium:
      "border-amber-500/25 bg-amber-500/10 text-amber-700 dark:text-amber-300",
    high: "border-red-500/25 bg-red-500/10 text-red-700 dark:text-red-300",
  }[tone];

  return (
    <Badge
      variant="outline"
      data-risk-tone={tone}
      className={cn("gap-2 font-medium", toneClassName, className)}
    >
      {children}
    </Badge>
  );
}

function RiskProgress({ value }: RiskProgressProps) {
  return <Progress value={Math.min(100, Math.max(0, value))} />;
}

export { RiskBadge, RiskProgress };

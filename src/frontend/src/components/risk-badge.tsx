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
  const variant = tone === "default" ? "outline" : "secondary";

  return (
    <Badge
      variant={variant}
      data-risk-tone={tone}
      className={cn("gap-2", className)}
    >
      {children}
    </Badge>
  );
}

function RiskProgress({ value }: RiskProgressProps) {
  return <Progress value={Math.min(100, Math.max(0, value))} />;
}

export { RiskBadge, RiskProgress };

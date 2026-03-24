import { AlertTriangle, ShieldAlert, ShieldCheck } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import { RiskLevel } from "@/shared/api/company-indicators";

const LEVEL_STYLES: Record<
  number,
  {
    label: string;
    badgeClass: string;
    iconClass: string;
    Icon: typeof ShieldCheck;
  }
> = {
  [RiskLevel.UNSPECIFIED]: {
    label: "Не определен",
    badgeClass: "border-border/70 bg-muted text-muted-foreground",
    iconClass: "text-muted-foreground",
    Icon: ShieldCheck,
  },
  [RiskLevel.LOW]: {
    label: "Низкий риск",
    badgeClass: "border-emerald-200 bg-emerald-50 text-emerald-700",
    iconClass: "text-emerald-600",
    Icon: ShieldCheck,
  },
  [RiskLevel.MEDIUM]: {
    label: "Средний риск",
    badgeClass: "border-amber-200 bg-amber-50 text-amber-700",
    iconClass: "text-amber-600",
    Icon: AlertTriangle,
  },
  [RiskLevel.HIGH]: {
    label: "Высокий риск",
    badgeClass: "border-rose-200 bg-rose-50 text-rose-700",
    iconClass: "text-rose-600",
    Icon: ShieldAlert,
  },
};

type RiskScoreProps = {
  score?: number | null;
  level?: RiskLevel;
  showLabel?: boolean;
  className?: string;
};

export function RiskScore({
  score,
  level = RiskLevel.UNSPECIFIED,
  showLabel = true,
  className,
}: RiskScoreProps) {
  const resolved = LEVEL_STYLES[level] ?? LEVEL_STYLES[RiskLevel.UNSPECIFIED];
  const Icon = resolved.Icon;

  return (
    <Badge
      variant="outline"
      className={cn(
        "inline-flex items-center gap-2 rounded-full px-2.5 py-1 text-xs font-semibold",
        resolved.badgeClass,
        className,
      )}
    >
      <Icon className={cn("h-3.5 w-3.5", resolved.iconClass)} />
      <span>{score ?? 0}</span>
      {showLabel ? (
        <span className="hidden sm:inline">{resolved.label}</span>
      ) : null}
    </Badge>
  );
}

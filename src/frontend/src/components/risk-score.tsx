import { AlertTriangle, ShieldAlert, ShieldCheck } from "lucide-react";
import { RiskBadge } from "@/components/risk-badge";
import { RiskLevel } from "@/lib/api/company-indicators";
import { m } from "@/paraglide/messages.js";

const LABELS: Record<RiskLevel, () => string> = {
  [RiskLevel.UNSPECIFIED]: m.suspicious_contracts_undefined_risk,
  [RiskLevel.LOW]: m.risk_score_low,
  [RiskLevel.MEDIUM]: m.risk_score_medium,
  [RiskLevel.HIGH]: m.risk_score_high,
};

const LEVEL_STYLES: Record<
  number,
  {
    tone: "default" | "low" | "medium" | "high";
    Icon: typeof ShieldCheck;
  }
> = {
  [RiskLevel.UNSPECIFIED]: {
    tone: "default",
    Icon: ShieldCheck,
  },
  [RiskLevel.LOW]: {
    tone: "low",
    Icon: ShieldCheck,
  },
  [RiskLevel.MEDIUM]: {
    tone: "medium",
    Icon: AlertTriangle,
  },
  [RiskLevel.HIGH]: {
    tone: "high",
    Icon: ShieldAlert,
  },
};

type RiskScoreProps = {
  score?: number | null;
  level?: RiskLevel;
  display?: "full" | "compact";
  className?: string;
};

export function RiskScore({
  score,
  level = RiskLevel.UNSPECIFIED,
  display = "full",
  className,
}: RiskScoreProps) {
  const resolved = LEVEL_STYLES[level] ?? LEVEL_STYLES[RiskLevel.UNSPECIFIED];
  const Icon = resolved.Icon;
  const label = (LABELS[level] ?? LABELS[RiskLevel.UNSPECIFIED])();

  return (
    <RiskBadge tone={resolved.tone} className={className}>
      <Icon data-icon="inline-start" className="shrink-0" />
      <span>{score ?? 0}</span>
      {display === "full" ? (
        <span className="hidden sm:inline">{label}</span>
      ) : null}
    </RiskBadge>
  );
}

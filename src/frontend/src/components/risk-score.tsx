import {
  AlertTriangle,
  CircleHelp,
  ShieldAlert,
  ShieldCheck,
} from "lucide-react";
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
    Icon: CircleHelp,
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
  level?: RiskLevel | string;
  display?: "full" | "compact";
  className?: string;
};

export function RiskScore({
  score,
  level = RiskLevel.UNSPECIFIED,
  display = "full",
  className,
}: RiskScoreProps) {
  const normalizedLevel =
    typeof level === "string"
      ? ((
          {
            low: RiskLevel.LOW,
            medium: RiskLevel.MEDIUM,
            high: RiskLevel.HIGH,
          } as const
        )[level.toLowerCase()] ?? RiskLevel.UNSPECIFIED)
      : (level ?? RiskLevel.UNSPECIFIED);
  const resolved =
    LEVEL_STYLES[normalizedLevel] ?? LEVEL_STYLES[RiskLevel.UNSPECIFIED];
  const Icon = resolved.Icon;
  const label = (LABELS[normalizedLevel] ?? LABELS[RiskLevel.UNSPECIFIED])();

  return (
    <RiskBadge tone={resolved.tone} className={className}>
      <Icon data-icon="inline-start" className="shrink-0" />
      <span>
        {score == null || normalizedLevel === RiskLevel.UNSPECIFIED
          ? "—"
          : score}
      </span>
      {display === "full" || normalizedLevel === RiskLevel.UNSPECIFIED ? (
        <span
          className={
            display === "full"
              ? "hidden sm:inline"
              : "max-w-32 text-center text-[0.7rem] leading-tight whitespace-normal"
          }
        >
          {label}
        </span>
      ) : null}
    </RiskBadge>
  );
}

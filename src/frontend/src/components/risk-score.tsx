import { RiskBadge } from "@/components/risk-badge";
import { RiskLevel } from "@/lib/api/company-indicators";
import { parseRiskBand } from "@/lib/risk-band";
import { m } from "@/paraglide/messages.js";

const LABELS: Record<RiskLevel, () => string> = {
  [RiskLevel.UNSPECIFIED]: m.suspicious_contracts_undefined_risk,
  [RiskLevel.LOW]: m.risk_score_low,
  [RiskLevel.MEDIUM]: m.risk_score_medium,
  [RiskLevel.HIGH]: m.risk_score_high,
};

const LEVEL_TONES: Record<number, "default" | "low" | "medium" | "high"> = {
  [RiskLevel.UNSPECIFIED]: "default",
  [RiskLevel.LOW]: "low",
  [RiskLevel.MEDIUM]: "medium",
  [RiskLevel.HIGH]: "high",
};

const BAND_LEVELS = {
  low: RiskLevel.LOW,
  medium: RiskLevel.MEDIUM,
  high: RiskLevel.HIGH,
} as const;

type RiskScoreProps = {
  score?: number | null;
  /** Protobuf enum or the server `risk_level` string. */
  level?: RiskLevel | string;
  /** full: score and label; compact: score only; label: level only. */
  display?: "full" | "compact" | "label";
  className?: string;
};

export function RiskScore({
  score,
  level = RiskLevel.UNSPECIFIED,
  display = "full",
  className,
}: RiskScoreProps) {
  const band = typeof level === "string" ? parseRiskBand(level) : undefined;
  const resolvedLevel =
    typeof level !== "string"
      ? level
      : band
        ? BAND_LEVELS[band]
        : RiskLevel.UNSPECIFIED;
  const unknown = resolvedLevel === RiskLevel.UNSPECIFIED;
  const tone = LEVEL_TONES[resolvedLevel] ?? "default";
  const label = (LABELS[resolvedLevel] ?? LABELS[RiskLevel.UNSPECIFIED])();

  // Without a level there is no calculated score, so a 0 would be misleading
  // and the label is always shown to say why the score is missing.
  return (
    <RiskBadge tone={tone} className={className}>
      {display === "label" ? null : (
        <span>{score == null || unknown ? "—" : score}</span>
      )}
      {display === "full" ? (
        <span className="hidden font-normal sm:inline">{label}</span>
      ) : display === "label" || unknown ? (
        <span className="font-normal">{label}</span>
      ) : null}
    </RiskBadge>
  );
}

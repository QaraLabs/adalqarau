import { AlertTriangle, ShieldAlert, ShieldCheck } from "lucide-react";
import { RiskBadge } from "@/components/risk-badge";
import { getLocale } from "@/paraglide/runtime.js";
import { RiskLevel } from "@/shared/api/company-indicators";

const LABELS = {
  ru: {
    [RiskLevel.UNSPECIFIED]: "Не определен",
    [RiskLevel.LOW]: "Низкий риск",
    [RiskLevel.MEDIUM]: "Средний риск",
    [RiskLevel.HIGH]: "Высокий риск",
  },
  en: {
    [RiskLevel.UNSPECIFIED]: "Not defined",
    [RiskLevel.LOW]: "Low risk",
    [RiskLevel.MEDIUM]: "Medium risk",
    [RiskLevel.HIGH]: "High risk",
  },
  kk: {
    [RiskLevel.UNSPECIFIED]: "Анықталмаған",
    [RiskLevel.LOW]: "Төмен тәуекел",
    [RiskLevel.MEDIUM]: "Орташа тәуекел",
    [RiskLevel.HIGH]: "Жоғары тәуекел",
  },
} as const;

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
  const locale = getLocale();
  const resolved = LEVEL_STYLES[level] ?? LEVEL_STYLES[RiskLevel.UNSPECIFIED];
  const Icon = resolved.Icon;
  const label = LABELS[locale][level] ?? LABELS[locale][RiskLevel.UNSPECIFIED];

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

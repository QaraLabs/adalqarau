import {
  CheckCircle2,
  CircleDashed,
  CircleSlash,
  Lock,
  TriangleAlert,
} from "lucide-react";
import { useState } from "react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { formatDateTime } from "@/lib/formatters";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import type {
  ExplanationScenario,
  ExplanationViolation,
  LabExplainedContract,
  LabFactorBreakdown,
  LabFactorEvidence,
  LabRiskLevel,
} from "./explanation";
import {
  checkExplanation,
  EXPLANATION_SCENARIOS,
  EXPLANATION_TOLERANCE,
  factorState,
  waterfallSteps,
} from "./explanation";
import {
  BackendRequirements,
  formatFixed,
  LabFooter,
  LabIntro,
  LabMethodPage,
  ReadingRules,
  ScenarioToggle,
} from "./lab-page";

// Factor labels reuse the product's suspicious-contract factor messages.
const FACTOR_LABELS: Record<string, () => string> = {
  low_competition: m.suspicious_contracts_factor_low_competition,
  fragmentation_risk: m.suspicious_contracts_factor_fragmentation_risk,
  link_concentration: m.suspicious_contracts_factor_link_concentration,
  dumping_early_sum_increase:
    m.suspicious_contracts_factor_dumping_early_sum_increase,
  shared_supplier_contacts:
    m.suspicious_contracts_factor_shared_supplier_contacts,
  collusive_competition: m.suspicious_contracts_factor_collusive_competition,
  payment_without_act: m.suspicious_contracts_factor_payment_without_act,
  anomalous_prepayment: m.suspicious_contracts_factor_anomalous_prepayment,
};

const factorLabel = (factor: string) => FACTOR_LABELS[factor]?.() ?? factor;

function levelLabel(level: LabRiskLevel) {
  switch (level) {
    case "RISK_LEVEL_HIGH":
      return m.risk_score_high();
    case "RISK_LEVEL_MEDIUM":
      return m.risk_score_medium();
    case "RISK_LEVEL_LOW":
      return m.risk_score_low();
    case "RISK_LEVEL_UNSPECIFIED":
      return m.lab_explain_band_unspecified();
  }
}

function violationLabel(violation: ExplanationViolation) {
  switch (violation) {
    case "sumMismatch":
      return m.lab_explain_violation_sum();
    case "zeroContributionReason":
      return m.lab_explain_violation_zero_reason();
    case "unavailableContributes":
      return m.lab_explain_violation_unavailable();
  }
}

const snakeCase = (key: string) =>
  key.replace(/[A-Z]/g, (char) => `_${char.toLowerCase()}`);

/** Evidence as proto field names and values; identifiers are not localized. */
function evidenceText(evidence: LabFactorEvidence | undefined) {
  if (!evidence) return null;
  return Object.entries(evidence.value)
    .map(
      ([key, value]) =>
        `${snakeCase(key)} = ${Array.isArray(value) ? value.join(", ") : String(value)}`,
    )
    .join("; ");
}

const points = (value: number) => formatFixed(value, 1);

export function ExplanationPage() {
  const [scenario, setScenario] = useState<ExplanationScenario>("restricted");
  const contract: LabExplainedContract = EXPLANATION_SCENARIOS[scenario];

  return (
    <LabMethodPage code="M5">
      <LabIntro>{m.lab_explain_intro()}</LabIntro>

      <div className="space-y-2">
        <ScenarioToggle
          value={scenario}
          onChange={setScenario}
          options={[
            { value: "full", label: m.lab_explain_scenario_full() },
            { value: "restricted", label: m.lab_explain_scenario_restricted() },
            {
              value: "inconsistent",
              label: m.lab_explain_scenario_inconsistent(),
            },
          ]}
        />
        {scenario === "inconsistent" ? (
          <p className="text-sm text-muted-foreground">
            {m.lab_explain_scenario_inconsistent_hint()}
          </p>
        ) : null}
      </div>

      <ExplanationPanel contract={contract} />

      <LabFooter>
        <ReadingRules
          items={[
            m.lab_explain_rule_1(),
            m.lab_explain_rule_2(),
            m.lab_explain_rule_3(),
            m.lab_explain_rule_4(),
          ]}
        />
        <BackendRequirements
          items={[
            {
              field:
                "factor_breakdowns[] { factor, weight, value, contribution, available, evidence }",
              note: m.lab_explain_backend_factors(),
            },
            {
              field: "restricted_contribution",
              note: m.lab_explain_backend_restricted(),
            },
            {
              field: "reasons[] { factor, contribution, evidence }",
              note: m.lab_explain_backend_reasons(),
            },
            {
              field: "level, scoring_version, calculated_at",
              note: m.lab_explain_backend_level(),
            },
            {
              field:
                "sum(contribution) + restricted_contribution = score ± 0.5",
              note: m.lab_explain_backend_test(),
            },
          ]}
        />
      </LabFooter>
    </LabMethodPage>
  );
}

function ExplanationPanel({ contract }: { contract: LabExplainedContract }) {
  const check = checkExplanation(contract);
  const zero = contract.factorBreakdowns.filter(
    (factor) => factorState(factor) === "zeroSignal",
  );
  const unavailable = contract.factorBreakdowns.filter(
    (factor) => factorState(factor) === "unavailable",
  );

  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle className="font-mono">{contract.contractNumber}</CardTitle>
        <CardDescription>
          {m.lab_explain_meta({
            version: contract.scoringVersion,
            time: formatDateTime(contract.calculatedAt),
          })}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <div className="flex flex-wrap items-end gap-x-8 gap-y-3">
          <div>
            <p className="text-sm text-muted-foreground">
              {m.lab_explain_score()}
            </p>
            <p className="text-4xl font-semibold tabular-nums">
              {contract.score}
            </p>
          </div>
          <div className="space-y-1">
            <p className="text-sm text-muted-foreground">
              {m.lab_explain_band()}
            </p>
            <Badge variant="outline">{levelLabel(contract.level)}</Badge>
            <p className="text-xs text-muted-foreground">
              {m.lab_explain_band_hint()}
            </p>
          </div>
        </div>

        {check.violations.length === 0 ? (
          <p className="flex items-start gap-2 text-sm">
            <CheckCircle2
              aria-hidden
              className="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400"
            />
            {m.lab_explain_check_ok({
              visible: points(check.visibleSum),
              restricted: points(check.restricted),
              total: points(check.total),
              score: contract.score,
              tolerance: formatFixed(EXPLANATION_TOLERANCE, 1),
            })}
          </p>
        ) : (
          <Alert variant="destructive">
            <TriangleAlert aria-hidden />
            <AlertTitle>{m.lab_explain_check_failed_title()}</AlertTitle>
            <AlertDescription>
              <p>
                {m.lab_explain_check_failed({
                  visible: points(check.visibleSum),
                  restricted: points(check.restricted),
                  total: points(check.total),
                  score: contract.score,
                })}
              </p>
              <ul className="list-disc pl-5">
                {check.violations.map((violation) => (
                  <li key={violation}>{violationLabel(violation)}</li>
                ))}
              </ul>
            </AlertDescription>
          </Alert>
        )}

        <Waterfall contract={contract} total={check.total} />

        <div className="grid min-w-0 gap-4 md:grid-cols-2">
          <FactorList
            title={m.lab_explain_zero_title()}
            hint={m.lab_explain_zero_hint()}
            factors={zero}
            icon={<CircleDashed aria-hidden className="size-4 shrink-0" />}
            className="border-solid"
          />
          <FactorList
            title={m.lab_explain_unavailable_title()}
            hint={m.lab_explain_unavailable_hint()}
            factors={unavailable}
            icon={<CircleSlash aria-hidden className="size-4 shrink-0" />}
            className="border-dashed bg-muted/30"
          />
        </div>

        <section className="space-y-2">
          <h3 className="font-medium">{m.lab_explain_reasons_title()}</h3>
          {contract.reasons.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {m.lab_explain_reasons_empty()}
            </p>
          ) : (
            <ul className="space-y-2 text-sm">
              {contract.reasons.map((reason) => (
                <li
                  key={reason.factor}
                  className="flex min-w-0 flex-wrap items-baseline gap-x-2"
                >
                  <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">
                    {reason.factor}
                  </code>
                  <span className="font-medium tabular-nums">
                    +{points(reason.contribution)}
                  </span>
                  <span className="text-muted-foreground">
                    {evidenceText(reason.evidence)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>
      </CardContent>
    </Card>
  );
}

const RESTRICTED_PATTERN =
  "repeating-linear-gradient(45deg, currentColor 0 2px, transparent 2px 6px)";

/**
 * HTML waterfall on a fixed 0–100 score scale. Each contributing factor starts
 * where the previous one ended; the restricted aggregate follows, and the
 * total bar must end at the score.
 */
function Waterfall({
  contract,
  total,
}: {
  contract: LabExplainedContract;
  total: number;
}) {
  const steps = waterfallSteps(contract.factorBreakdowns);
  const visibleEnd = steps.at(-1)?.end ?? 0;
  const byFactor = new Map(
    contract.factorBreakdowns.map((factor) => [factor.factor, factor]),
  );
  return (
    <section className="space-y-2">
      <h3 className="font-medium">{m.lab_explain_waterfall_title()}</h3>
      <ol
        aria-label={m.lab_explain_waterfall_label({ score: contract.score })}
        className="space-y-1.5 text-sm"
      >
        {steps.map((step) => {
          const factor = byFactor.get(step.factor);
          return (
            <WaterfallRow
              key={step.factor}
              label={factorLabel(step.factor)}
              detail={
                factor
                  ? m.lab_explain_weight_value({
                      weight: formatFixed(factor.weight, 2),
                      value: factor.value,
                    })
                  : undefined
              }
              value={`+${points(step.end - step.start)}`}
              start={step.start}
              end={step.end}
              barClassName="bg-[#2a78d6] dark:bg-[#3987e5]"
            />
          );
        })}
        {contract.restrictedContribution > 0 ? (
          <WaterfallRow
            label={m.lab_explain_restricted_row()}
            detail={m.lab_explain_restricted_hint()}
            icon={<Lock aria-hidden className="size-3.5 shrink-0" />}
            value={`+${points(contract.restrictedContribution)}`}
            start={visibleEnd}
            end={visibleEnd + contract.restrictedContribution}
            barClassName="text-muted-foreground"
            barStyle={{ backgroundImage: RESTRICTED_PATTERN }}
          />
        ) : null}
        <WaterfallRow
          label={m.lab_explain_total_row()}
          detail={m.lab_explain_total_detail({ score: contract.score })}
          value={`= ${points(total)}`}
          start={0}
          end={total}
          barClassName="bg-foreground"
          marker={contract.score}
          strong
        />
      </ol>
    </section>
  );
}

function WaterfallRow({
  label,
  detail,
  icon,
  value,
  start,
  end,
  barClassName,
  barStyle,
  marker,
  strong = false,
}: {
  label: string;
  detail?: string;
  icon?: React.ReactNode;
  value: string;
  start: number;
  end: number;
  barClassName: string;
  barStyle?: React.CSSProperties;
  marker?: number;
  strong?: boolean;
}) {
  const clamp = (value: number) => Math.min(Math.max(value, 0), 100);
  return (
    <li className="grid min-w-0 grid-cols-1 gap-x-4 gap-y-1 sm:grid-cols-[minmax(0,16rem)_minmax(0,1fr)_4.5rem] sm:items-center">
      <div className="min-w-0">
        <p
          className={
            strong
              ? "flex items-center gap-1.5 font-semibold"
              : "flex items-center gap-1.5"
          }
        >
          {icon}
          {label}
        </p>
        {detail ? (
          <p className="text-xs text-muted-foreground">{detail}</p>
        ) : null}
      </div>
      <div aria-hidden className="relative h-4 rounded bg-muted/50">
        <div
          className={cn("absolute inset-y-0 rounded", barClassName)}
          style={{
            left: `${clamp(start)}%`,
            width: `${clamp(end) - clamp(start)}%`,
            ...barStyle,
          }}
        />
        {marker === undefined ? null : (
          <div
            className="absolute -inset-y-1 w-0.5 bg-[#eb6834]"
            style={{ left: `${clamp(marker)}%` }}
          />
        )}
      </div>
      <p
        className={cn("tabular-nums sm:text-right", strong && "font-semibold")}
      >
        {value}
      </p>
    </li>
  );
}

function FactorList({
  title,
  hint,
  factors,
  icon,
  className,
}: {
  title: string;
  hint: string;
  factors: readonly LabFactorBreakdown[];
  icon: React.ReactNode;
  className: string;
}) {
  return (
    <section
      className={cn("min-w-0 space-y-2 rounded-xl border p-3", className)}
    >
      <h3 className="flex items-center gap-2 font-medium">
        {icon}
        {title}
      </h3>
      <p className="text-xs text-muted-foreground">{hint}</p>
      {factors.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          {m.lab_explain_list_empty()}
        </p>
      ) : (
        <ul className="space-y-1.5 text-sm">
          {factors.map((factor) => (
            <li key={factor.factor} className="min-w-0">
              <p>{factorLabel(factor.factor)}</p>
              <p className="text-xs break-words text-muted-foreground">
                <code className="font-mono">{factor.factor}</code>
                {factor.evidence ? ` · ${evidenceText(factor.evidence)}` : null}
              </p>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

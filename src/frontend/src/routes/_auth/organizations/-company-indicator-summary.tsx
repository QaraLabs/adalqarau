import type {
  GetCompanyIndicatorsSummaryResponse,
  IndicatorSummary,
} from "@proto/company_indicators/v1/company_indicators_pb";
import { RnuStatus } from "@proto/company_indicators/v1/company_indicators_pb";
import { Check, Copy, FileText, Loader2 } from "lucide-react";
import { useMemo, useState } from "react";
import { IndicatorCode } from "@/components/indicators/indicator-code";
import { RiskScore } from "@/components/risk-score";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import type { CompanyRiskSummary } from "@/lib/api/company-indicators";
import {
  RiskLevel,
  useGenerateCompanyReport,
} from "@/lib/api/company-indicators";
import { useIndicatorLabels } from "@/lib/bindings";
import { formatNumber } from "@/lib/formatters";
import type { Locale } from "@/lib/locale";
import { localizedFullName, localizedName } from "@/lib/localized-domain";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import type { SummaryCard } from "./-company-search.config";
import {
  COMPANY_SEARCH_COPY,
  COMPANY_SUMMARY_CARD_CONFIG,
} from "./-company-search.config";
import {
  findCompanySummaryStat,
  getCompanySummaryCount,
} from "./-company-search.model";

export function useCompanySummaryCards(
  summary: IndicatorSummary | undefined,
  selectedYear: number,
) {
  const indicatorLabels = useIndicatorLabels();
  return useMemo(() => {
    if (!summary) return [];
    const stats = summary.indicatorStats ?? [];
    return COMPANY_SUMMARY_CARD_CONFIG.map((config): SummaryCard => {
      const stat = findCompanySummaryStat(stats, config.indicator);
      const fallbackValue = config.fallbackKey
        ? summary[config.fallbackKey]
        : 0;
      const fallbackCount =
        typeof fallbackValue === "number" ? fallbackValue : 0;
      return {
        key: config.key,
        code: config.code,
        label: indicatorLabels[config.labelKey],
        count: getCompanySummaryCount(stat, fallbackCount, selectedYear),
        breakdown: stat?.breakdown ?? [],
      };
    }).filter((card) => card.count > 0);
  }, [indicatorLabels, selectedYear, summary]);
}

type CompanySummary = GetCompanyIndicatorsSummaryResponse;

/**
 * Identity, overall risk and report action for one organization. The report is
 * generated for one year, so it is disabled while "all years" is selected.
 */
export function OrganizationHeader({
  locale,
  summaryData,
  loading,
  bin,
  selectedYear,
  yearControl,
}: {
  locale: Locale;
  summaryData: CompanySummary | undefined;
  loading: boolean;
  bin: string;
  selectedYear: number;
  yearControl: React.ReactNode;
}) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const reportMutation = useGenerateCompanyReport();
  const [copied, setCopied] = useState(false);
  const company = summaryData?.company;
  const companyName = localizedName(company, locale);
  const companyFullName = localizedFullName(company, locale);

  async function copyBin() {
    await navigator.clipboard.writeText(bin);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  return (
    <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
      <div className="min-w-0 space-y-2">
        {loading ? (
          <>
            <Skeleton className="h-7 w-80 max-w-full" />
            <Skeleton className="h-4 w-64 max-w-full" />
          </>
        ) : (
          <>
            <h2 className="type-headline-sm text-balance">
              {companyName || bin}
            </h2>
            {companyFullName && companyFullName !== companyName ? (
              <p className="max-w-4xl text-sm text-muted-foreground">
                {companyFullName}
              </p>
            ) : null}
          </>
        )}
        <div className="flex flex-wrap items-center gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="-ml-2 font-mono"
            title={m.organization_copy_bin()}
            onClick={() => void copyBin()}
          >
            {copy.binLabel} {bin}
            {copied ? (
              <Check data-icon="inline-end" />
            ) : (
              <Copy data-icon="inline-end" />
            )}
            <span className="sr-only">
              {copied ? m.organization_copied() : m.organization_copy_bin()}
            </span>
          </Button>
          {company?.isCustomer ? (
            <Badge variant="secondary">{copy.roleCustomer}</Badge>
          ) : null}
          {company?.isSupplier ? (
            <Badge variant="secondary">{copy.roleSupplier}</Badge>
          ) : null}
          {company?.countryCode ? (
            <Badge variant="outline">{company.countryCode}</Badge>
          ) : null}
          {company && company.registrationYear > 0 ? (
            <Badge variant="outline">{company.registrationYear}</Badge>
          ) : null}
        </div>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        {yearControl}
        {selectedYear === 0 ? (
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger asChild>
                {/* A disabled button gets no pointer events, so the span
                  carries the explanation. */}
                <span tabIndex={0} className="rounded-md">
                  <Button size="sm" variant="outline" disabled>
                    <FileText data-icon="inline-start" />
                    {copy.docxReport}
                  </Button>
                </span>
              </TooltipTrigger>
              <TooltipContent>{m.company_report_select_year()}</TooltipContent>
            </Tooltip>
          </TooltipProvider>
        ) : (
          <Button
            size="sm"
            variant="outline"
            onClick={() => reportMutation.mutate({ bin, year: selectedYear })}
            disabled={reportMutation.isPending}
          >
            {reportMutation.isPending ? (
              <Loader2 data-icon="inline-start" className="animate-spin" />
            ) : (
              <FileText data-icon="inline-start" />
            )}
            {reportMutation.isPending ? copy.creating : copy.docxReport}
          </Button>
        )}
      </div>
    </div>
  );
}

/**
 * Headline numbers in one strip. A value is undefined while it loads and
 * null when it could not be loaded.
 */
export function OrganizationKpis({
  items,
}: {
  items: {
    label: string;
    value: number | null | undefined;
    detail?: React.ReactNode;
  }[];
}) {
  return (
    <div className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border bg-border sm:grid-cols-3 lg:grid-cols-5">
      {items.map((item) => (
        <div key={item.label} className="flex flex-col gap-1 bg-background p-4">
          <span className="text-sm text-muted-foreground">{item.label}</span>
          <div className="flex flex-wrap items-baseline gap-x-3">
            {item.value === undefined ? (
              <Skeleton className="h-8 w-16" />
            ) : item.value === null ? (
              <span className="text-2xl font-semibold text-muted-foreground">
                —
              </span>
            ) : (
              <span className="text-2xl font-semibold tabular-nums">
                {formatNumber(item.value)}
              </span>
            )}
            {item.detail}
          </div>
        </div>
      ))}
    </div>
  );
}

/** Entries in the register of unreliable suppliers, shown as a warning. */
export function RnuEntries({
  locale,
  entries,
}: {
  locale: Locale;
  entries: CompanySummary["rnuEntries"];
}) {
  const copy = COMPANY_SEARCH_COPY[locale];
  if (entries.length === 0) return null;
  return (
    <div className="space-y-2 rounded-lg border border-destructive/30 bg-destructive/5 p-3">
      <div className="text-sm font-medium">{copy.rnuTitle}</div>
      <div className="flex flex-wrap gap-2">
        {entries.map((entry) => (
          <div
            key={entry.sourceEntryId}
            className="rounded-lg border bg-background px-3 py-2 text-xs"
          >
            <div className="flex items-center gap-2">
              <Badge
                variant={
                  entry.status === RnuStatus.ACTIVE ? "destructive" : "outline"
                }
              >
                {entry.status === RnuStatus.ACTIVE
                  ? copy.rnuActive
                  : copy.rnuExpired}
              </Badge>
              {entry.reasonId > 0n && (
                <span className="text-muted-foreground">
                  {copy.rnuReason}: {entry.reasonId.toString()}
                </span>
              )}
            </div>
            {(entry.startDate || entry.endDate) && (
              <div className="mt-1 text-muted-foreground">
                {entry.startDate
                  ? new Date(
                      Number(entry.startDate.seconds) * 1000,
                    ).toLocaleDateString(locale)
                  : "…"}
                {" — "}
                {entry.endDate
                  ? new Date(
                      Number(entry.endDate.seconds) * 1000,
                    ).toLocaleDateString(locale)
                  : "…"}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

/**
 * The organization's indicators with findings, as compact toggles. Selecting
 * one filters the records table below; selecting it again clears the filter.
 */
export function CompanySummaryCards({
  cards,
  loading,
  selectedYear,
  selectedCardKey,
  onSelect,
}: {
  cards: SummaryCard[];
  loading: boolean;
  selectedYear: number;
  selectedCardKey: string | null;
  onSelect: (key: string | null) => void;
}) {
  if (loading) {
    return (
      <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
        {Array.from({ length: 6 }, (_, index) => (
          <Skeleton key={index} className="h-14 w-full" />
        ))}
      </div>
    );
  }
  return (
    <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
      {cards.map((card) => {
        const isSelected = selectedCardKey === card.key;
        return (
          <button
            key={card.key}
            type="button"
            aria-pressed={isSelected}
            onClick={() => onSelect(isSelected ? null : card.key)}
            className={cn(
              "flex min-w-0 items-center gap-3 rounded-md border px-3 py-2 text-left transition-colors hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
              isSelected && "border-foreground/40 bg-muted",
            )}
          >
            <IndicatorCode code={card.code} />
            <span className="min-w-0 flex-1">
              <span className="line-clamp-2 text-sm leading-5">
                {card.label}
              </span>
              {card.breakdown.length > 0 ? (
                <span className="block truncate text-xs text-muted-foreground">
                  {card.breakdown
                    .map(
                      (item) =>
                        `${item.label} ${selectedYear ? item.selectedYearCount : item.totalCount}`,
                    )
                    .join(" · ")}
                </span>
              ) : null}
            </span>
            <span className="shrink-0 text-base font-semibold tabular-nums">
              {formatNumber(card.count)}
            </span>
          </button>
        );
      })}
    </div>
  );
}

const RISK_LEVEL_FILL: Record<RiskLevel, string> = {
  [RiskLevel.UNSPECIFIED]: "bg-muted-foreground/60",
  [RiskLevel.LOW]: "bg-emerald-500",
  [RiskLevel.MEDIUM]: "bg-amber-500",
  [RiskLevel.HIGH]: "bg-red-500",
};

/**
 * The organization's risk index by month, then its queue contracts split by
 * risk level. Every month's bar uses the same 0–100 index scale, so the bars
 * are comparable between months.
 */
export function CompanyRiskTrend({
  trend,
  locale,
}: {
  trend: CompanyRiskSummary;
  locale: Locale;
}) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const levels = [
    {
      level: RiskLevel.HIGH,
      label: m.risk_score_high(),
      count: trend.highRiskContractsCount,
    },
    {
      level: RiskLevel.MEDIUM,
      label: m.risk_score_medium(),
      count: trend.mediumRiskContractsCount,
    },
    {
      level: RiskLevel.LOW,
      label: m.risk_score_low(),
      count: trend.lowRiskContractsCount,
    },
  ];
  const shownLevels = levels.filter((item) => item.count > 0);

  return (
    <div className="flex flex-col gap-6">
      <section className="space-y-3">
        <div>
          <h3 className="text-sm font-semibold">{copy.riskTrendTitle}</h3>
          <p className="text-xs text-muted-foreground">
            {copy.riskTrendDescription}
          </p>
        </div>
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="whitespace-nowrap">
                  {m.organization_risk_month()}
                </TableHead>
                <TableHead className="w-full whitespace-nowrap">
                  {m.organization_kpi_risk()}
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  {m.organization_risk_contracts()}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {trend.trend.map((point) => (
                <TableRow key={point.period}>
                  <TableCell className="whitespace-nowrap">
                    {formatRiskPeriod(point.period, locale)}
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-3">
                      <RiskScore
                        score={point.riskScore}
                        level={point.riskLevel}
                        display="compact"
                        className="w-10"
                      />
                      <div
                        aria-hidden
                        className="h-1.5 max-w-80 min-w-16 flex-1 overflow-hidden rounded-full bg-muted"
                      >
                        <div
                          className={cn(
                            "h-full rounded-full",
                            RISK_LEVEL_FILL[point.riskLevel],
                          )}
                          style={{
                            width: `${Math.min(100, Math.max(0, point.riskScore))}%`,
                          }}
                        />
                      </div>
                    </div>
                  </TableCell>
                  <TableCell className="text-right tabular-nums">
                    {formatNumber(point.contractsCount)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      </section>
      <section className="space-y-3">
        <h3 className="text-sm font-semibold">
          {m.organization_risk_levels_title()}
        </h3>
        {shownLevels.length > 0 ? (
          <div aria-hidden className="flex h-1.5 gap-0.5">
            {shownLevels.map((item) => (
              <div
                key={item.level}
                className={cn(
                  "min-w-1 rounded-full",
                  RISK_LEVEL_FILL[item.level],
                )}
                style={{ flexGrow: item.count }}
              />
            ))}
          </div>
        ) : null}
        <dl className="flex flex-wrap gap-x-8 gap-y-2 text-sm">
          {levels.map((item) => (
            <div key={item.level} className="flex items-center gap-2">
              <dt>
                <RiskScore level={item.level} display="label" />
              </dt>
              <dd className="font-semibold tabular-nums">
                {formatNumber(item.count)}
              </dd>
            </div>
          ))}
        </dl>
      </section>
    </div>
  );
}

function formatRiskPeriod(period: string, locale: Locale) {
  const [year, month] = period.split("-");
  const date = new Date(Number(year), Number(month) - 1, 1);
  return date.toLocaleDateString(
    { ru: "ru-RU", en: "en-US", kk: "kk-KZ" }[locale],
    { month: "long", year: "numeric" },
  );
}

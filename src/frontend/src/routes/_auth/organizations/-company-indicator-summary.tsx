import type {
  GetCompanyIndicatorsSummaryResponse,
  IndicatorSummary,
} from "@proto/company_indicators/v1/company_indicators_pb";
import { RnuStatus } from "@proto/company_indicators/v1/company_indicators_pb";
import { Check, Copy, FileText, Loader2 } from "lucide-react";
import { useMemo, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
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
            <h2 className="text-2xl font-semibold tracking-tight text-balance">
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
            <span className="w-10 shrink-0 text-lg font-semibold tabular-nums">
              {card.count}
            </span>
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
          </button>
        );
      })}
    </div>
  );
}

export function CompanyRiskTrend({
  trend,
  locale,
}: {
  trend: CompanyRiskSummary;
  locale: Locale;
}) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const maxScore = Math.max(
    ...trend.trend.map((point) => point.riskScore),
    trend.riskScore,
    1,
  );
  return (
    <div className="grid gap-3 md:grid-cols-[minmax(0,1fr)_13rem]">
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
        {trend.trend.map((point) => (
          <div
            key={point.period}
            className="rounded-lg border bg-background/70 px-3 py-3"
          >
            <div className="mb-3 flex items-end gap-2">
              <div className="flex h-16 flex-1 items-end rounded-md bg-muted/60 px-2 py-2">
                <div
                  className={cn(
                    "w-full rounded-lg",
                    riskBarClass(point.riskLevel),
                  )}
                  style={{
                    height: `${Math.max(14, Math.round((point.riskScore / maxScore) * 100))}%`,
                  }}
                />
              </div>
              <span className="text-lg font-semibold">{point.riskScore}</span>
            </div>
            <div className="text-sm font-medium">
              {formatRiskPeriod(point.period, locale)}
            </div>
            <div className="text-xs text-muted-foreground">
              {m.company_search_contracts(
                { count: point.contractsCount },
                { locale },
              )}
            </div>
          </div>
        ))}
      </div>
      <div className="grid gap-2 rounded-lg border bg-background/70 p-4 text-sm">
        <TrendCount
          label={copy.highRisk}
          value={trend.highRiskContractsCount}
        />
        <TrendCount
          label={copy.mediumRisk}
          value={trend.mediumRiskContractsCount}
        />
        <TrendCount label={copy.lowRisk} value={trend.lowRiskContractsCount} />
      </div>
    </div>
  );
}

function TrendCount({ label, value }: { label: string; value: number }) {
  return (
    <div className="flex items-center justify-between gap-3">
      <span className="text-muted-foreground">{label}</span>
      <span className="font-semibold text-foreground">{value}</span>
    </div>
  );
}

function formatRiskPeriod(period: string, locale: Locale) {
  const [year, month] = period.split("-");
  const date = new Date(Number(year), Number(month) - 1, 1);
  return date.toLocaleDateString(
    { ru: "ru-RU", en: "en-US", kk: "kk-KZ" }[locale],
    { month: "short", year: "numeric" },
  );
}

function riskBarClass(level: RiskLevel) {
  if (level === RiskLevel.HIGH) return "bg-red-500";
  if (level === RiskLevel.MEDIUM) return "bg-amber-500";
  return "bg-emerald-500";
}

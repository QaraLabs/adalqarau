import type {
  GetCompanyIndicatorsSummaryResponse,
  IndicatorSummary,
} from "@proto/company_indicators/v1/company_indicators_pb";
import { RnuStatus } from "@proto/company_indicators/v1/company_indicators_pb";
import { Building2, FileText, Loader2 } from "lucide-react";
import { useMemo } from "react";
import { RiskScore } from "@/components/risk-score";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { isKeyboardActivation } from "@/lib/accessibility";
import type { CompanyRiskSummary } from "@/lib/api/company-indicators";
import {
  RiskLevel,
  useGenerateCompanyReport,
} from "@/lib/api/company-indicators";
import { useIndicatorLabels } from "@/lib/bindings";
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
        icon: config.icon,
      };
    }).filter((card) => card.count > 0);
  }, [indicatorLabels, selectedYear, summary]);
}

type CompanyIndicatorHeaderProps = {
  locale: Locale;
  summaryData: GetCompanyIndicatorsSummaryResponse | undefined;
  summaryLoading: boolean;
  suspiciousTotal: number | undefined;
  bin: string;
  selectedYear: number;
};

export function CompanyIndicatorHeader({
  locale,
  summaryData,
  summaryLoading,
  suspiciousTotal,
  bin,
  selectedYear,
}: CompanyIndicatorHeaderProps) {
  const copy = COMPANY_SEARCH_COPY[locale];
  const reportMutation = useGenerateCompanyReport();
  const companyName = localizedName(summaryData?.company, locale);
  const companyFullName = localizedFullName(summaryData?.company, locale);

  return (
    <>
      {(summaryData?.company || summaryLoading) && (
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-start gap-4">
              <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-primary/10">
                <Building2 className="h-6 w-6 text-primary" />
              </div>
              {summaryLoading ? (
                <div className="flex-1 space-y-2">
                  <Skeleton className="h-5 w-48" />
                  <Skeleton className="h-4 w-64" />
                </div>
              ) : (
                summaryData?.company && (
                  <div className="flex-1 space-y-3">
                    <div>
                      <h3 className="font-semibold">
                        {companyName || summaryData.company.bin}
                      </h3>
                      <p className="text-sm text-muted-foreground">
                        {copy.binLabel}: {summaryData.company.bin}
                        {companyFullName && ` | ${companyFullName}`}
                      </p>
                      {(summaryData.company.countryCode ||
                        summaryData.company.registrationYear > 0 ||
                        summaryData.company.isCustomer ||
                        summaryData.company.isSupplier) && (
                        <div className="mt-2 flex flex-wrap items-center gap-2">
                          {summaryData.company.countryCode && (
                            <Badge variant="outline">
                              {summaryData.company.countryCode}
                            </Badge>
                          )}
                          {summaryData.company.registrationYear > 0 && (
                            <Badge variant="outline">
                              {summaryData.company.registrationYear}
                            </Badge>
                          )}
                          {summaryData.company.isCustomer && (
                            <Badge variant="secondary">
                              {copy.roleCustomer}
                            </Badge>
                          )}
                          {summaryData.company.isSupplier && (
                            <Badge variant="secondary">
                              {copy.roleSupplier}
                            </Badge>
                          )}
                        </div>
                      )}
                    </div>
                    {summaryData.risk && (
                      <div className="flex flex-wrap items-center gap-3">
                        <RiskScore
                          score={summaryData.risk.riskScore}
                          level={summaryData.risk.riskLevel}
                        />
                        <div className="grid min-w-[18rem] grid-cols-3 gap-2 text-xs text-muted-foreground">
                          <RiskCount
                            value={summaryData.risk.suspiciousContractsCount}
                            label={copy.suspiciousContractsCount}
                          />
                          <RiskCount
                            value={summaryData.risk.highRiskContractsCount}
                            label={copy.highRisk}
                          />
                          <RiskCount
                            value={summaryData.risk.mediumRiskContractsCount}
                            label={copy.mediumRisk}
                          />
                        </div>
                      </div>
                    )}
                    {summaryData.rnuEntries.length > 0 && (
                      <div className="space-y-2 rounded-xl border border-destructive/30 bg-destructive/5 p-3">
                        <div className="text-sm font-medium">
                          {copy.rnuTitle}
                        </div>
                        <div className="flex flex-wrap gap-2">
                          {summaryData.rnuEntries.map((entry) => (
                            <div
                              key={entry.sourceEntryId}
                              className="rounded-lg border bg-background px-3 py-2 text-xs"
                            >
                              <div className="flex items-center gap-2">
                                <Badge
                                  variant={
                                    entry.status === RnuStatus.ACTIVE
                                      ? "destructive"
                                      : "outline"
                                  }
                                >
                                  {entry.status === RnuStatus.ACTIVE
                                    ? copy.rnuActive
                                    : copy.rnuExpired}
                                </Badge>
                                {entry.reasonId > 0n && (
                                  <span className="text-muted-foreground">
                                    {copy.rnuReason}:{" "}
                                    {entry.reasonId.toString()}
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
                    )}
                  </div>
                )
              )}
              {summaryData?.summary && (
                <div className="flex flex-col items-end gap-2">
                  <div className="grid grid-cols-2 gap-4 text-right">
                    <div>
                      <div className="text-2xl font-bold">
                        {summaryData.summary.totalCount ?? 0}
                      </div>
                      <div className="text-xs text-muted-foreground">
                        {m.company_search_indicator_hits()}
                      </div>
                    </div>
                    <div>
                      <div className="text-2xl font-bold">
                        {suspiciousTotal ?? "—"}
                      </div>
                      <div className="text-xs text-muted-foreground">
                        {m.company_search_contract_role_matches()}
                      </div>
                    </div>
                  </div>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() =>
                      reportMutation.mutate({ bin, year: selectedYear })
                    }
                    disabled={reportMutation.isPending || selectedYear === 0}
                  >
                    {reportMutation.isPending ? (
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    ) : (
                      <FileText className="mr-2 h-4 w-4" />
                    )}
                    {reportMutation.isPending ? copy.creating : copy.docxReport}
                  </Button>
                  {selectedYear === 0 && (
                    <p className="text-xs text-muted-foreground">
                      {m.company_report_select_year()}
                    </p>
                  )}
                </div>
              )}
            </div>
          </CardContent>
        </Card>
      )}

      {summaryData?.risk && summaryData.risk.trend.length > 0 && (
        <Card>
          <CardContent className="space-y-4 pt-6">
            <div className="flex items-center justify-between gap-3">
              <div>
                <h3 className="text-sm font-semibold">{copy.riskTrendTitle}</h3>
                <p className="text-xs text-muted-foreground">
                  {copy.riskTrendDescription}
                </p>
              </div>
              <RiskScore
                score={summaryData.risk.riskScore}
                level={summaryData.risk.riskLevel}
                display="compact"
              />
            </div>
            <CompanyRiskTrend trend={summaryData.risk} locale={locale} />
          </CardContent>
        </Card>
      )}
    </>
  );
}

function RiskCount({ value, label }: { value: number; label: string }) {
  return (
    <div className="rounded-xl border bg-background/70 px-3 py-2">
      <div className="text-lg font-semibold text-foreground">{value}</div>
      <div>{label}</div>
    </div>
  );
}

export function CompanySummaryCards({
  cards,
  loading,
  selectedYear,
  selectedCardKey,
  onSelect,
  locale,
}: {
  cards: SummaryCard[];
  loading: boolean;
  selectedYear: number;
  selectedCardKey: string | null;
  onSelect: (key: string | null) => void;
  locale: Locale;
}) {
  const copy = COMPANY_SEARCH_COPY[locale];
  return (
    <div className="flex flex-wrap gap-3">
      {loading
        ? Array.from({ length: 6 }).map((_, index) => (
            <Card key={index} className="min-w-32 flex-1 animate-pulse">
              <CardContent className="p-4">
                <Skeleton className="mb-2 h-8 w-8 rounded-lg" />
                <Skeleton className="mb-1 h-6 w-10" />
                <Skeleton className="h-3 w-20" />
              </CardContent>
            </Card>
          ))
        : cards.map((card) => {
            const isSelected = selectedCardKey === card.key;
            return (
              <Card
                key={card.key}
                className={cn(
                  "min-w-32 flex-1 cursor-pointer transition-all hover:bg-secondary/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
                  isSelected && "ring-2 ring-primary",
                )}
                onClick={() => onSelect(isSelected ? null : card.key)}
                role="button"
                tabIndex={0}
                aria-pressed={isSelected}
                aria-label={`${card.label}: ${card.count}`}
                onKeyDown={(event) => {
                  if (!isKeyboardActivation(event.key)) return;
                  event.preventDefault();
                  onSelect(isSelected ? null : card.key);
                }}
              >
                <CardContent className="p-4">
                  <div className="mb-3 flex items-start justify-between gap-3">
                    <div className="flex size-8 items-center justify-center rounded-lg bg-muted text-muted-foreground">
                      <card.icon />
                    </div>
                    {selectedYear > 0 && (
                      <Badge variant="outline" className="text-[11px]">
                        {selectedYear}
                      </Badge>
                    )}
                  </div>
                  <div className="text-2xl font-bold">{card.count}</div>
                  <div className="text-xs text-muted-foreground">
                    {selectedYear
                      ? copy.selectedYear
                      : m.indicator_layout_all_years()}
                  </div>
                  <div className="mt-2 flex flex-wrap items-center gap-1.5 text-xs font-medium">
                    <span>{card.label}</span>
                  </div>
                  {card.breakdown.length > 0 && (
                    <div className="mt-2 space-y-1 border-t pt-2 text-xs text-muted-foreground">
                      {card.breakdown.map((item) => (
                        <div
                          key={item.key}
                          className="flex justify-between gap-3"
                        >
                          <span>{item.label}</span>
                          <span className="font-medium text-foreground">
                            {selectedYear
                              ? item.selectedYearCount
                              : item.totalCount}
                          </span>
                        </div>
                      ))}
                    </div>
                  )}
                </CardContent>
              </Card>
            );
          })}
    </div>
  );
}

function CompanyRiskTrend({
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
            className="rounded-2xl border bg-background/70 px-3 py-3"
          >
            <div className="mb-3 flex items-end gap-2">
              <div className="flex h-16 flex-1 items-end rounded-xl bg-muted/60 px-2 py-2">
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
      <div className="grid gap-2 rounded-2xl border bg-background/70 p-4 text-sm">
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

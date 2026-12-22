import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { ArrowRight, ChevronDown, MapPin } from "lucide-react";
import { useState } from "react";
import { z } from "zod";
import { RetryableErrorState } from "@/components/data-state";
import { IndicatorSignalList } from "@/components/indicators/indicator-signal-list";
import { YearScrubber } from "@/components/indicators/year-scrubber";
import { Page } from "@/components/page-shell";
import { RiskBadge } from "@/components/risk-badge";
import { RiskScore } from "@/components/risk-score";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { Skeleton } from "@/components/ui/skeleton";
import { AggregatesFreshness } from "@/components/visualization/page/aggregates-freshness";
import { useSearchCompanies } from "@/lib/api/company-indicators";
import { useIndicatorYearCounts } from "@/lib/api/home";
import { SortIndicator, SortOrder } from "@/lib/api/proto";
import { useSuspiciousContracts } from "@/lib/api/suspicious-contracts";
import { useAuth } from "@/lib/auth-context";
import { getEffectiveUserRegions, useRegionLabels } from "@/lib/bindings";
import {
  almatyCalendar,
  formatCurrency,
  formatNumber,
  formatTimestamp,
} from "@/lib/formatters";
import { localizedName } from "@/lib/localized-domain";
import { defaultSummaryYear, topCompanyIndicators } from "@/lib/overview";
import { pageHead } from "@/lib/page-title";
import type { RiskBand } from "@/lib/risk-band";
import { RISK_BAND_THRESHOLDS, RISK_BANDS } from "@/lib/risk-band";
import { explainScore } from "@/lib/score-explanation";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  customerName,
  getFactorLabel,
  getRiskInfo,
  supplierName,
} from "./-suspicious-contracts.view-model";

export const Route = createFileRoute("/_auth/home")({
  head: () => pageHead(m.common_overview()),
  validateSearch: z.object({
    year: z.number().int().optional().catch(undefined),
  }),
  component: OverviewPage,
});

const TOP_ROWS = 5;

function OverviewPage() {
  const navigate = useNavigate({ from: Route.fullPath });
  const search = Route.useSearch();
  const [now] = useState(() => new Date());
  const indicators = useIndicatorYearCounts(
    search.year,
    defaultSummaryYear(now),
  );
  const { year } = indicators;

  return (
    <Page className="gap-6">
      <Page.Header>
        <Page.Intro>
          <Page.Heading>{m.common_overview()}</Page.Heading>
        </Page.Intro>
        <Page.Actions>
          <RegionScope />
        </Page.Actions>
      </Page.Header>

      <QueueSummary />

      <div className="grid min-w-0 gap-4 xl:grid-cols-2">
        <TopContracts />
        <TopCompanies />
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{m.overview_indicators_title({ year })}</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-wrap items-end justify-between gap-x-8 gap-y-3">
            <YearScrubber
              id="overview-year"
              className="w-full sm:w-96"
              years={indicators.years}
              value={year}
              onChange={(next) =>
                void navigate({
                  search: { year: next },
                  replace: true,
                  resetScroll: false,
                })
              }
            />
            {year >= almatyCalendar(now).year ? (
              <p className="text-xs text-muted-foreground">
                {m.overview_indicators_partial_year({ year })}
              </p>
            ) : null}
          </div>
          {indicators.isError ? (
            <RetryableErrorState
              title={m.admin_load_error()}
              onRetry={() => void indicators.refetch()}
            />
          ) : (
            <IndicatorSignalList
              groups={indicators.groups}
              year={year}
              loading={indicators.isLoading}
            />
          )}
          <div className="flex flex-wrap items-center justify-between gap-2">
            <AggregatesFreshness lastUpdated={indicators.lastUpdated} />
            <Button asChild variant="outline" size="sm">
              <Link to="/indicators">
                {m.nav_all_indicators()}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          </div>
        </CardContent>
      </Card>
    </Page>
  );
}

/**
 * Regions the user's data is limited to. A restricted user gets the count and
 * the list on demand, so twenty region names never sit above the page.
 */
function RegionScope() {
  const { user } = useAuth();
  const regionLabels = useRegionLabels();
  const restricted = (user?.regions ?? []).some((region) => region !== 0);
  const regions = getEffectiveUserRegions(user?.regions);

  if (!restricted || regions.length <= 1) {
    const [region] = restricted ? regions : [];
    return (
      <span className="flex items-center gap-1.5 text-sm text-muted-foreground">
        <MapPin className="size-4" />
        {region === undefined ? m.overview_scope_all() : regionLabels[region]}
      </span>
    );
  }

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button variant="outline" size="sm">
          <MapPin data-icon="inline-start" />
          {m.overview_scope_count({ count: regions.length })}
          <ChevronDown data-icon="inline-end" />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-72 p-0">
        <ul className="max-h-[min(24rem,60vh)] overflow-y-auto p-1">
          {regions.map((region) => (
            <li key={region} className="px-2 py-1.5 text-sm">
              {regionLabels[region]}
            </li>
          ))}
        </ul>
      </PopoverContent>
    </Popover>
  );
}

/** Score range of each risk band on the 0-100 scale, lowest score first. */
const BAND_SCORE_RANGES = {
  high: { min: RISK_BAND_THRESHOLDS.high, max: 100 },
  medium: {
    min: RISK_BAND_THRESHOLDS.medium,
    max: RISK_BAND_THRESHOLDS.high - 1,
  },
  low: { min: 0, max: RISK_BAND_THRESHOLDS.medium - 1 },
};

const BAND_FILL = {
  high: "bg-red-500",
  medium: "bg-amber-500",
  low: "bg-emerald-500",
};

/** Where a risk band sits on the 0-100 score scale. */
function BandScoreRange({ band }: { band: RiskBand }) {
  const { min, max } = BAND_SCORE_RANGES[band];
  return (
    <span className="flex items-center gap-2 text-xs text-muted-foreground tabular-nums">
      <span
        aria-hidden
        className="relative h-1 w-20 overflow-hidden rounded-full bg-muted"
      >
        <span
          className={cn("absolute inset-y-0", BAND_FILL[band])}
          style={{ left: `${min}%`, right: `${Math.max(0, 99 - max)}%` }}
        />
      </span>
      {m.overview_queue_band_range({ min, max })}
    </span>
  );
}

function bandRequest(band: RiskBand) {
  return {
    pagination: { page: 1, limit: 1 },
    priorityLevel: band,
  };
}

/** Queue size per server risk band, each linking to the filtered queue. */
function QueueSummary() {
  const copy = getSuspiciousContractsCopy();
  const high = useSuspiciousContracts(bandRequest("high"));
  const medium = useSuspiciousContracts(bandRequest("medium"));
  const low = useSuspiciousContracts(bandRequest("low"));
  const queries = { high, medium, low };
  const freshness = high.data?.meta?.dataFreshness;
  const failed = RISK_BANDS.map((band) => queries[band]).filter(
    (query) => query.isError && !query.data,
  );

  return (
    <Card>
      <CardHeader>
        <CardTitle>{m.overview_queue_title()}</CardTitle>
        <CardAction>
          <Button asChild variant="outline" size="sm">
            <Link to="/suspicious-contracts">
              {m.overview_queue_open()}
              <ArrowRight data-icon="inline-end" />
            </Link>
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent>
        <div className="grid overflow-hidden rounded-md border sm:grid-cols-3 sm:divide-x">
          {RISK_BANDS.map((band) => {
            const query = queries[band];
            const total = query.data?.meta?.total;
            return (
              <Link
                key={band}
                to="/suspicious-contracts"
                search={{ riskLevel: band }}
                className="group flex flex-col gap-1.5 p-4 transition-colors hover:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset"
              >
                <span className="flex items-center justify-between gap-2">
                  <RiskBadge tone={band}>{copy.risks[band]}</RiskBadge>
                  <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
                </span>
                {query.isLoading ? (
                  <Skeleton className="h-9 w-24" />
                ) : (
                  <span className="text-3xl font-semibold tabular-nums">
                    {total == null
                      ? m.common_none()
                      : formatNumber(Number(total))}
                  </span>
                )}
                <BandScoreRange band={band} />
              </Link>
            );
          })}
        </div>
        {failed.length > 0 ? (
          <RetryableErrorState
            className="mt-3"
            title={m.admin_load_error()}
            onRetry={() => failed.forEach((query) => void query.refetch())}
          />
        ) : null}
        {freshness ? (
          <p className="mt-3 text-xs text-muted-foreground">
            {m.suspicious_contracts_scores_calculated_at({
              date: formatTimestamp(freshness),
            })}
          </p>
        ) : null}
      </CardContent>
    </Card>
  );
}

/** The highest-scoring contracts, each opening its panel in the queue. */
function TopContracts() {
  const copy = getSuspiciousContractsCopy();
  const locale = getLocale();
  // Same sort and page as the queue's default view, so the linked contract is
  // on the page the queue opens and its detail panel can show it.
  const query = useSuspiciousContracts({
    pagination: { page: 1, limit: TOP_ROWS },
    sort: {
      sortField: "score",
      indicator: SortIndicator.ALL,
      sortOrder: SortOrder.DESC,
    },
  });
  const contracts = query.data?.items ?? [];

  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle>{m.overview_top_contracts_title()}</CardTitle>
      </CardHeader>
      <CardContent>
        {query.isError ? (
          <RetryableErrorState
            title={m.admin_load_error()}
            onRetry={() => void query.refetch()}
          />
        ) : query.isLoading ? (
          <RowSkeletons />
        ) : contracts.length === 0 ? (
          <p className="py-6 text-center text-sm text-muted-foreground">
            {m.overview_top_contracts_empty()}
          </p>
        ) : (
          <ul className="flex flex-col divide-y">
            {contracts.map((contract) => {
              const riskInfo = getRiskInfo(contract.riskLevel, copy);
              const [topFactor] = explainScore(
                contract.factorBreakdowns,
                contract.score,
              ).factors;
              const customer =
                customerName(contract, locale) || contract.customerBin;
              const supplier =
                supplierName(contract, locale) || contract.supplierBin;
              return (
                <li key={String(contract.contractId)}>
                  <Link
                    to="/suspicious-contracts"
                    search={{ contract: String(contract.contractId) }}
                    className="flex items-start gap-3 rounded-md px-2 py-3 transition-colors hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                  >
                    <RiskBadge tone={riskInfo.tone} className="mt-0.5 shrink-0">
                      {contract.riskLevel.toLowerCase() === "unknown"
                        ? m.common_none()
                        : contract.score}
                    </RiskBadge>
                    <span className="min-w-0 flex-1 space-y-1">
                      <span className="line-clamp-2 text-sm font-medium">
                        {customer}
                      </span>
                      <span className="line-clamp-2 text-xs text-muted-foreground">
                        → {supplier}
                      </span>
                      {topFactor?.status === "contributing" ? (
                        <span className="block text-xs text-foreground/80">
                          {getFactorLabel(topFactor.factor, copy)}
                        </span>
                      ) : null}
                    </span>
                    <span className="shrink-0 text-right text-sm tabular-nums">
                      {contract.contractSum
                        ? formatCurrency(contract.contractSum)
                        : m.common_none()}
                    </span>
                  </Link>
                </li>
              );
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

/** Organizations ranked by total findings, each opening its profile. */
function TopCompanies() {
  const locale = getLocale();
  const query = useSearchCompanies({ query: "" });
  const companies = (query.data?.companies ?? []).slice(0, TOP_ROWS);

  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle>{m.overview_top_companies_title()}</CardTitle>
        <CardDescription>
          {m.overview_top_companies_description()}
        </CardDescription>
        <CardAction>
          <Button asChild variant="ghost" size="sm">
            <Link to="/organizations">
              {m.overview_top_companies_all()}
              <ArrowRight data-icon="inline-end" />
            </Link>
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent>
        {query.isError ? (
          <RetryableErrorState
            title={m.admin_load_error()}
            onRetry={() => void query.refetch()}
          />
        ) : query.isLoading ? (
          <RowSkeletons />
        ) : companies.length === 0 ? (
          <p className="py-6 text-center text-sm text-muted-foreground">
            {m.overview_top_companies_empty()}
          </p>
        ) : (
          <ul className="flex flex-col divide-y">
            {companies.map((item) => {
              const company = item.company;
              const bin = company?.bin ?? "";
              const top = topCompanyIndicators(item.indicatorCounts, 2);
              return (
                <li key={bin}>
                  <Link
                    to="/organizations/$bin"
                    params={{ bin }}
                    className="flex items-start gap-3 rounded-md px-2 py-3 transition-colors hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                  >
                    <RiskScore
                      score={company?.riskScore}
                      level={company?.riskLevel}
                      display="compact"
                      className="mt-0.5 shrink-0"
                    />
                    <span className="min-w-0 flex-1 space-y-1">
                      <span className="line-clamp-2 text-sm font-medium">
                        {localizedName(company, locale) || bin}
                      </span>
                      <span className="block text-xs text-muted-foreground">
                        <span className="font-mono">{bin}</span>
                        {top.length > 0
                          ? ` · ${top
                              .map(
                                ({ indicator, count }) =>
                                  `${indicator.message()} ${formatNumber(count)}`,
                              )
                              .join(" · ")}`
                          : null}
                      </span>
                    </span>
                    <span className="shrink-0 text-right text-sm tabular-nums">
                      {m.overview_signal_count({
                        count: formatNumber(item.totalIndicatorCount),
                      })}
                    </span>
                  </Link>
                </li>
              );
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

// Placeholder rows follow the loaded row layout (badge, two-line name, two
// meta lines, value) so the cards keep their height when data arrives.
function RowSkeletons() {
  return (
    <ul className="flex flex-col divide-y" aria-hidden="true">
      {Array.from({ length: TOP_ROWS }, (_, index) => (
        <li key={index} className="flex items-start gap-3 px-2 py-3">
          <Skeleton className="mt-0.5 h-5 w-9 shrink-0" />
          <span className="flex min-w-0 flex-1 flex-col gap-1">
            <Skeleton className="my-0.5 h-4 w-full" />
            <Skeleton className="my-0.5 h-4 w-2/3" />
            <Skeleton className="h-4 w-1/2" />
            <Skeleton className="h-4 w-1/3" />
          </span>
          <Skeleton className="h-5 w-24 shrink-0" />
        </li>
      ))}
    </ul>
  );
}

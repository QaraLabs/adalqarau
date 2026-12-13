import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { useMemo } from "react";
import { EmptyState, RetryableErrorState } from "@/components/data-state";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { TabsContent } from "@/components/ui/tabs";
import type { useMarketStats } from "@/lib/api/visualization";
import { formatNumber } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";
import type { VisualizationCopy } from "./visualization-model";
import { AggregatesFreshness } from "./indicator-rate-panels";
import {
  buildCumulativeMarketChart,
  buildMarketGrowthChart,
  formatSignedPercent,
  getLatestMarketYear,
  getMarketGrowth,
} from "./visualization-model";
import {
  ActionSummaryCard,
  ChartCard,
  MetricCardSkeleton,
} from "./visualization-shared";

type OverviewTabProps = {
  copy: VisualizationCopy;
  currentYear: number;
  marketQuery: ReturnType<typeof useMarketStats>;
  showCurrentYear: boolean;
};

export function OverviewTab({
  copy,
  currentYear,
  marketQuery,
  showCurrentYear,
}: OverviewTabProps) {
  const { data: marketStats, isPending: marketLoading } = marketQuery;
  const summaryStats = marketStats
    ? [
        {
          label: copy.contractsTotal,
          value: Number(marketStats.totalContracts),
        },
        {
          label: copy.customers,
          value: Number(marketStats.totalCustomers),
        },
        {
          label: copy.suppliers,
          value: Number(marketStats.totalSuppliers),
        },
      ]
    : [];
  const latestMarketYear = getLatestMarketYear(
    marketStats?.years ?? [],
    showCurrentYear,
    currentYear,
  );
  const marketGrowth = latestMarketYear
    ? getMarketGrowth(marketStats?.years ?? [], latestMarketYear.year)
    : undefined;

  const marketYears = marketStats?.years;
  const marketGrowthOption = useMemo(
    () =>
      marketYears?.length
        ? buildMarketGrowthChart(
            marketYears,
            showCurrentYear,
            currentYear,
            copy,
          )
        : null,
    [marketYears, showCurrentYear, currentYear, copy],
  );
  const cumulativeMarketOption = useMemo(
    () =>
      marketYears?.length
        ? buildCumulativeMarketChart(
            marketYears,
            showCurrentYear,
            currentYear,
            copy,
          )
        : null,
    [marketYears, showCurrentYear, currentYear, copy],
  );

  return (
    <TabsContent value="overview" className="mt-4 space-y-4">
      <AggregatesFreshness lastUpdated={marketStats?.lastUpdated} />
      {marketQuery.isError ? (
        <RetryableErrorState
          title={copy.loadError}
          onRetry={() => void marketQuery.refetch()}
        />
      ) : null}
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {marketLoading
          ? Array.from({ length: 3 }).map((_, index) => (
              <MetricCardSkeleton key={index} />
            ))
          : summaryStats.map((stat) => (
              <Card key={stat.label} size="sm">
                <CardContent className="space-y-2 py-0">
                  <p className="text-sm text-muted-foreground">{stat.label}</p>
                  <p className="text-2xl font-semibold tracking-tight sm:text-[2rem]">
                    {formatNumber(stat.value)}
                  </p>
                </CardContent>
              </Card>
            ))}
      </div>

      {marketLoading ? (
        <div className="grid gap-6 lg:grid-cols-2">
          <ChartCard
            title={copy.marketByYearTitle}
            description={copy.marketByYearDescription}
            option={{}}
            height="380px"
            loading
          />
          <ChartCard
            title={copy.cumulativeMarketTitle}
            description={copy.cumulativeMarketDescription}
            option={{}}
            height="380px"
            loading
          />
        </div>
      ) : marketStats && marketStats.years.length === 0 ? (
        <EmptyState title={m.visualization_no_market_data()} />
      ) : marketGrowthOption && cumulativeMarketOption ? (
        <div className="grid gap-6 lg:grid-cols-2">
          <ChartCard
            title={copy.marketByYearTitle}
            description={copy.marketByYearDescription}
            option={marketGrowthOption}
            height="380px"
          />
          <ChartCard
            title={copy.cumulativeMarketTitle}
            description={copy.cumulativeMarketDescription}
            option={cumulativeMarketOption}
            height="380px"
          />
        </div>
      ) : null}

      <div className="grid gap-3 lg:grid-cols-3">
        <ActionSummaryCard
          title={copy.checkContractsTitle}
          description={
            latestMarketYear
              ? copy.contractsInSample(
                  latestMarketYear.year,
                  formatNumber(Number(latestMarketYear.contractCount)),
                )
              : copy.checkContractsFallback
          }
          meta={
            marketGrowth == null
              ? copy.highRisksFirst
              : copy.yearToYear(formatSignedPercent(marketGrowth))
          }
          action={
            <Button asChild size="sm" variant="outline">
              <Link
                to="/suspicious-contracts"
                search={{ sortBy: "score", sortOrder: "desc" }}
              >
                {copy.contracts}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          }
        />
        <ActionSummaryCard
          title={copy.inspectCompanyTitle}
          description={copy.inspectCompanyDescription}
          meta={copy.inspectCompanyMeta}
          action={
            <Button asChild size="sm" variant="outline">
              <Link to="/organizations">
                {copy.companySearch}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          }
        />
        <ActionSummaryCard
          title={copy.signalsTitle}
          description={copy.signalsDescription}
          meta={copy.signalsMeta}
          action={
            <Button asChild size="sm" variant="outline">
              <Link
                to="/suspicious-contracts"
                search={{
                  minScore: "60",
                  sortBy: "score",
                  sortOrder: "desc",
                }}
              >
                {copy.risk60}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          }
        />
      </div>
    </TabsContent>
  );
}

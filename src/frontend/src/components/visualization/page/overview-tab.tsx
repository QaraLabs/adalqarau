import { Link } from "@tanstack/react-router";
import { AlertTriangle, ArrowRight, Building2, FileSearch } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { TabsContent } from "@/components/ui/tabs";
import type { useMarketStats } from "@/lib/api/visualization";
import { formatNumber } from "@/lib/formatters";
import type { VisualizationCopy } from "./visualization-model";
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
  marketQuery: { data: marketStats, isLoading: marketLoading },
  showCurrentYear,
}: OverviewTabProps) {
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

  return (
    <TabsContent value="overview" className="mt-4 space-y-4">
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
      ) : marketStats?.years.length ? (
        <div className="grid gap-6 lg:grid-cols-2">
          <ChartCard
            title={copy.marketByYearTitle}
            description={copy.marketByYearDescription}
            option={buildMarketGrowthChart(
              marketStats.years,
              showCurrentYear,
              currentYear,
              copy,
            )}
            height="380px"
          />
          <ChartCard
            title={copy.cumulativeMarketTitle}
            description={copy.cumulativeMarketDescription}
            option={buildCumulativeMarketChart(
              marketStats.years,
              showCurrentYear,
              currentYear,
              copy,
            )}
            height="380px"
          />
        </div>
      ) : null}

      <div className="grid gap-3 lg:grid-cols-3">
        <ActionSummaryCard
          icon={FileSearch}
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
          icon={Building2}
          title={copy.inspectCompanyTitle}
          description={copy.inspectCompanyDescription}
          meta={copy.inspectCompanyMeta}
          action={
            <Button asChild size="sm" variant="outline">
              <Link
                to="/indicators/company-search"
                search={{ tab: "indicators" }}
              >
                {copy.companySearch}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          }
        />
        <ActionSummaryCard
          icon={AlertTriangle}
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

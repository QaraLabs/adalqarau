import { Link } from "@tanstack/react-router";
import { AlertTriangle, ArrowRight, FileSearch } from "lucide-react";
import { useMemo } from "react";
import { EmptyState, RetryableErrorState } from "@/components/data-state";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { TabsContent } from "@/components/ui/tabs";
import type {
  useIndicatorsByYear,
  useMarketStats,
} from "@/lib/api/visualization";
import { buildRateRows, getRateContract } from "@/lib/indicator-rates";
import { m } from "@/paraglide/messages.js";
import type { VisualizationAccess } from "./visualization-access";
import type { VisualizationCopy } from "./visualization-model";
import type {
  VisualizationSearch,
  VisualizationSearchUpdate,
} from "./visualization-route";
import {
  AggregatesFreshness,
  IndicatorYearPanels,
  YearSelect,
} from "./indicator-rate-panels";
import { sanitizeVisualizationIndicators } from "./visualization-access";
import {
  getFamilyIndicators,
  getIndicatorCountsByYear,
  getIndicatorLabel,
  getMarketBasesByYear,
  getVisibleYears,
} from "./visualization-model";
import {
  ActionSummaryCard,
  IndicatorTabs,
  SectionTitle,
} from "./visualization-shared";

type RiskTabProps = {
  access: VisualizationAccess;
  copy: VisualizationCopy;
  currentYear: number;
  indicatorsByYearQuery: ReturnType<typeof useIndicatorsByYear>;
  marketQuery: ReturnType<typeof useMarketStats>;
  search: VisualizationSearch;
  onSearchChange: (update: VisualizationSearchUpdate) => void;
  showCurrentYear: boolean;
};

export function RiskTab({
  access,
  copy,
  currentYear,
  indicatorsByYearQuery,
  marketQuery,
  search,
  onSearchChange,
  showCurrentYear,
}: RiskTabProps) {
  const family = search.family ?? "costPrices";
  const rawByYear = indicatorsByYearQuery.data;
  const marketYears = marketQuery.data?.years;
  const indicators = useMemo(
    () =>
      sanitizeVisualizationIndicators(rawByYear?.indicators ?? [], access, {
        type: "national",
      }),
    [access, rawByYear],
  );
  const years = useMemo(
    () =>
      getVisibleYears(
        indicators.flatMap((indicator) =>
          indicator.years.map((item) => item.year),
        ),
        showCurrentYear,
        currentYear,
      ),
    [currentYear, indicators, showCurrentYear],
  );
  const bases = useMemo(
    () => getMarketBasesByYear(marketYears ?? []),
    [marketYears],
  );
  const panels = useMemo(() => {
    const byKey = new Map(indicators.map((item) => [item.indicator, item]));
    return getFamilyIndicators(family).flatMap((key) => {
      const data = byKey.get(key);
      if (!data) return [];
      return [
        {
          key,
          apiLabel: data.label,
          rows: buildRateRows(
            getRateContract(key),
            years,
            getIndicatorCountsByYear(data),
            bases,
          ),
        },
      ];
    });
  }, [bases, family, indicators, years]);
  const selectedYear =
    search.year != null && years.includes(search.year)
      ? search.year
      : years.at(-1);

  return (
    <TabsContent value="risk" className="mt-4 space-y-4">
      <div className="flex flex-col gap-1">
        <SectionTitle
          icon={AlertTriangle}
          title={copy.indicatorTrendsSection}
        />
        <p className="text-sm text-muted-foreground">
          {m.visualization_risk_description()}
        </p>
        <AggregatesFreshness lastUpdated={rawByYear?.lastUpdated} />
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <IndicatorTabs
          value={family}
          onChange={(next) => onSearchChange({ family: next })}
          copy={copy}
        />
        {years.length > 0 ? (
          <YearSelect
            id="risk-year"
            years={years}
            value={selectedYear}
            onChange={(year) => onSearchChange({ year })}
          />
        ) : null}
        <p className="text-xs text-muted-foreground">
          {m.visualization_select_year_hint()}
        </p>
      </div>

      {marketQuery.isError ? (
        <RetryableErrorState
          title={copy.loadError}
          description={m.visualization_rate_unavailable()}
          onRetry={() => void marketQuery.refetch()}
        />
      ) : null}

      {indicatorsByYearQuery.isError ? (
        <RetryableErrorState
          title={copy.loadError}
          onRetry={() => void indicatorsByYearQuery.refetch()}
        />
      ) : indicatorsByYearQuery.isPending ? (
        <div className="grid gap-4 lg:grid-cols-2">
          {Array.from({ length: 4 }).map((_, index) => (
            <Skeleton key={index} className="h-[420px] w-full" />
          ))}
        </div>
      ) : panels.length === 0 ? (
        <EmptyState title={copy.noIndicatorData} />
      ) : (
        <div className="grid gap-4 lg:grid-cols-2">
          {panels.map((panel) => (
            <IndicatorYearPanels
              key={panel.key}
              indicator={panel.key}
              label={getIndicatorLabel(panel.key, panel.apiLabel, copy)}
              rows={panel.rows}
              selectedYear={selectedYear}
              onSelectYear={(year) => onSearchChange({ year })}
            />
          ))}
        </div>
      )}

      <ActionSummaryCard
        icon={FileSearch}
        title={copy.suspiciousContractsTitle}
        description={copy.suspiciousContractsDescription}
        meta={copy.suspiciousContractsMeta}
        action={
          <Button asChild size="sm" variant="outline">
            <Link
              to="/suspicious-contracts"
              search={{ sortBy: "score", sortOrder: "desc" }}
            >
              {copy.open}
              <ArrowRight data-icon="inline-end" />
            </Link>
          </Button>
        }
      />
    </TabsContent>
  );
}

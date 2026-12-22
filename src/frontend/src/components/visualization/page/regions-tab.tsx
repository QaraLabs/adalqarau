import { Info } from "lucide-react";
import { useMemo } from "react";
import { ChartValuesTable } from "@/components/charts/chart-values-table";
import { EmptyState, RetryableErrorState } from "@/components/data-state";
import { Page } from "@/components/page-shell";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { TabsContent } from "@/components/ui/tabs";
import { Region } from "@/lib/api/proto";
import type { useIndicatorsByYear } from "@/lib/api/visualization";
import {
  useIndicatorsByRegion,
  useRegionalTrends,
} from "@/lib/api/visualization";
import { getRegionLabels } from "@/lib/bindings";
import type { BaseCounts } from "@/lib/indicator-rates";
import { buildRateRows, getRateContract } from "@/lib/indicator-rates";
import type { IndicatorAnalyticsKey } from "@/lib/product-catalog";
import { PRODUCT_INDICATORS } from "@/lib/product-catalog";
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
  RateRowSummary,
  RateUnavailablePanel,
  YearSelect,
} from "./indicator-rate-panels";
import { buildRegionComparisonChart, getRateChartValues } from "./rate-charts";
import { getRateCopy } from "./rate-copy";
import { RegionFunnel } from "./region-funnel";
import {
  getScopedVisualizationRegion,
  getVisualizationAvailabilityYears,
  sanitizeVisualizationIndicators,
} from "./visualization-access";
import {
  getBaseCounts,
  getIndicatorCountsByYear,
  getIndicatorLabel,
  getRegionalBasesByYear,
  getRegionDisplayName,
  getVisibleYears,
} from "./visualization-model";
import { EChart } from "./visualization-shared";

type RegionsTabProps = {
  access: VisualizationAccess;
  copy: VisualizationCopy;
  currentYear: number;
  indicatorsByYearQuery: ReturnType<typeof useIndicatorsByYear>;
  search: VisualizationSearch;
  onSearchChange: (update: VisualizationSearchUpdate) => void;
  showCurrentYear: boolean;
};

const DEFAULT_INDICATOR: IndicatorAnalyticsKey = "CONTRACT_SUM_INCREASE";

export function RegionsTab({
  access,
  copy,
  currentYear,
  indicatorsByYearQuery,
  search,
  onSearchChange,
  showCurrentYear,
}: RegionsTabProps) {
  // Changing the locale reloads the page, so labels are fixed for its life.
  const regionLabels = useMemo(() => getRegionLabels(), []);
  const scopedRegionId = getScopedVisualizationRegion(access.regions);
  // A region-scoped user can only select their own regions.
  const selectedRegion =
    search.region != null &&
    search.region !== Region.UNSPECIFIED &&
    (scopedRegionId == null || access.regions?.includes(search.region))
      ? search.region
      : (scopedRegionId ?? Region.ASTANA);

  const regionalTrendsQuery = useRegionalTrends(selectedRegion);
  const rawRegionalTrends = regionalTrendsQuery.data;
  const regionalIndicators = useMemo(
    () =>
      sanitizeVisualizationIndicators(
        rawRegionalTrends?.indicators ?? [],
        access,
        { type: "region", regionId: selectedRegion },
      ),
    [access, rawRegionalTrends, selectedRegion],
  );
  const nationalIndicators = useMemo(
    () =>
      sanitizeVisualizationIndicators(
        indicatorsByYearQuery.data?.indicators ?? [],
        access,
        { type: "national" },
      ),
    [access, indicatorsByYearQuery.data],
  );

  // Indicators the viewer may see, in catalog order.
  const indicatorOptions = useMemo(() => {
    const present = new Set(
      [...nationalIndicators, ...regionalIndicators].map(
        (item) => item.indicator,
      ),
    );
    return PRODUCT_INDICATORS.map((item) => item.analyticsKey).filter((key) =>
      present.has(key),
    );
  }, [nationalIndicators, regionalIndicators]);
  const indicator =
    search.indicator && indicatorOptions.includes(search.indicator)
      ? search.indicator
      : (indicatorOptions[0] ?? DEFAULT_INDICATOR);
  const contract = useMemo(() => getRateContract(indicator), [indicator]);
  const rateCopy = useMemo(() => getRateCopy(contract), [contract]);
  const indicatorLabel = getIndicatorLabel(indicator, undefined, copy);

  const years = useMemo(
    () =>
      getVisibleYears(
        getVisualizationAvailabilityYears(
          nationalIndicators,
          regionalIndicators,
          scopedRegionId != null,
        ),
        showCurrentYear,
        currentYear,
      ),
    [
      currentYear,
      nationalIndicators,
      regionalIndicators,
      scopedRegionId,
      showCurrentYear,
    ],
  );
  const selectedYear =
    search.year != null && years.includes(search.year)
      ? search.year
      : years.at(-1);

  const byRegionQuery = useIndicatorsByRegion(selectedYear);
  const byRegion = byRegionQuery.data;
  const comparison = useMemo(() => {
    const regions = [...(byRegion?.regions ?? [])].sort((left, right) =>
      // Fixed order by region id, with findings without a region last.
      left.regionId === 0
        ? 1
        : right.regionId === 0
          ? -1
          : left.regionId - right.regionId,
    );
    const counts = new Map<number, number>();
    const bases = new Map<number, BaseCounts>();
    for (const region of regions) {
      const visible = sanitizeVisualizationIndicators(
        region.indicators,
        access,
        { type: "region", regionId: region.regionId },
      );
      const entry = visible.find((item) => item.indicator === indicator);
      if (entry) counts.set(region.regionId, Number(entry.count));
      bases.set(region.regionId, getBaseCounts(region));
    }
    return {
      regions,
      categories: regions.map((region) => ({
        key: region.regionId,
        label: getRegionDisplayName(region, copy, regionLabels),
      })),
      rows: buildRateRows(
        contract,
        regions.map((region) => region.regionId),
        counts,
        bases,
      ),
    };
  }, [access, byRegion, contract, copy, indicator, regionLabels]);
  const { categories } = comparison;
  const regionNames = useMemo(
    () => new Map(categories.map((category) => [category.key, category.label])),
    [categories],
  );
  const comparisonOption = useMemo(
    () =>
      buildRegionComparisonChart(
        comparison.rows,
        comparison.categories,
        contract,
        getRateCopy(contract).chart,
        selectedRegion,
      ),
    [comparison, contract, selectedRegion],
  );

  const regionalRows = useMemo(() => {
    const data = regionalIndicators.find(
      (item) => item.indicator === indicator,
    );
    if (!rawRegionalTrends || !data) return [];
    return buildRateRows(
      contract,
      years,
      getIndicatorCountsByYear(data),
      getRegionalBasesByYear(rawRegionalTrends),
    );
  }, [contract, indicator, rawRegionalTrends, regionalIndicators, years]);

  const regionOptions = comparison.regions.filter(
    (region) => region.regionId !== Region.UNSPECIFIED,
  );
  const selectedRegionName =
    regionLabels[selectedRegion] ?? copy.regionFallback(selectedRegion);

  return (
    <TabsContent value="regions" className="mt-4 space-y-4">
      <div className="flex flex-col gap-1">
        <Page.SectionHeading>
          {copy.regionalAnalysisSection}
        </Page.SectionHeading>
        <AggregatesFreshness lastUpdated={byRegion?.lastUpdated} />
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <div className="flex min-w-0 items-center gap-2">
          <label
            htmlFor="regions-indicator"
            className="shrink-0 text-sm text-muted-foreground"
          >
            {m.visualization_indicator_label()}
          </label>
          <Select
            value={indicator}
            onValueChange={(next) =>
              onSearchChange({ indicator: next as IndicatorAnalyticsKey })
            }
          >
            <SelectTrigger
              id="regions-indicator"
              className="w-[300px] min-w-0 shrink"
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {indicatorOptions.map((key) => (
                <SelectItem key={key} value={key}>
                  {getIndicatorLabel(key, undefined, copy)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        {years.length > 0 ? (
          <YearSelect
            id="regions-year"
            years={years}
            value={selectedYear}
            onChange={(year) => onSearchChange({ year })}
          />
        ) : null}
        <div className="flex min-w-0 items-center gap-2">
          <label
            htmlFor="regions-region"
            className="shrink-0 text-sm text-muted-foreground"
          >
            {copy.selectRegion}
          </label>
          <Select
            value={String(selectedRegion)}
            onValueChange={(next) => onSearchChange({ region: Number(next) })}
          >
            <SelectTrigger
              id="regions-region"
              className="w-[260px] min-w-0 shrink"
            >
              <SelectValue placeholder={copy.selectRegion} />
            </SelectTrigger>
            <SelectContent>
              {regionOptions.map((region) => (
                <SelectItem
                  key={region.regionId}
                  value={String(region.regionId)}
                >
                  {getRegionDisplayName(region, copy, regionLabels)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>
            {copy.indicatorsByRegionTitle}: {indicatorLabel}
            {selectedYear != null ? `, ${selectedYear}` : ""}
          </CardTitle>
          <CardDescription className="space-y-1">
            <span className="block">{rateCopy.chart.countAxis}</span>
            {rateCopy.definition ? (
              <span className="block">{rateCopy.definition}</span>
            ) : null}
            {rateCopy.caveat ? (
              <span className="flex items-start gap-1">
                <Info className="mt-0.5 size-3 shrink-0" aria-hidden />
                {rateCopy.caveat}
              </span>
            ) : null}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          {byRegionQuery.isError ? (
            <RetryableErrorState
              title={copy.loadError}
              onRetry={() => void byRegionQuery.refetch()}
            />
          ) : indicatorsByYearQuery.isPending || byRegionQuery.isPending ? (
            <Skeleton className="h-[520px] w-full" />
          ) : comparison.rows.every((row) => row.count == null) ? (
            <EmptyState title={copy.noRegionData} />
          ) : (
            <>
              <EChart
                option={comparisonOption}
                className="w-full"
                style={{
                  height: `${Math.max(240, categories.length * 26 + 60)}px`,
                }}
                ariaLabel={`${copy.indicatorsByRegionTitle}: ${indicatorLabel}`}
                onCategoryClick={({ name }) => {
                  const region = categories.find(
                    (category) => category.label === name,
                  );
                  if (region && region.key !== Region.UNSPECIFIED) {
                    onSearchChange({ region: region.key });
                  }
                }}
              />
              <ChartValuesTable
                categoryLabel={m.suspicious_contracts_region()}
                values={getRateChartValues(
                  comparison.rows,
                  categories.map((category) => category.label),
                  contract,
                  rateCopy.chart,
                )}
              />
              {contract.status === "unavailable" ? (
                <RateUnavailablePanel rateCopy={rateCopy} />
              ) : null}
              {selectedYear != null ? (
                <RateRowSummary
                  row={comparison.rows.find(
                    (row) => row.key === selectedRegion,
                  )}
                  label={`${selectedRegionName}, ${selectedYear}`}
                  contract={contract}
                  rateCopy={rateCopy}
                />
              ) : null}
            </>
          )}
        </CardContent>
      </Card>

      {contract.status === "available" &&
      !byRegionQuery.isPending &&
      !byRegionQuery.isError ? (
        <RegionFunnel
          rows={comparison.rows}
          labels={regionNames}
          rateCopy={rateCopy}
          title={`${m.visualization_funnel_title()}: ${indicatorLabel}${selectedYear != null ? `, ${selectedYear}` : ""}`}
        />
      ) : null}

      <div className="space-y-2">
        <h3 className="text-base font-semibold">
          {copy.regionalTrendsTitle}: {selectedRegionName}
        </h3>
        <p className="text-sm text-muted-foreground">
          {m.visualization_region_trend_description()}
        </p>
        {regionalTrendsQuery.isError ? (
          <RetryableErrorState
            title={copy.loadError}
            onRetry={() => void regionalTrendsQuery.refetch()}
          />
        ) : regionalTrendsQuery.isPending ? (
          <Skeleton className="h-[420px] w-full" />
        ) : regionalRows.length === 0 ? (
          <EmptyState title={copy.noRegionData} />
        ) : (
          <div className="grid gap-4 lg:grid-cols-2">
            <IndicatorYearPanels
              indicator={indicator}
              label={indicatorLabel}
              rows={regionalRows}
              selectedYear={selectedYear}
              onSelectYear={(year) => onSearchChange({ year })}
              region={{ id: selectedRegion, name: selectedRegionName }}
            />
          </div>
        )}
      </div>
    </TabsContent>
  );
}

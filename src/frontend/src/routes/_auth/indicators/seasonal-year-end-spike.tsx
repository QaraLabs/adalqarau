import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { SeasonalContractsCell } from "@/components/indicators/seasonal-contracts-dialog";
import {
  moneyCell,
  numberCell,
  sortableMetricColumn,
  StandaloneIndicatorTable,
} from "@/components/indicators/standalone-indicator-placeholder";
import type { SeasonalYearEndSpike } from "@/lib/api/indicators/risk-indicators";
import {
  useRiskIndicatorFilterOptions,
  useSeasonalYearEndSpikes,
} from "@/lib/api/indicators/risk-indicators";
import { SortIndicator } from "@/lib/api/proto";
import type { SearchFilterInput } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  clearIndicatorFilters,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute(
  "/_auth/indicators/seasonal-year-end-spike",
)({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z
      .union([z.number(), z.literal("all")])
      .optional()
      .catch(undefined),
    month: z.number().optional().catch(undefined),
    region: z.number().optional().catch(undefined),
    tradeMethod: z.coerce.string().optional(),
    sort: z.coerce.string().optional(),
  }),
  component: SeasonalYearEndSpikePage,
});

const PAGE_SIZE = 20;

function SeasonalYearEndSpikePage() {
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    month,
    region,
    tradeMethod,
    sort = "",
  } = Route.useSearch();

  type RouteSearch = ReturnType<typeof Route.useSearch>;
  function update(updates: Partial<RouteSearch>, resetPage = true) {
    void navigate({
      search: (previous: RouteSearch) =>
        updateIndicatorSearch(previous, updates, resetPage),
    });
  }

  const searchOptions: SearchFilterInput | undefined =
    buildIndicatorSearchOptions(searchText, searchVariant);
  const {
    data: filterOptionsData,
    isPending: yearsPending,
    isError: filterOptionsError,
    refetch: refetchFilterOptions,
  } = useRiskIndicatorFilterOptions(SortIndicator.SEASONAL_YEAR_END_SPIKE);
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = useSeasonalYearEndSpikes(
    selectedYear == null
      ? null
      : {
          pagination: { page, limit: PAGE_SIZE },
          commonFilters: {
            years: selectedYear === "all" ? [] : [selectedYear],
            months: month ? [month] : [],
            regions: region ? [region] : [],
            tradeMethods: tradeMethod ? [tradeMethod] : [],
            search: searchOptions,
          },
          sort: buildSortCriteria(sort, SortIndicator.SEASONAL_YEAR_END_SPIKE),
        },
  );
  const items = data?.seasonalYearEndSpikes ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;

  return (
    <StandaloneIndicatorTable
      indicator="seasonal-year-end-spike"
      label={m.indicator_seasonal_year_end_spike()}
      page={page}
      searchText={searchText}
      searchVariant={searchVariant}
      year={selectedYear}
      sort={sort}
      years={years}
      months={filterOptionsData?.options?.months}
      month={month}
      onMonthChange={(v) => update({ month: v })}
      regions={filterOptionsData?.options?.regions}
      region={region}
      onRegionChange={(v) => update({ region: v })}
      tradeMethods={filterOptionsData?.options?.tradeMethods}
      tradeMethod={tradeMethod}
      unloadIndicator={Indicator.SEASONAL_YEAR_END_SPIKE}
      onTradeMethodChange={(v) => update({ tradeMethod: v })}
      totalCount={pagination?.totalCount ?? (isPageLoading ? undefined : 0)}
      totalPages={pagination?.totalPages ?? 1}
      items={items}
      isLoading={isPageLoading}
      isFetching={isFetching}
      isError={filterOptionsError || listError}
      onRetry={() => {
        if (filterOptionsError) void refetchFilterOptions();
        if (listError) void refetchList();
      }}
      metricColumns={({ sort, updateSort }) => [
        sortableMetricColumn<SeasonalYearEndSpike>(
          "SPIKE_MONTH_SUM",
          m.risk_indicator_spike_sum(),
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.spikeMonthSum),
        ),
        sortableMetricColumn<SeasonalYearEndSpike>(
          "AVERAGE_MONTH_SUM",
          m.risk_indicator_average_month_sum(),
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.averageMonthSum),
        ),
        sortableMetricColumn<SeasonalYearEndSpike>(
          "SPIKE_RATIO",
          m.risk_indicator_ratio(),
          sort,
          updateSort,
          ({ row }) => `${numberCell(row.original.spikeRatio * 100, 1)}%`,
        ),
      ]}
      evidenceLabel={m.risk_indicator_contracts()}
      evidenceSortField="CONTRACT_COUNT"
      renderEvidence={(item) => (
        <SeasonalContractsCell contracts={item.contracts} />
      )}
      onClearFilters={() => void navigate({ search: clearIndicatorFilters })}
      onPageChange={(nextPage) => update({ page: nextPage }, false)}
      onSearchTextChange={(value) => update({ searchText: value || undefined })}
      onSearchVariantChange={(value) => update({ searchVariant: value })}
      onYearChange={(value) => update({ year: value })}
      onSortChange={(value) => update({ sort: value || undefined })}
    />
  );
}

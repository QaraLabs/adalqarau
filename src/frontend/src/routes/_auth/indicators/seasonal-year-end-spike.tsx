import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import {
  moneyCell,
  numberCell,
  sortableMetricColumn,
  StandaloneIndicatorTable,
} from "@/components/indicators/standalone-indicator-placeholder";
import type {
  SeasonalYearEndSpike,
  RiskIndicatorFilters,
} from "@/lib/api/indicators/risk-indicators";
import {
  useSeasonalYearEndSpikes,
  useSeasonalYearEndSpikeYears,
  useUpdateSeasonalYearEndSpike,
} from "@/lib/api/indicators/risk-indicators";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { useAuth } from "@/lib/auth-context";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute(
  "/_auth/indicators/seasonal-year-end-spike",
)({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    status: z.number().optional().catch(undefined),
    sort: z.string().optional(),
  }),
  component: SeasonalYearEndSpikePage,
});

const PAGE_SIZE = 20;

function SeasonalYearEndSpikePage() {
  const isViewer = useAuth().isViewer;
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    status,
    sort = "",
  } = Route.useSearch();

  function update(updates: Record<string, unknown>, resetPage = true) {
    void navigate({
      search: (prev: Record<string, unknown>) => ({
        ...prev,
        ...updates,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  }

  const searchOptions: RiskIndicatorFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;
  const { data: yearsData, isPending: yearsPending } =
    useSeasonalYearEndSpikeYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = useSeasonalYearEndSpikes(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          sortCriteria: buildSortCriteria(
            sort,
            SortIndicator.SEASONAL_YEAR_END_SPIKE,
          ),
        }
      : null,
  );
  const updateMutation = useUpdateSeasonalYearEndSpike();
  const items = data?.seasonalYearEndSpikes ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;

  return (
    <StandaloneIndicatorTable
      label={m.indicator_seasonal_year_end_spike()}
      page={page}
      searchText={searchText}
      searchVariant={searchVariant}
      year={selectedYear}
      status={selectedStatus}
      sort={sort}
      years={years}
      totalCount={pagination?.totalCount ?? (isPageLoading ? undefined : 0)}
      totalPages={pagination?.totalPages ?? 1}
      items={items}
      isLoading={isPageLoading}
      isFetching={isFetching}
      metricColumns={({ sort, updateSort }) => [
        sortableMetricColumn<SeasonalYearEndSpike>(
          "SPIKE_MONTH",
          m.risk_indicator_month(),
          sort,
          updateSort,
          ({ row }) => row.original.spikeMonth || "—",
        ),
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
        sortableMetricColumn<SeasonalYearEndSpike>(
          "CONTRACT_COUNT",
          m.risk_indicator_contracts(),
          sort,
          updateSort,
          ({ row }) => numberCell(row.original.contractCount),
        ),
      ]}
      getEvidence={(item) => item.planEvidence}
      onPageChange={(nextPage) => update({ page: nextPage }, false)}
      onSearchTextChange={(value) => update({ searchText: value || undefined })}
      onSearchVariantChange={(value) => update({ searchVariant: value })}
      onYearChange={(value) => update({ year: value || undefined })}
      onStatusChange={
        isViewer ? undefined : (value) => update({ status: value || undefined })
      }
      onSortChange={(value) => update({ sort: value || undefined })}
      onStatusUpdate={(id, nextStatus, reason) =>
        updateMutation.mutate({ id, status: nextStatus, reason })
      }
      isUpdatingStatus={updateMutation.isPending}
    />
  );
}

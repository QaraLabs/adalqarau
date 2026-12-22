import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { ContractLink } from "@/components/indicators/contract-link";
import {
  moneyCell,
  numberCell,
  sortableMetricColumn,
  StandaloneIndicatorTable,
} from "@/components/indicators/standalone-indicator-placeholder";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import { UnitQuantityComparisonDialog } from "@/components/indicators/unit-quantity-comparison-dialog";
import type { UnitQuantityAnomaly } from "@/lib/api/indicators/risk-indicators";
import {
  useRiskIndicatorFilterOptions,
  useUnitQuantityAnomalies,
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
  "/_auth/indicators/unit-quantity-anomalies",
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
  component: UnitQuantityAnomaliesPage,
});

const PAGE_SIZE = 20;

function UnitQuantityAnomaliesPage() {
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
  } = useRiskIndicatorFilterOptions(SortIndicator.UNIT_QUANTITY_ANOMALIES);
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = useUnitQuantityAnomalies(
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
          sort: buildSortCriteria(sort, SortIndicator.UNIT_QUANTITY_ANOMALIES),
        },
  );
  const items = data?.unitQuantityAnomalies ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;

  return (
    <StandaloneIndicatorTable
      indicator="unit-quantity-anomalies"
      label={m.indicator_unit_quantity_anomalies()}
      description={m.risk_indicator_unit_price_anomaly_explanation()}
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
      unloadIndicator={Indicator.UNIT_QUANTITY_ANOMALIES}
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
        sortableMetricColumn<UnitQuantityAnomaly>(
          "REF_ENSTRU_CODE",
          m.risk_indicator_tru(),
          sort,
          updateSort,
          ({ row }) => (
            <TruCodeLabel
              code={row.original.refEnstruCode}
              name={row.original.refEnstruName}
            />
          ),
        ),
        sortableMetricColumn<UnitQuantityAnomaly>(
          "QUANTITY",
          m.risk_indicator_quantity(),
          sort,
          updateSort,
          ({ row }) => numberCell(row.original.quantity, 2),
        ),
        sortableMetricColumn<UnitQuantityAnomaly>(
          "UNIT_PRICE",
          m.risk_indicator_unit_price(),
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.unitPrice),
        ),
        sortableMetricColumn<UnitQuantityAnomaly>(
          "GROUP_AVG_UNIT_PRICE",
          m.risk_indicator_group_average(),
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.groupAvgUnitPrice),
        ),
        sortableMetricColumn<UnitQuantityAnomaly>(
          "ZSCORE",
          m.risk_indicator_z_score(),
          sort,
          updateSort,
          ({ row }) => numberCell(row.original.zscore, 2),
        ),
        sortableMetricColumn<UnitQuantityAnomaly>(
          "GROUP_SIZE",
          m.risk_indicator_group_size(),
          sort,
          updateSort,
          ({ row }) => numberCell(row.original.groupSize),
        ),
      ]}
      renderEvidence={(item) => (
        <div className="space-y-1">
          {item.planEvidence ? (
            <ContractLink id={item.planEvidence.contractId} />
          ) : (
            "—"
          )}
          <UnitQuantityComparisonDialog anomaly={item} />
        </div>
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

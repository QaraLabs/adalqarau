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
import type {
  UnitQuantityAnomaly,
  RiskIndicatorFilters,
} from "@/lib/api/indicators/risk-indicators";
import {
  useUnitQuantityAnomalies,
  useUnitQuantityAnomalyYears,
  useUpdateUnitQuantityAnomaly,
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
  "/_auth/indicators/unit-quantity-anomalies",
)({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    status: z.number().optional().catch(undefined),
    sort: z.string().optional(),
  }),
  component: UnitQuantityAnomaliesPage,
});

const PAGE_SIZE = 20;

function UnitQuantityAnomaliesPage() {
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
    useUnitQuantityAnomalyYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = useUnitQuantityAnomalies(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          sortCriteria: buildSortCriteria(
            sort,
            SortIndicator.UNIT_QUANTITY_ANOMALIES,
          ),
        }
      : null,
  );
  const updateMutation = useUpdateUnitQuantityAnomaly();
  const items = data?.unitQuantityAnomalies ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;

  return (
    <StandaloneIndicatorTable
      label={m.indicator_unit_quantity_anomalies()}
      description={m.risk_indicator_unit_price_anomaly_explanation()}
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

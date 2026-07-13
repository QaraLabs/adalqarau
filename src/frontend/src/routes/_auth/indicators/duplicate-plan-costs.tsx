import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import {
  moneyCell,
  numberCell,
  sortableMetricColumn,
  StandaloneIndicatorTable,
} from "@/components/indicators/standalone-indicator-placeholder";
import type {
  DuplicatePlanCost,
  RiskIndicatorFilters,
} from "@/lib/api/indicators/risk-indicators";
import {
  useDuplicatePlanCosts,
  useDuplicatePlanCostYears,
  useUpdateDuplicatePlanCost,
} from "@/lib/api/indicators/risk-indicators";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { useAuth } from "@/lib/auth-context";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/indicators/duplicate-plan-costs")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    status: z.number().optional().catch(undefined),
    sort: z.string().optional(),
  }),
  component: DuplicatePlanCostsPage,
});

const PAGE_SIZE = 20;

function DuplicatePlanCostsPage() {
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
    useDuplicatePlanCostYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = useDuplicatePlanCosts(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          sortCriteria: buildSortCriteria(
            sort,
            SortIndicator.DUPLICATE_PLAN_COSTS,
          ),
        }
      : null,
  );
  const updateMutation = useUpdateDuplicatePlanCost();
  const items = data?.duplicatePlanCosts ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;

  return (
    <StandaloneIndicatorTable
      label={m.indicator_duplicate_plan_costs()}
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
        sortableMetricColumn<DuplicatePlanCost>(
          "REF_ENSTRU_CODE",
          m.risk_indicator_tru(),
          sort,
          updateSort,
          ({ row }) => (
            <span className="font-mono text-xs">
              {row.original.refEnstruCode || "—"}
            </span>
          ),
        ),
        sortableMetricColumn<DuplicatePlanCost>(
          "DUPLICATE_PRICE",
          m.risk_indicator_price(),
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.duplicatePrice),
        ),
        sortableMetricColumn<DuplicatePlanCost>(
          "DUPLICATE_COUNT",
          m.risk_indicator_duplicates(),
          sort,
          updateSort,
          ({ row }) => numberCell(row.original.duplicateCount),
        ),
        sortableMetricColumn<DuplicatePlanCost>(
          "DUPLICATE_SUM",
          m.risk_indicator_total(),
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.duplicateSum),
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

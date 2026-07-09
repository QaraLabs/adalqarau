import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import {
  moneyCell,
  numberCell,
  sortableMetricColumn,
  StandaloneIndicatorTable,
} from "@/components/indicators/standalone-indicator-placeholder";
import type {
  PrePaymentSumMultiplier,
  RiskIndicatorFilters,
} from "@/lib/api/indicators/risk-indicators";
import {
  usePrePaymentSumMultipliers,
  usePrePaymentSumMultiplierYears,
  useUpdatePrePaymentSumMultiplier,
} from "@/lib/api/indicators/risk-indicators";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { useAuth } from "@/lib/auth-context";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { buildSortCriteria } from "@/lib/sort";

export const Route = createFileRoute(
  "/_auth/indicators/pre-payment-sum-multiplier",
)({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    status: z.number().optional().catch(undefined),
    sort: z.string().optional(),
  }),
  component: PrePaymentSumMultiplierPage,
});

const PAGE_SIZE = 20;

function PrePaymentSumMultiplierPage() {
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
    usePrePaymentSumMultiplierYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = usePrePaymentSumMultipliers(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          sortCriteria: buildSortCriteria(
            sort,
            SortIndicator.PRE_PAYMENT_SUM_MULTIPLIER,
          ),
        }
      : null,
  );
  const updateMutation = useUpdatePrePaymentSumMultiplier();
  const items = data?.prePaymentSumMultipliers ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;

  return (
    <StandaloneIndicatorTable
      label="Pre-payment sum multiplier"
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
        sortableMetricColumn<PrePaymentSumMultiplier>(
          "PREPAYMENT_SUM",
          "Pre-payment",
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.prepaymentSum),
        ),
        sortableMetricColumn<PrePaymentSumMultiplier>(
          "PLAN_SUM",
          "Plan sum",
          sort,
          updateSort,
          ({ row }) => moneyCell(row.original.planSum),
        ),
        sortableMetricColumn<PrePaymentSumMultiplier>(
          "PREPAYMENT_MULTIPLIER",
          "Multiplier",
          sort,
          updateSort,
          ({ row }) => `${numberCell(row.original.prepaymentMultiplier, 1)}x`,
        ),
        sortableMetricColumn<PrePaymentSumMultiplier>(
          "PREPAYMENT_PERCENTAGE",
          "Percent",
          sort,
          updateSort,
          ({ row }) => `${numberCell(row.original.prepaymentPercentage, 1)}%`,
        ),
      ]}
      getEvidence={(item) => (item.planEvidence ? [item.planEvidence] : [])}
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

import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { z } from "zod";
import { ContractLink } from "@/components/indicators/contract-link";
import {
  moneyCell,
  numberCell,
  sortableMetricColumn,
  StandaloneIndicatorTable,
} from "@/components/indicators/standalone-indicator-placeholder";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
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
    truCode: z.string().optional(),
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
    truCode = "",
  } = Route.useSearch();
  const [truCodeInput, setTruCodeInput] = useState(truCode);
  useEffect(() => setTruCodeInput(truCode), [truCode]);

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
          truCode,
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
      description={m.faq_duplicate_plan_costs_description()}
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
            <TruCodeLabel
              code={row.original.refEnstruCode}
              name={row.original.refEnstruName}
            />
          ),
        ),
        sortableMetricColumn<DuplicatePlanCost>(
          "DUPLICATE_PRICE",
          m.risk_indicator_item_sum(),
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
      renderEvidence={(item) => {
        const contractId = item.planEvidence[0]?.contractId;
        return contractId ? (
          <div className="space-y-1 text-xs">
            <ContractLink id={contractId} />
            <p className="text-muted-foreground">
              {m.risk_indicator_repeated_positions({
                count: item.duplicateCount,
              })}
            </p>
          </div>
        ) : (
          "—"
        );
      }}
      filters={
        <div className="flex items-center gap-2">
          <Input
            className="w-40 font-mono"
            aria-label={m.risk_indicator_tru_code_search_label()}
            placeholder={m.risk_indicator_tru_code_placeholder()}
            value={truCodeInput}
            onChange={(event) => setTruCodeInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                update({ truCode: truCodeInput.trim() || undefined });
              }
            }}
          />
          {truCode ? (
            <Button
              type="button"
              variant="outline"
              size="sm"
              aria-label={m.risk_indicator_tru_code_clear_label()}
              onClick={() => {
                setTruCodeInput("");
                update({ truCode: undefined });
              }}
            >
              ×
            </Button>
          ) : null}
        </div>
      }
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

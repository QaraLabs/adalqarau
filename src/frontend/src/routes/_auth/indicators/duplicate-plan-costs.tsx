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
import type { DuplicatePlanCost } from "@/lib/api/indicators/risk-indicators";
import {
  useRiskIndicatorFilterOptions,
  useDuplicatePlanCosts,
} from "@/lib/api/indicators/risk-indicators";
import { SortIndicator } from "@/lib/api/proto";
import type { SearchFilterInput } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/indicators/duplicate-plan-costs")({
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
    tradeMethod: z.string().optional(),
    sort: z.string().optional(),
    truCode: z.string().optional(),
  }),
  component: DuplicatePlanCostsPage,
});

const PAGE_SIZE = 20;

function DuplicatePlanCostsPage() {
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
    truCode = "",
  } = Route.useSearch();
  const [truCodeInput, setTruCodeInput] = useState(truCode);
  useEffect(() => setTruCodeInput(truCode), [truCode]);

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
  } = useRiskIndicatorFilterOptions(SortIndicator.DUPLICATE_PLAN_COSTS);
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = useDuplicatePlanCosts(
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
          sort: buildSortCriteria(sort, SortIndicator.DUPLICATE_PLAN_COSTS),
          truCode,
        },
  );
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
      unloadIndicator={Indicator.DUPLICATE_PLAN_COSTS}
      unloadRequest={{ truCode: truCode || undefined }}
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
      onYearChange={(value) => update({ year: value })}
      onSortChange={(value) => update({ sort: value || undefined })}
    />
  );
}

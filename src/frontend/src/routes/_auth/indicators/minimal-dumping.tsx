import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { DumpingTable } from "@/components/indicators/dumping-table";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import {
  useMinimalDumpingContracts,
  useMinimalDumpingFilterOptions,
} from "@/lib/api/indicators/minimal-dumping";
import { SortIndicator } from "@/lib/api/proto";
import type { SearchFilterInput } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useRegionLabels } from "@/lib/bindings";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  clearIndicatorFilters,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { buildSortCriteria } from "@/lib/sort";

export const Route = createFileRoute("/_auth/indicators/minimal-dumping")({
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
    sort: z.coerce.string().optional(),
    faktTradeMethod: z.coerce.string().optional(),
  }),
  component: MinimalDumpingPage,
});

const PAGE_SIZE = 20;

function MinimalDumpingPage() {
  const copy = useIndicatorCopy();
  const regionLabels = useRegionLabels();
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    month,
    region,
    sort = "",
    faktTradeMethod,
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
  } = useMinimalDumpingFilterOptions();
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = useMinimalDumpingContracts(
    selectedYear == null
      ? null
      : {
          pagination: { page, limit: PAGE_SIZE },
          commonFilters: {
            years: selectedYear === "all" ? [] : [selectedYear],
            months: month ? [month] : [],
            regions: region ? [region] : [],
            search: searchOptions,
            tradeMethods: faktTradeMethod ? [faktTradeMethod] : [],
          },
          sort: buildSortCriteria(sort, SortIndicator.MINIMAL_DUMPING),
        },
  );

  const items = data?.contracts ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;
  const totalCount = pagination?.totalCount ?? (isPageLoading ? undefined : 0);

  return (
    <IndicatorLayout
      indicator="minimal-dumping"
      label={copy.minimalDumping}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
      years={years}
      year={selectedYear}
      allowAllYears
      onYearChange={(v) => update({ year: v })}
      months={filterOptionsData?.options?.months}
      month={month}
      onMonthChange={(v) => update({ month: v })}
      regions={filterOptionsData?.options?.regions}
      region={region}
      onRegionChange={(v) => update({ region: v })}
      tradeMethods={filterOptionsData?.options?.tradeMethods}
      tradeMethod={faktTradeMethod}
      onTradeMethodChange={(v) => update({ faktTradeMethod: v })}
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onClearFilters={() => void navigate({ search: clearIndicatorFilters })}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isPageLoading}
      isFetching={isFetching}
      isError={filterOptionsError || listError}
      onRetry={() => {
        if (filterOptionsError) void refetchFilterOptions();
        if (listError) void refetchList();
      }}
      unloadIndicator={Indicator.MINIMAL_DUMPING}
      sort={sort}
    >
      <DumpingTable
        items={items}
        year={selectedYear}
        region={region}
        sort={sort}
        regionLabels={regionLabels}
        onSortChange={(value) => update({ sort: value || undefined })}
      />
    </IndicatorLayout>
  );
}

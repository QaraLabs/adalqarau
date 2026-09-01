import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractLink } from "@/components/indicators/contract-link";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { buildIndicatorDimensionColumns } from "@/components/indicators/indicator-dimension-column";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { SortableHeader } from "@/components/indicators/sortable-header";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { DataTable } from "@/components/ui/data-table";
import {
  useMinimalDumpingContracts,
  useMinimalDumpingFilterOptions,
} from "@/lib/api/indicators/minimal-dumping";
import { SortIndicator } from "@/lib/api/proto";
import type { SearchFilterInput } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useRegionLabels } from "@/lib/bindings";
import { formatCurrency } from "@/lib/formatters";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";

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
    sort: z.string().optional(),
    faktTradeMethod: z.string().optional(),
  }),
  component: MinimalDumpingPage,
});

const PAGE_SIZE = 20;

function MinimalDumpingPage() {
  const locale = getLocale();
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
  const dimensionColumns = buildIndicatorDimensionColumns<
    (typeof items)[number]
  >({
    year: selectedYear === "all" ? undefined : selectedYear,
    region,
    sort,
    onSortChange: (value) => update({ sort: value || undefined }),
    regionLabels,
  });
  const columns: DataTableColumnDef<(typeof items)[number]>[] = [
    {
      id: "id",
      header: () => (
        <SortableHeader
          field="ID"
          sort={sort}
          onSort={(s) => update({ sort: s })}
        >
          ID
        </SortableHeader>
      ),
      cell: ({ row }) => <ContractLink id={row.original.id} />,
      meta: {
        headerClassName: "w-20 whitespace-nowrap",
        cellClassName:
          "table-cell-nowrap font-mono text-xs whitespace-nowrap text-muted-foreground",
      },
    },
    ...dimensionColumns,
    {
      id: "customer",
      header: copy.customer,
      meta: {
        headerClassName: "w-[300px]",
        cellClassName: "w-[300px] max-w-[300px] whitespace-normal",
      },
      cell: ({ row }) => {
        const name = localizedName(row.original.customer, locale);
        return (
          <>
            <p className="text-sm leading-5 break-words">{name || "—"}</p>
            {row.original.customer?.bin ? (
              <BinLabel bin={row.original.customer.bin} name={name} linkable />
            ) : null}
          </>
        );
      },
    },
    {
      id: "supplier",
      header: copy.supplier,
      meta: {
        headerClassName: "w-[240px]",
        cellClassName: "w-[240px] max-w-[240px] whitespace-normal",
      },
      cell: ({ row }) => {
        const name = localizedName(row.original.supplier, locale);
        return (
          <>
            <p className="text-sm leading-5 break-words">{name || "—"}</p>
            {row.original.supplier?.bin ? (
              <BinLabel bin={row.original.supplier.bin} name={name} linkable />
            ) : null}
          </>
        );
      },
    },
    {
      id: "totalPlannedSum",
      header: () => (
        <SortableHeader
          field="TOTAL_PLANNED_SUM"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.plannedSum}
        </SortableHeader>
      ),
      cell: ({ row }) =>
        row.original.totalPlannedSum != null
          ? formatCurrency(row.original.totalPlannedSum)
          : "—",
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName:
          "table-cell-nowrap text-right text-sm font-medium whitespace-nowrap",
      },
    },
    {
      id: "totalContractSum",
      header: () => (
        <SortableHeader
          field="TOTAL_CONTRACT_SUM"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.sum}
        </SortableHeader>
      ),
      cell: ({ row }) =>
        row.original.totalContractSum != null
          ? formatCurrency(row.original.totalContractSum)
          : "—",
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName:
          "table-cell-nowrap text-right text-sm font-medium whitespace-nowrap",
      },
    },
    {
      id: "dumpingPercentage",
      header: () => (
        <SortableHeader
          field="DUMPING_PERCENTAGE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.dumping}
        </SortableHeader>
      ),
      cell: ({ row }) => (
        <span className="text-sm font-medium text-destructive">
          -{row.original.dumpingPercentage?.toFixed(1) ?? "—"}%
        </span>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right",
      },
    },
    {
      id: "procurementMethod",
      header: copy.procurementMethod,
      cell: ({ row }) => localizedTradeMethod(row.original, locale) || "—",
      meta: {
        headerClassName: "w-[220px]",
        cellClassName:
          "w-[220px] max-w-[220px] text-xs leading-5 break-words text-muted-foreground",
      },
    },
  ];

  return (
    <IndicatorLayout
      label={copy.minimalDumping}
      title={null}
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
      <DataTable
        columns={columns}
        data={items}
        getRowId={(item) => String(item.id)}
        emptyMessage={copy.noData}
      />
    </IndicatorLayout>
  );
}

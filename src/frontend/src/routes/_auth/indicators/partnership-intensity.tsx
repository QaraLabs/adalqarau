import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { buildIndicatorDimensionColumns } from "@/components/indicators/indicator-dimension-column";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { RelatedContractsDialog } from "@/components/indicators/related-contracts-dialog";
import { SortableHeader } from "@/components/indicators/sortable-header";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { DataTable } from "@/components/ui/data-table";
import {
  usePartnershipContracts,
  usePartnershipIntensityFilterOptions,
  usePartnershipIntensities,
} from "@/lib/api/indicators/partnership-intensity";
import { SortIndicator } from "@/lib/api/proto";
import type { SearchFilterInput } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useRegionLabels } from "@/lib/bindings";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/indicators/partnership-intensity")(
  {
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
    }),
    component: PartnershipIntensityPage,
  },
);

const PAGE_SIZE = 20;

function PartnershipContractsDialog({
  customerBin,
  supplierBin,
  year,
  count,
}: {
  customerBin: string;
  supplierBin: string;
  year: number;
  count: number;
}) {
  const copy = useIndicatorCopy();
  const [open, setOpen] = useState(false);
  const [page, setPage] = useState(1);
  const { data, isLoading, isError } = usePartnershipContracts(
    {
      customerBin,
      supplierBin,
      year,
      pagination: { page, limit: PAGE_SIZE },
    },
    open && !!customerBin && !!supplierBin,
  );

  return (
    <RelatedContractsDialog
      title={copy.partnershipContracts}
      count={count}
      contracts={data?.contracts ?? []}
      open={open}
      onOpenChange={setOpen}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isError={isError}
    />
  );
}

function PartnershipIntensityPage() {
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
  } = usePartnershipIntensityFilterOptions();
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = usePartnershipIntensities(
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
          sort: buildSortCriteria(sort, SortIndicator.PARTNERSHIP_INTENSITY),
        },
  );

  const items = data?.pairs ?? [];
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
      cell: ({ row }) => String(row.original.id),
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
        headerClassName: "w-[320px]",
        cellClassName: "w-[320px] max-w-[320px] whitespace-normal",
      },
      cell: ({ row }) => (
        <div>
          <p className="text-sm leading-5 break-words">
            {localizedName(row.original.customer, locale) || "—"}
          </p>
          {row.original.customer?.bin && (
            <BinLabel
              bin={row.original.customer.bin}
              name={localizedName(row.original.customer, locale)}
              linkable
            />
          )}
        </div>
      ),
    },
    {
      id: "supplier",
      header: copy.supplier,
      meta: {
        headerClassName: "w-[280px]",
        cellClassName: "w-[280px] max-w-[280px] whitespace-normal",
      },
      cell: ({ row }) => (
        <div>
          <p className="text-sm leading-5 break-words">
            {localizedName(row.original.supplier, locale) || "—"}
          </p>
          {row.original.supplier?.bin && (
            <BinLabel
              bin={row.original.supplier.bin}
              name={localizedName(row.original.supplier, locale)}
              linkable
            />
          )}
        </div>
      ),
    },
    {
      accessorKey: "customerPercentage",
      header: () => (
        <SortableHeader
          field="CUSTOMER_PERCENTAGE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.customerPercent}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right",
      },
      cell: ({ row }) => (
        <span className="text-xs font-medium">
          {row.original.customerPercentage != null
            ? `${row.original.customerPercentage.toFixed(1)}%`
            : "—"}
        </span>
      ),
    },
    {
      accessorKey: "supplierPercentage",
      header: () => (
        <SortableHeader
          field="SUPPLIER_PERCENTAGE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.supplierPercent}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right",
      },
      cell: ({ row }) => (
        <span className="text-xs font-medium">
          {row.original.supplierPercentage != null
            ? `${row.original.supplierPercentage.toFixed(1)}%`
            : "—"}
        </span>
      ),
    },
    {
      accessorKey: "count",
      header: () => (
        <SortableHeader
          field="COUNT"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.contracts}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right",
      },
      cell: ({ row }) => (
        <PartnershipContractsDialog
          customerBin={row.original.customer?.bin ?? ""}
          supplierBin={row.original.supplier?.bin ?? ""}
          year={
            row.original.year ??
            (selectedYear === "all" ? 0 : (selectedYear ?? 0))
          }
          count={row.original.count ?? 0}
        />
      ),
    },
  ];

  return (
    <IndicatorLayout
      indicator="partnership-intensity"
      label={copy.partnershipIntensity}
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
      tradeMethod={tradeMethod}
      onTradeMethodChange={(v) => update({ tradeMethod: v })}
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
      unloadIndicator={Indicator.PARTNERSHIP_INTENSITY}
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

import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractFragmentationContractsDialog } from "@/components/indicators/contract-fragmentation-contracts-dialog";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { buildIndicatorDimensionColumns } from "@/components/indicators/indicator-dimension-column";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { SortableHeader } from "@/components/indicators/sortable-header";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { DataTable } from "@/components/ui/data-table";
import { Input } from "@/components/ui/input";
import {
  useContractFragmentations,
  useContractFragmentationFilterOptions,
} from "@/lib/api/indicators/contract-fragmentation";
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

export const Route = createFileRoute(
  "/_auth/indicators/contract-fragmentation",
)({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    exactId: z.coerce
      .string()
      .refine(
        (value) =>
          /^[1-9]\d{0,18}$/.test(value) &&
          BigInt(value) <= 9223372036854775807n,
      )
      .optional()
      .catch(undefined),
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
    truCode: z.string().optional(),
  }),
  component: ContractFragmentationPage,
});

const PAGE_SIZE = 20;

function ContractFragmentationPage() {
  const locale = getLocale();
  const copy = useIndicatorCopy();
  const regionLabels = useRegionLabels();
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    exactId,
    searchText: routeSearchText,
    searchVariant: routeSearchVariant,
    year,
    month,
    region,
    sort = "",
    faktTradeMethod,
    truCode = "",
  } = Route.useSearch();
  const searchText = exactId == null ? (routeSearchText ?? "") : exactId;
  const searchVariant =
    exactId == null ? (routeSearchVariant ?? "customer") : "id";
  const [truCodeInput, setTruCodeInput] = useState(truCode);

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
  } = useContractFragmentationFilterOptions();
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = useContractFragmentations(
    selectedYear == null
      ? null
      : {
          pagination: { page, limit: PAGE_SIZE },
          exactId: exactId == null ? undefined : BigInt(exactId),
          commonFilters: {
            years: selectedYear === "all" ? [] : [selectedYear],
            months: month ? [month] : [],
            regions: region ? [region] : [],
            search: searchOptions,
            tradeMethods: faktTradeMethod ? [faktTradeMethod] : [],
          },
          truCode: truCode || undefined,
          sort: buildSortCriteria(sort, SortIndicator.CONTRACT_FRAGMENTATION),
        },
  );

  const items = data?.contractFragmentations ?? [];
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
        cellClassName: "font-mono text-xs text-muted-foreground",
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
        headerClassName: "w-[260px]",
        cellClassName: "w-[260px] max-w-[260px] whitespace-normal",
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
      accessorKey: "refEnstruCode",
      header: copy.truCode,
      meta: {
        headerClassName: "w-36 whitespace-nowrap",
        cellClassName: "whitespace-nowrap",
      },
      cell: ({ row }) => (
        <TruCodeLabel
          code={row.original.refEnstruCode}
          name={row.original.refEnstruName}
        />
      ),
    },
    {
      id: "procurementMethod",
      header: copy.procurementMethod,
      meta: {
        headerClassName: "w-[220px]",
        cellClassName:
          "w-[220px] max-w-[220px] text-xs leading-5 break-words text-muted-foreground",
      },
      cell: ({ row }) => localizedTradeMethod(row.original, locale) || "—",
    },
    {
      accessorKey: "contractCount",
      header: () => (
        <SortableHeader
          field="COUNT"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.count}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm font-medium",
      },
      cell: ({ row }) => row.original.contractCount ?? "—",
    },
    {
      accessorKey: "totalSum",
      header: copy.sum,
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm font-medium whitespace-nowrap",
      },
      cell: ({ row }) =>
        row.original.totalSum != null
          ? formatCurrency(row.original.totalSum)
          : "—",
    },
    {
      id: "contracts",
      header: copy.contracts,
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName: "whitespace-nowrap",
      },
      cell: ({ row }) => (
        <ContractFragmentationContractsDialog
          contracts={row.original.contracts}
        />
      ),
    },
  ];

  const truFilter = (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-1">
        <Input
          className="w-32 font-mono"
          placeholder={copy.truCodePlaceholder}
          value={truCodeInput}
          onChange={(e) => setTruCodeInput(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              update({ truCode: truCodeInput.trim() || undefined });
            }
          }}
        />
        {truCode && (
          <button
            className="h-8 rounded-2xl border px-3 text-sm text-muted-foreground hover:bg-muted"
            onClick={() => {
              setTruCodeInput("");
              update({ truCode: undefined });
            }}
          >
            ×
          </button>
        )}
      </div>
    </div>
  );

  return (
    <IndicatorLayout
      indicator="contract-fragmentation"
      label={copy.contractFragmentation}
      title={null}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) =>
        update({ searchVariant: v, exactId: undefined })
      }
      onSearchTextChange={(v) =>
        update({ searchText: v || undefined, exactId: undefined })
      }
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
      unloadIndicator={Indicator.CONTRACT_FRAGMENTATION}
      sort={sort}
      unloadRequest={{
        truCode: truCode || undefined,
        exactId: exactId == null ? undefined : BigInt(exactId),
      }}
      filters={
        <div className="flex flex-wrap items-end gap-3">{truFilter}</div>
      }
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

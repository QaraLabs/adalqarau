import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractLink } from "@/components/indicators/contract-link";
import { ContractSumIncreaseHistoryDialog } from "@/components/indicators/contract-sum-increase-history-dialog";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { MethodPicker } from "@/components/indicators/method-picker";
import { SortableHeader } from "@/components/indicators/sortable-header";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { DataTable } from "@/components/ui/data-table";
import {
  useContractSumIncreases,
  useContractSumIncreaseFaktTradeMethods,
  useContractSumIncreaseYears,
  useUpdateContractSumIncrease,
} from "@/lib/api/indicators/contract-sum-increase";
import type { ContractSumIncreaseFilters } from "@/lib/api/indicators/contract-sum-increase";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/indicators/contract-sum-increase")(
  {
    validateSearch: z.object({
      page: z.number().optional().catch(undefined),
      searchText: z.coerce.string().optional(),
      searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
      year: z.number().optional().catch(undefined),
      status: z.number().optional().catch(undefined),
      sort: z.string().optional(),
      faktTradeMethod: z.string().optional(),
    }),
    component: ContractSumIncreasePage,
  },
);

const PAGE_SIZE = 20;

function ContractSumIncreasePage() {
  const isViewer = useAuth().isViewer;
  const locale = getLocale();
  const copy = useIndicatorCopy();
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    status,
    sort = "",
    faktTradeMethod,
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

  const { data: methodsData } = useContractSumIncreaseFaktTradeMethods();

  const searchOptions: ContractSumIncreaseFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data: yearsData, isPending: yearsPending } =
    useContractSumIncreaseYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = useContractSumIncreases(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          sortCriteria: buildSortCriteria(
            sort,
            SortIndicator.CONTRACT_SUM_INCREASE,
          ),
          faktTradeMethod,
        }
      : null,
  );
  const updateMutation = useUpdateContractSumIncrease();

  const items = data?.contractSumIncreases ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;
  const totalCount = pagination?.totalCount ?? (isPageLoading ? undefined : 0);
  const columns: ColumnDef<(typeof items)[number]>[] = [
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
    {
      id: "firstId",
      header: () => (
        <SortableHeader
          field="FIRST_ID"
          sort={sort}
          onSort={(s) => update({ sort: s })}
        >
          {copy.mainContract}
        </SortableHeader>
      ),
      cell: ({ row }) =>
        row.original.firstId ? <ContractLink id={row.original.firstId} /> : "—",
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName: "table-cell-nowrap",
      },
    },
    {
      id: "lastId",
      header: () => (
        <SortableHeader
          field="LAST_ID"
          sort={sort}
          onSort={(s) => update({ sort: s })}
        >
          {copy.additionalAgreement}
        </SortableHeader>
      ),
      cell: ({ row }) =>
        row.original.lastId ? <ContractLink id={row.original.lastId} /> : "—",
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName: "table-cell-nowrap",
      },
    },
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
        headerClassName: "w-[260px]",
        cellClassName: "w-[260px] max-w-[260px] whitespace-normal",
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
      id: "contractSumDiffPercent",
      header: () => (
        <SortableHeader
          field="CONTRACT_SUM_DIFF_PERCENT"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.sumChange}
        </SortableHeader>
      ),
      cell: ({ row }) =>
        row.original.contractSumDiffPercent != null
          ? `+${row.original.contractSumDiffPercent.toFixed(1)}%`
          : "—",
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right text-sm font-medium",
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
    ...(!isViewer
      ? [
          {
            id: "status",
            header: copy.status,
            cell: ({ row }) => (
              <StatusBadge
                status={row.original.status ?? 1}
                reason={row.original.reason}
                assignedToName={row.original.assignedToName}
              />
            ),
            meta: {
              headerClassName: "w-[140px] whitespace-nowrap",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
          } satisfies ColumnDef<(typeof items)[number]>,
          {
            id: "action",
            header: copy.action,
            cell: ({ row }) => (
              <div className="flex items-center gap-2">
                <ContractSumIncreaseHistoryDialog
                  rootContractId={row.original.firstId || row.original.id}
                />
                <StatusActions
                  currentStatus={row.original.status ?? 1}
                  onStatusChange={(s, r) =>
                    updateMutation.mutate({
                      id: BigInt(row.original.id),
                      status: s,
                      reason: r,
                    })
                  }
                  disabled={updateMutation.isPending}
                />
              </div>
            ),
            meta: {
              headerClassName: "w-[160px] whitespace-nowrap",
              cellClassName: "whitespace-nowrap",
            },
          } satisfies ColumnDef<(typeof items)[number]>,
        ]
      : []),
  ];

  return (
    <IndicatorLayout
      label={copy.contractSumIncrease}
      title={null}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
      years={years}
      year={selectedYear}
      onYearChange={(v) => update({ year: v || undefined })}
      status={selectedStatus}
      onStatusChange={
        isViewer ? undefined : (v) => update({ status: v || undefined })
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isPageLoading}
      isFetching={isFetching}
      unloadIndicator={Indicator.CONTRACT_SUM_INCREASE}
      filters={
        <MethodPicker
          value={faktTradeMethod}
          onChange={(v) => update({ faktTradeMethod: v || undefined })}
          methods={methodsData?.faktTradeMethods}
        />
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

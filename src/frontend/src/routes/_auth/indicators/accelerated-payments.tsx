import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractLink } from "@/components/indicators/contract-link";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { SortableHeader } from "@/components/indicators/sortable-header";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { DataTable } from "@/components/ui/data-table";
import {
  useAcceleratedPayments,
  useAcceleratedPaymentsYears,
  useUpdateAcceleratedPayment,
} from "@/lib/api/indicators/accelerated-payments";
import type { AcceleratedPaymentsFilters } from "@/lib/api/indicators/accelerated-payments";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency, formatDate } from "@/lib/formatters";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/indicators/accelerated-payments")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    status: z.number().optional().catch(undefined),
    sort: z.string().optional(),
  }),
  component: AcceleratedPaymentsPage,
});

const PAGE_SIZE = 20;

function AcceleratedPaymentsPage() {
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

  const searchOptions: AcceleratedPaymentsFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data: yearsData, isPending: yearsPending } =
    useAcceleratedPaymentsYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = useAcceleratedPayments(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          sortCriteria: buildSortCriteria(
            sort,
            SortIndicator.ACCELERATED_PAYMENTS,
          ),
        }
      : null,
  );
  const updateMutation = useUpdateAcceleratedPayment();

  const items = data?.payments ?? [];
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
      id: "contractNumberSys",
      header: () => (
        <SortableHeader
          field="CONTRACT_NUMBER_SYS"
          sort={sort}
          onSort={(s) => update({ sort: s })}
        >
          {copy.contractNumber}
        </SortableHeader>
      ),
      cell: ({ row }) => (
        <ContractLink
          id={row.original.id}
          label={row.original.contractNumberSys || String(row.original.id)}
        />
      ),
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName: "table-cell-nowrap font-mono text-xs",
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
      id: "crdate",
      header: () => (
        <SortableHeader
          field="CRDATE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
        >
          {copy.createdAt}
        </SortableHeader>
      ),
      cell: ({ row }) => formatDate(row.original.crdate),
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName:
          "table-cell-nowrap text-sm whitespace-nowrap text-muted-foreground",
      },
    },
    {
      id: "payDate",
      header: () => (
        <SortableHeader
          field="PAY_DATE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
        >
          {copy.paymentDate}
        </SortableHeader>
      ),
      cell: ({ row }) => formatDate(row.original.payDate),
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName:
          "table-cell-nowrap text-sm whitespace-nowrap text-muted-foreground",
      },
    },
    {
      id: "paySum",
      header: () => (
        <SortableHeader
          field="PAY_SUM"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.paymentAmount}
        </SortableHeader>
      ),
      cell: ({ row }) =>
        row.original.paySum != null ? formatCurrency(row.original.paySum) : "—",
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
            ),
            meta: {
              headerClassName: "w-[160px] whitespace-nowrap",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
          } satisfies ColumnDef<(typeof items)[number]>,
        ]
      : []),
  ];

  return (
    <IndicatorLayout
      label={copy.acceleratedPayments}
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
      unloadIndicator={Indicator.ACCELERATED_PAYMENTS}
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

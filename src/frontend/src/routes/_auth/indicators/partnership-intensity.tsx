import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { RelatedContractsDialog } from "@/components/indicators/related-contracts-dialog";
import { SortableHeader } from "@/components/indicators/sortable-header";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { DataTable } from "@/components/ui/data-table";
import {
  usePartnershipContracts,
  usePartnershipIntensities,
  useUpdatePartnershipIntensity,
} from "@/lib/api/indicators/partnership-intensity";
import type { PartnershipIntensityFilters } from "@/lib/api/indicators/partnership-intensity";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useIndicatorsByYear } from "@/lib/api/visualization";
import { useAuth } from "@/lib/auth-context";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/indicators/partnership-intensity")(
  {
    validateSearch: z.object({
      page: z.number().optional().catch(undefined),
      searchText: z.coerce.string().optional(),
      searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
      year: z.number().optional().catch(undefined),
      status: z.number().optional().catch(undefined),
      sort: z.string().optional(),
    }),
    component: PartnershipIntensityPage,
  },
);

const PAGE_SIZE = 20;
const PARTNERSHIP_INTENSITY_INDICATOR = "PARTNERSHIP_INTENSITY";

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

  const searchOptions: PartnershipIntensityFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data: indicatorsByYearData, isPending: yearsPending } =
    useIndicatorsByYear();
  const years = getSortedYearsDesc(
    indicatorsByYearData?.indicators
      .find(
        (indicator) => indicator.indicator === PARTNERSHIP_INTENSITY_INDICATOR,
      )
      ?.years.filter((item) => Number(item.count) > 0)
      .map((item) => item.year),
  );
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = usePartnershipIntensities(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          sortCriteria: buildSortCriteria(
            sort,
            SortIndicator.PARTNERSHIP_INTENSITY,
          ),
        }
      : null,
  );
  const updateMutation = useUpdatePartnershipIntensity();

  const items = data?.pairs ?? [];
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
          year={row.original.year ?? selectedYear ?? 0}
          count={row.original.count ?? 0}
        />
      ),
    },
    ...(!isViewer
      ? [
          {
            accessorKey: "status",
            header: copy.status,
            meta: {
              headerClassName: "w-[140px] whitespace-nowrap",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
            cell: ({ row }) => (
              <StatusBadge
                status={row.original.status ?? 1}
                reason={row.original.reason}
                assignedToName={row.original.assignedToName}
              />
            ),
          } satisfies ColumnDef<(typeof items)[number]>,
          {
            id: "actions",
            header: copy.action,
            meta: {
              headerClassName: "w-[160px] whitespace-nowrap",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
            cell: ({ row }) => (
              <StatusActions
                currentStatus={row.original.status ?? 1}
                onStatusChange={(status, reason) =>
                  updateMutation.mutate({
                    id: BigInt(row.original.id),
                    status,
                    reason,
                  })
                }
                disabled={updateMutation.isPending}
              />
            ),
          } satisfies ColumnDef<(typeof items)[number]>,
        ]
      : []),
  ];

  return (
    <IndicatorLayout
      label={copy.partnershipIntensity}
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
      unloadIndicator={Indicator.PARTNERSHIP_INTENSITY}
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

import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import { useState } from "react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractFragmentationContractsDialog } from "@/components/indicators/contract-fragmentation-contracts-dialog";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { MethodPicker } from "@/components/indicators/method-picker";
import { SortableHeader } from "@/components/indicators/sortable-header";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { DataTable } from "@/components/ui/data-table";
import { Input } from "@/components/ui/input";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency } from "@/lib/formatters";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";
import {
  useContractFragmentations,
  useContractFragmentationYears,
  useUpdateContractFragmentation,
} from "@/shared/api/indicators/contract-fragmentation";
import type { ContractFragmentationFilters } from "@/shared/api/indicators/contract-fragmentation";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute(
  "/_auth/indicators/contract-fragmentation",
)({
  validateSearch: zodValidator(
    z.object({
      page: z.number().optional().catch(undefined),
      searchText: z.coerce.string().optional(),
      searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
      year: z.number().optional().catch(undefined),
      status: z.number().optional().catch(undefined),
      sort: z.string().optional(),
      faktTradeMethod: z.string().optional(),
      truCode: z.string().optional(),
    }),
  ),
  component: ContractFragmentationPage,
});

const PAGE_SIZE = 20;

function ContractFragmentationPage() {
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
    truCode = "",
  } = Route.useSearch();
  const [truCodeInput, setTruCodeInput] = useState(truCode);

  function update(updates: Record<string, unknown>, resetPage = true) {
    void navigate({
      search: (prev: Record<string, unknown>) => ({
        ...prev,
        ...updates,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  }

  const searchOptions: ContractFragmentationFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data, isLoading, isFetching } = useContractFragmentations({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? 0,
    status,
    faktTradeMethod,
    truCode: truCode || undefined,
    sortCriteria: buildSortCriteria(sort, SortIndicator.CONTRACT_FRAGMENTATION),
  });
  const { data: yearsData } = useContractFragmentationYears();
  const updateMutation = useUpdateContractFragmentation();

  const items = data?.contractFragmentations ?? [];
  const pagination = data?.page;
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
        cellClassName: "font-mono text-xs text-muted-foreground",
      },
    },
    {
      id: "customer",
      header: copy.customer,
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
      cell: ({ row }) =>
        row.original.refEnstruCode ? (
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger asChild>
                <span className="cursor-help font-mono text-xs underline decoration-dotted">
                  {row.original.refEnstruCode}
                </span>
              </TooltipTrigger>
              <TooltipContent>
                <p className="max-w-xs text-xs">
                  {row.original.refEnstruName ?? row.original.refEnstruCode}
                </p>
              </TooltipContent>
            </Tooltip>
          </TooltipProvider>
        ) : (
          "—"
        ),
    },
    {
      id: "procurementMethod",
      header: copy.procurementMethod,
      meta: {
        cellClassName: "text-xs leading-5 break-words text-muted-foreground",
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
    {
      accessorKey: "status",
      header: copy.status,
      meta: {
        headerClassName: "w-[140px] whitespace-nowrap",
        cellClassName: "whitespace-nowrap",
      },
      cell: ({ row }) => (
        <StatusBadge
          status={row.original.status ?? 1}
          reason={row.original.reason}
          assignedToName={row.original.assignedToName}
        />
      ),
    },
    ...(!isViewer
      ? [
          {
            id: "actions",
            header: copy.action,
            meta: {
              headerClassName: "w-[160px] whitespace-nowrap",
              cellClassName: "whitespace-nowrap",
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

  const truFilter = (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-1">
        <Input
          className="h-10 w-32 font-mono text-sm"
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
            className="h-10 rounded-lg border px-3 text-sm text-muted-foreground hover:bg-muted"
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
      label={copy.contractFragmentation}
      showTitle={false}
      totalCount={pagination?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
      years={yearsData?.years}
      year={year}
      onYearChange={(v) => update({ year: v || undefined })}
      status={status}
      onStatusChange={(v) => update({ status: v || undefined })}
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isLoading}
      isFetching={isFetching}
      unloadIndicator={Indicator.CONTRACT_FRAGMENTATION}
      extraFilters={
        <div className="flex flex-wrap items-end gap-3">
          <MethodPicker
            value={faktTradeMethod}
            onChange={(v) => update({ faktTradeMethod: v || undefined })}
          />
          {truFilter}
        </div>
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

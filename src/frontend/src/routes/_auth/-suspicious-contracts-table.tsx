import type { ColumnDef } from "@tanstack/react-table";
import { Link } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight, ExternalLink } from "lucide-react";
import { LoadingRows } from "@/components/data-state";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { RiskBadge } from "@/components/risk-badge";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import {
  formatCurrency,
  formatRelativeTime,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  customerName,
  formatContribution,
  getActiveFactors,
  getFactorLabel,
  getRiskInfo,
  riskToneFromScore,
  supplierName,
} from "./-suspicious-contracts.view-model";

export type SuspiciousContractsTableViewModel = {
  copy: SuspiciousContractsCopy;
  locale: Locale;
  items: SuspiciousContract[];
  isLoading: boolean;
  isViewer: boolean;
  mutationPending: boolean;
  selectedId: bigint | null;
  sortBy: string;
  sortOrder: "asc" | "desc";
  formattedTotal: string;
  page: number;
  totalPages: number;
};

type SuspiciousContractsTableActions = {
  toggleSort: (field: string) => void;
  changePage: (page: number) => void;
  selectContract: (id: bigint | null) => void;
  changeStatus: (contract: SuspiciousContract, status: number) => void;
};

export function SuspiciousContractsTable({
  view,
  actions,
}: {
  view: SuspiciousContractsTableViewModel;
  actions: SuspiciousContractsTableActions;
}) {
  const {
    copy,
    locale,
    items: displayedItems,
    isLoading,
    isViewer,
    mutationPending,
    selectedId,
    sortBy,
    sortOrder,
    formattedTotal,
    page,
    totalPages,
  } = view;
  const { toggleSort, selectContract, changeStatus } = actions;
  const sortIcon = (field: string) => {
    if (sortBy !== field) return "↕";
    return sortOrder === "desc" ? "↓" : "↑";
  };
  const handleStatusChange = changeStatus;
  const setVerdictMutation = { isPending: mutationPending };
  const columns: ColumnDef<SuspiciousContract>[] = [
    {
      accessorKey: "contractNumber",
      header: copy.contractNumber,
      meta: {
        headerClassName: "min-w-[180px]",
        cellClassName: "table-cell-nowrap",
      },
      cell: ({ row }) => {
        const contract = row.original;
        return (
          <a
            href={createContractURL(contract.contractId)}
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-1 font-mono text-xs text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
            onClick={(event) => event.stopPropagation()}
          >
            <span
              className="max-w-[240px] break-words whitespace-normal"
              title={contract.contractNumber || String(contract.contractId)}
            >
              {contract.contractNumber || String(contract.contractId)}
            </span>
            <ExternalLink className="h-3 w-3 shrink-0 opacity-60" />
          </a>
        );
      },
    },
    {
      accessorKey: "customerBin",
      header: copy.customer,
      meta: {
        headerClassName: "w-[260px]",
        cellClassName: "w-[260px] max-w-[260px] whitespace-normal",
      },
      cell: ({ row }) => {
        const contract = row.original;
        const localizedCustomerName = customerName(contract, locale);
        return contract.customerBin ? (
          <Link
            to="/indicators/company-search"
            search={{ bin: contract.customerBin }}
            className="block text-sm leading-5 break-words text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
            title={localizedCustomerName || contract.customerBin}
            onClick={(event) => event.stopPropagation()}
          >
            {localizedCustomerName
              ? `${localizedCustomerName} (${contract.customerBin})`
              : contract.customerBin}
          </Link>
        ) : (
          <span className="text-sm text-muted-foreground">—</span>
        );
      },
    },
    {
      accessorKey: "supplierBin",
      header: copy.supplier,
      meta: {
        headerClassName: "w-[240px]",
        cellClassName: "w-[240px] max-w-[240px] whitespace-normal",
      },
      cell: ({ row }) => {
        const contract = row.original;
        const localizedSupplierName = supplierName(contract, locale);
        return contract.supplierBin ? (
          <Link
            to="/indicators/company-search"
            search={{ bin: contract.supplierBin }}
            className="block text-sm leading-5 break-words text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
            title={localizedSupplierName || contract.supplierBin}
            onClick={(event) => event.stopPropagation()}
          >
            {localizedSupplierName
              ? `${localizedSupplierName} (${contract.supplierBin})`
              : contract.supplierBin}
          </Link>
        ) : (
          <span className="text-sm text-muted-foreground">—</span>
        );
      },
    },
    {
      accessorKey: "contractSum",
      header: () => (
        <button
          className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
          onClick={() => toggleSort("contractSum")}
        >
          {copy.sum}
          <span className="text-muted-foreground">
            {sortIcon("contractSum")}
          </span>
        </button>
      ),
      meta: {
        headerClassName: "min-w-[140px]",
        cellClassName:
          "table-cell-nowrap text-sm font-medium whitespace-nowrap",
      },
      cell: ({ row }) =>
        row.original.contractSum
          ? formatCurrency(row.original.contractSum)
          : "—",
    },
    {
      accessorKey: "score",
      header: () => (
        <button
          className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
          onClick={() => toggleSort("score")}
        >
          {copy.score}
          <span className="text-muted-foreground">{sortIcon("score")}</span>
        </button>
      ),
      meta: {
        headerClassName: "min-w-[120px]",
        cellClassName: "table-cell-nowrap",
      },
      cell: ({ row }) => {
        const contract = row.original;
        const riskInfo = getRiskInfo(contract.riskLevel, copy);
        return (
          <div className="flex items-center gap-1.5">
            <RiskBadge tone={riskToneFromScore(contract.score)}>
              {contract.score}
            </RiskBadge>
            <span className="hidden text-xs text-muted-foreground md:block">
              {riskInfo.label}
            </span>
          </div>
        );
      },
    },
    ...(!isViewer
      ? [
          {
            accessorKey: "contractVerdict",
            header: copy.status,
            meta: {
              headerClassName: "min-w-[130px]",
              cellClassName: "table-cell-nowrap",
            },
            cell: ({ row }) => (
              <StatusBadge
                status={row.original.contractVerdict}
                reason={row.original.verdictComment}
                assignedToName={row.original.verdictUpdatedByName}
              />
            ),
          } satisfies ColumnDef<SuspiciousContract>,
        ]
      : []),
    ...(!isViewer
      ? [
          {
            id: "actions",
            header: "",
            meta: {
              headerClassName: "w-14",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
            cell: ({ row }) => (
              <StatusActions
                currentStatus={row.original.contractVerdict}
                onStatusChange={(status) =>
                  handleStatusChange(row.original, status)
                }
                disabled={setVerdictMutation.isPending}
              />
            ),
          } satisfies ColumnDef<SuspiciousContract>,
        ]
      : []),
    {
      id: "mainRisks",
      header: copy.mainRisks,
      meta: {
        headerClassName: "w-[260px]",
        cellClassName: "w-[260px] max-w-[260px] whitespace-normal",
      },
      cell: ({ row }) => {
        const contract = row.original;
        const activeFactors = getActiveFactors(contract);
        const topFactor = activeFactors[0];
        if (contract.topReasons.length === 0 && !topFactor) {
          return <span className="text-sm text-muted-foreground">—</span>;
        }
        return (
          <div className="space-y-1.5">
            {topFactor ? (
              <div className="flex items-center gap-2 text-xs">
                <span className="rounded-md border border-amber-500/20 bg-amber-500/10 px-1.5 py-0.5 font-medium text-amber-700 dark:text-amber-300">
                  {getFactorLabel(topFactor.factor, copy)}
                </span>
                <span className="font-medium text-amber-700 dark:text-amber-300">
                  {formatContribution(topFactor.contribution)}
                </span>
              </div>
            ) : null}
            {contract.topReasons.length > 0 ? (
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <div className="flex cursor-default items-center gap-1 text-sm">
                      <span className="leading-5 break-words">
                        {contract.topReasons[0]}
                      </span>
                      {contract.topReasons.length > 1 ? (
                        <span className="shrink-0 text-xs text-muted-foreground">
                          +{contract.topReasons.length - 1}
                        </span>
                      ) : null}
                    </div>
                  </TooltipTrigger>
                  <TooltipContent className="max-w-xs">
                    <ul className="space-y-1">
                      {contract.topReasons.map((reason, index) => (
                        <li key={index} className="text-xs">
                          {reason}
                        </li>
                      ))}
                    </ul>
                  </TooltipContent>
                </Tooltip>
              </TooltipProvider>
            ) : null}
          </div>
        );
      },
    },
    {
      accessorKey: "lastUpdateDate",
      header: () => (
        <button
          className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
          onClick={() => toggleSort("lastUpdateDate")}
        >
          {copy.updated}
          <span className="text-muted-foreground">
            {sortIcon("lastUpdateDate")}
          </span>
        </button>
      ),
      meta: {
        headerClassName: "min-w-[120px]",
        cellClassName:
          "table-cell-nowrap text-xs whitespace-nowrap text-muted-foreground",
      },
      cell: ({ row }) =>
        formatRelativeTime(timestampToDate(row.original.lastUpdateDate)),
    },
  ];

  return (
    <>
      {isLoading ? (
        <LoadingRows />
      ) : (
        <DataTable
          columns={columns}
          data={displayedItems}
          getRowId={(contract) => String(contract.contractId)}
          emptyMessage={copy.noContracts}
          className="min-w-0"
          getRowClassName={(row) =>
            `cursor-pointer ${
              row.original.contractId === selectedId ? "bg-muted/50" : ""
            }`
          }
          onRowClick={(row) => {
            const id = row.original.contractId;
            selectContract(id === selectedId ? null : id);
          }}
        />
      )}

      {/* Pagination */}
      <div className="flex items-center justify-between">
        <p className="text-xs text-muted-foreground">
          {copy.pagination(
            formattedTotal,
            displayedItems.length,
            page,
            totalPages,
          )}
        </p>
        <div className="flex gap-1">
          <Button
            variant="outline"
            size="sm"
            onClick={() => actions.changePage(Math.max(1, page - 1))}
            disabled={page <= 1}
          >
            <ChevronLeft data-icon="inline-start" />
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => actions.changePage(Math.min(totalPages, page + 1))}
            disabled={page >= totalPages}
          >
            <ChevronRight data-icon="inline-start" />
          </Button>
        </div>
      </div>
    </>
  );
}

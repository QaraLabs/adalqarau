import type { ColumnDef } from "@tanstack/react-table";
import type { ReactNode } from "react";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractLink } from "@/components/indicators/contract-link";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { SortableHeader } from "@/components/indicators/sortable-header";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { TestingFeatureBadge } from "@/components/testing-feature-badge";
import { DataTable } from "@/components/ui/data-table";
import type { RiskIndicatorPlanEvidence } from "@/lib/api/indicators/risk-indicators";
import { IndicatorStatus } from "@/lib/api/proto";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency, formatDate, formatNumber } from "@/lib/formatters";
import { localizedName } from "@/lib/localized-domain";
import { getLocale } from "@/paraglide/runtime.js";

type SearchVariant = "id" | "customer" | "supplier";

export type StandaloneIndicatorRow = {
  id: bigint;
  customer?: {
    bin?: string;
    name?: string | null;
    nameKk?: string | null;
  };
  supplier?: {
    bin?: string;
    name?: string | null;
    nameKk?: string | null;
  };
  status: number;
  reason?: string;
  assignedToName?: string;
};

type EvidenceRendererProps<TItem> =
  | {
      getEvidence: (item: TItem) => RiskIndicatorPlanEvidence[];
      renderEvidence?: never;
    }
  | {
      getEvidence?: never;
      renderEvidence: (item: TItem) => ReactNode;
    };

type StandaloneIndicatorTableProps<TItem extends StandaloneIndicatorRow> = {
  label: string;
  description?: string;
  page: number;
  searchText: string;
  searchVariant: SearchVariant;
  year?: number;
  status?: number;
  sort: string;
  years: number[];
  totalCount?: number | bigint;
  totalPages: number;
  items: TItem[];
  isLoading: boolean;
  isFetching?: boolean;
  metricColumns: (ctx: {
    sort: string;
    updateSort: (sort: string) => void;
  }) => ColumnDef<TItem>[];
  filters?: ReactNode;
  onPageChange: (page: number) => void;
  onSearchTextChange: (value: string) => void;
  onSearchVariantChange: (value: SearchVariant) => void;
  onYearChange: (value: number | undefined) => void;
  onStatusChange?: (value: number | undefined) => void;
  onSortChange: (value: string) => void;
  onStatusUpdate: (id: bigint, status: number, reason?: string) => void;
  isUpdatingStatus: boolean;
} & EvidenceRendererProps<TItem>;

export function StandaloneIndicatorTable<TItem extends StandaloneIndicatorRow>({
  label,
  description,
  page,
  searchText,
  searchVariant,
  year,
  status,
  sort,
  years,
  totalCount,
  totalPages,
  items,
  isLoading,
  isFetching,
  metricColumns,
  getEvidence,
  renderEvidence,
  filters,
  onPageChange,
  onSearchTextChange,
  onSearchVariantChange,
  onYearChange,
  onStatusChange,
  onSortChange,
  onStatusUpdate,
  isUpdatingStatus,
}: StandaloneIndicatorTableProps<TItem>) {
  const isViewer = useAuth().isViewer;
  const locale = getLocale();
  const copy = useIndicatorCopy();

  const columns: ColumnDef<TItem>[] = [
    {
      id: "id",
      header: () => (
        <SortableHeader field="ID" sort={sort} onSort={onSortChange}>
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
    ...metricColumns({ sort, updateSort: onSortChange }),
    {
      id: "evidence",
      header: copy.contract,
      meta: {
        headerClassName: "w-[300px]",
        cellClassName: "w-[300px] max-w-[300px] whitespace-normal",
      },
      cell: ({ row }) =>
        renderEvidence ? (
          renderEvidence(row.original)
        ) : (
          <EvidenceCell evidence={getEvidence?.(row.original) ?? []} />
        ),
    },
    ...(!isViewer
      ? [
          {
            id: "status",
            header: copy.status,
            cell: ({ row }) => (
              <StatusBadge
                status={row.original.status ?? IndicatorStatus.IN_REVIEW}
                reason={row.original.reason}
                assignedToName={row.original.assignedToName}
              />
            ),
            meta: {
              headerClassName: "w-[140px] whitespace-nowrap",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
          } satisfies ColumnDef<TItem>,
          {
            id: "action",
            header: copy.action,
            cell: ({ row }) => (
              <StatusActions
                currentStatus={row.original.status ?? IndicatorStatus.IN_REVIEW}
                onStatusChange={(nextStatus, reason) =>
                  onStatusUpdate(row.original.id, nextStatus, reason)
                }
                disabled={isUpdatingStatus}
              />
            ),
            meta: {
              headerClassName: "w-[160px] whitespace-nowrap",
              cellClassName: "whitespace-nowrap",
            },
          } satisfies ColumnDef<TItem>,
        ]
      : []),
  ];

  return (
    <IndicatorLayout
      label={label}
      title={
        <span className="flex flex-wrap items-center gap-2">
          {label}
          <TestingFeatureBadge />
        </span>
      }
      description={description}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={onSearchVariantChange}
      onSearchTextChange={onSearchTextChange}
      years={years}
      year={year}
      onYearChange={onYearChange}
      status={status}
      onStatusChange={onStatusChange}
      page={page}
      totalPages={totalPages}
      onPageChange={onPageChange}
      isLoading={isLoading}
      isFetching={isFetching}
      filters={filters}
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

export function sortableMetricColumn<TItem>(
  id: string,
  label: string,
  sort: string,
  updateSort: (sort: string) => void,
  cell: ColumnDef<TItem>["cell"],
): ColumnDef<TItem> {
  return {
    id,
    header: () => (
      <SortableHeader
        field={id}
        sort={sort}
        onSort={updateSort}
        className="justify-end"
      >
        {label}
      </SortableHeader>
    ),
    cell,
    meta: {
      headerClassName: "text-right whitespace-nowrap",
      cellClassName: "table-cell-nowrap text-right text-sm font-medium",
    },
  };
}

export function moneyCell(value: number | undefined | null) {
  return formatCurrency(value);
}

export function numberCell(value: number | undefined | null, digits = 0) {
  if (value == null) return "—";
  return digits > 0 ? value.toFixed(digits) : formatNumber(value);
}

function EvidenceCell({ evidence }: { evidence: RiskIndicatorPlanEvidence[] }) {
  if (evidence.length === 0) return "—";
  const visible = evidence.slice(0, 2);
  const hiddenCount = evidence.length - visible.length;

  return (
    <div className="space-y-2">
      {visible.map((item) => (
        <div key={`${item.contractId}-${item.contractPlanId}`}>
          <div className="flex flex-wrap items-center gap-1.5 text-xs">
            <ContractLink id={item.contractId} />
            <span className="font-mono text-muted-foreground">
              {item.refEnstruCode}
            </span>
          </div>
          <p className="mt-0.5 line-clamp-2 text-xs leading-4 text-muted-foreground">
            {item.refEnstruName || item.refUnitsCode || "—"}
          </p>
          <p className="mt-0.5 text-xs text-muted-foreground">
            {formatNumber(item.planQuantity)} × {formatCurrency(item.planPrice)}
            {" = "}
            {formatCurrency(item.planSum)}
            {item.prepayment != null
              ? ` · ${formatCurrency(item.prepayment)}`
              : ""}
            {item.planCreatedAt ? ` · ${formatDate(item.planCreatedAt)}` : ""}
          </p>
        </div>
      ))}
      {hiddenCount > 0 ? (
        <p className="text-xs text-muted-foreground">
          +{hiddenCount.toString()}
        </p>
      ) : null}
    </div>
  );
}

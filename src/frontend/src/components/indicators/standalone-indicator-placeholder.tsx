import type { ReactNode } from "react";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractLink } from "@/components/indicators/contract-link";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { buildIndicatorDimensionColumns } from "@/components/indicators/indicator-dimension-column";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { SortableHeader } from "@/components/indicators/sortable-header";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { DataTable } from "@/components/ui/data-table";
import type { RiskIndicatorPlanEvidence } from "@/lib/api/indicators/risk-indicators";
import type { UnloadRequestInput } from "@/lib/api/unloads";
import { useRegionLabels } from "@/lib/bindings";
import { formatCurrency, formatDate, formatNumber } from "@/lib/formatters";
import type { IndicatorSlug } from "@/lib/indicator-evidence";
import { localizedName } from "@/lib/localized-domain";
import { procurementUnitLabel } from "@/lib/procurement-units";
import { getLocale } from "@/paraglide/runtime.js";

type SearchVariant = "id" | "customer" | "supplier";
type IndicatorYear = number | "all";

export type StandaloneIndicatorRow = {
  id: bigint;
  year?: number;
  regionId?: number;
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
  indicator: IndicatorSlug;
  label: string;
  description?: string;
  page: number;
  searchText: string;
  searchVariant: SearchVariant;
  year?: IndicatorYear;
  sort: string;
  years: number[];
  months?: number[];
  month?: number;
  regions?: number[];
  region?: number;
  tradeMethods?: string[];
  tradeMethod?: string;
  unloadIndicator: number;
  unloadRequest?: UnloadRequestInput;
  totalCount?: number | bigint;
  totalPages: number;
  items: TItem[];
  isLoading: boolean;
  isFetching?: boolean;
  isError?: boolean;
  onRetry?: () => void;
  metricColumns: (ctx: {
    sort: string;
    updateSort: (sort: string) => void;
  }) => DataTableColumnDef<TItem>[];
  filters?: ReactNode;
  evidenceLabel?: string;
  evidenceSortField?: string;
  onPageChange: (page: number) => void;
  onSearchTextChange: (value: string) => void;
  onSearchVariantChange: (value: SearchVariant) => void;
  onYearChange: (value: IndicatorYear) => void;
  onMonthChange?: (value: number | undefined) => void;
  onRegionChange?: (value: number | undefined) => void;
  onTradeMethodChange?: (value: string | undefined) => void;
  onSortChange: (value: string) => void;
} & EvidenceRendererProps<TItem>;

export function StandaloneIndicatorTable<TItem extends StandaloneIndicatorRow>({
  indicator,
  label,
  description,
  page,
  searchText,
  searchVariant,
  year,
  sort,
  years,
  months,
  month,
  regions,
  region,
  tradeMethods,
  tradeMethod,
  unloadIndicator,
  unloadRequest,
  totalCount,
  totalPages,
  items,
  isLoading,
  isFetching,
  isError,
  onRetry,
  metricColumns,
  getEvidence,
  renderEvidence,
  filters,
  evidenceLabel,
  evidenceSortField,
  onPageChange,
  onSearchTextChange,
  onSearchVariantChange,
  onYearChange,
  onMonthChange,
  onRegionChange,
  onTradeMethodChange,
  onSortChange,
}: StandaloneIndicatorTableProps<TItem>) {
  const locale = getLocale();
  const copy = useIndicatorCopy();
  const regionLabels = useRegionLabels();
  const dimensionColumns = buildIndicatorDimensionColumns<TItem>({
    year: year === "all" ? undefined : year,
    region,
    sort,
    onSortChange,
    regionLabels,
  });

  const columns: DataTableColumnDef<TItem>[] = [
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
      header: evidenceSortField
        ? () => (
            <SortableHeader
              field={evidenceSortField}
              sort={sort}
              onSort={onSortChange}
            >
              {evidenceLabel ?? copy.contract}
            </SortableHeader>
          )
        : (evidenceLabel ?? copy.contract),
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
  ];

  return (
    <IndicatorLayout
      indicator={indicator}
      label={label}
      title={label}
      description={description}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={onSearchVariantChange}
      onSearchTextChange={onSearchTextChange}
      years={years}
      year={year}
      allowAllYears
      onYearChange={onYearChange}
      months={months}
      month={month}
      onMonthChange={onMonthChange}
      regions={regions}
      region={region}
      onRegionChange={onRegionChange}
      tradeMethods={tradeMethods}
      tradeMethod={tradeMethod}
      onTradeMethodChange={onTradeMethodChange}
      unloadIndicator={unloadIndicator}
      unloadRequest={unloadRequest}
      sort={sort}
      page={page}
      totalPages={totalPages}
      onPageChange={onPageChange}
      isLoading={isLoading}
      isFetching={isFetching}
      isError={isError}
      onRetry={onRetry}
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

export function sortableMetricColumn<TItem extends StandaloneIndicatorRow>(
  id: string,
  label: string,
  sort: string,
  updateSort: (sort: string) => void,
  cell: DataTableColumnDef<TItem>["cell"],
): DataTableColumnDef<TItem> {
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
            <TruCodeLabel code={item.refEnstruCode} name={item.refEnstruName} />
          </div>
          <p className="mt-0.5 line-clamp-2 text-xs leading-4 text-muted-foreground">
            {procurementUnitLabel(item.refUnitsCode, getLocale())}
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

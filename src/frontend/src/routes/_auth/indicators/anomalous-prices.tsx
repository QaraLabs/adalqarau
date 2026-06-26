import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { FileText } from "lucide-react";
import { useState } from "react";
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
import { Input } from "@/components/ui/input";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  DeviationType,
  useAnomalousPrices,
  useAnomalousPricesYears,
  useUpdateAnomalousPrice,
} from "@/lib/api/indicators/anomalous-prices";
import type { AnomalousPricesFilters } from "@/lib/api/indicators/anomalous-prices";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency, formatPercent } from "@/lib/formatters";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";

type AnomalousPriceComparison = {
  label: string;
  medianPrice: number;
  deviationPercent: number;
  comparedPrice?: number;
  comparedTo?: string;
};

function getAnomalousPriceComparison(row: {
  comparedPrice?: number;
  comparedToSource?: string;
  comparedTo?: string;
  goszakupMedianPrice?: number;
  enstruMedianPrice?: number;
  goszakupDeviationPercentage?: number;
  enstruDeviationPercentage?: number;
}) {
  const options = [
    {
      label: "Goszakup",
      medianPrice: row.goszakupMedianPrice,
      deviationPercent: row.goszakupDeviationPercentage,
    },
    {
      label: "ENS-TRU",
      medianPrice: row.enstruMedianPrice,
      deviationPercent: row.enstruDeviationPercentage,
    },
  ];

  const matched =
    options.find(
      (option) =>
        option.label.toLowerCase() === row.comparedToSource &&
        option.medianPrice != null &&
        option.deviationPercent != null,
    ) ??
    options.find(
      (option) => option.medianPrice != null && option.deviationPercent != null,
    );

  if (
    !matched ||
    matched.medianPrice == null ||
    matched.deviationPercent == null
  ) {
    return null;
  }

  return {
    label: matched.label,
    medianPrice: matched.medianPrice,
    deviationPercent: matched.deviationPercent,
    comparedPrice: row.comparedPrice,
    comparedTo: row.comparedTo,
  } satisfies AnomalousPriceComparison;
}

function isOverpricedPrice(actualPrice: number, medianPrice: number) {
  return actualPrice >= medianPrice;
}

export const Route = createFileRoute("/_auth/indicators/anomalous-prices")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    status: z.number().optional().catch(undefined),
    sort: z.string().optional(),
    truCode: z.string().optional(),
    deviationType: z.number().optional().catch(undefined),
  }),
  component: AnomalousPricesPage,
});

const PAGE_SIZE = 20;

function TruCodeLabel({
  code,
  name,
  label,
}: {
  code: string;
  name?: string | null;
  label: string;
}) {
  const [open, setOpen] = useState(false);

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <button
          className="cursor-help text-left font-mono text-xs break-all underline decoration-dotted underline-offset-4"
          onMouseEnter={() => setOpen(true)}
          onMouseLeave={() => setOpen(false)}
          onClick={() => setOpen(true)}
        >
          {code}
        </button>
      </PopoverTrigger>
      <PopoverContent
        className="w-80 p-3"
        side="top"
        align="start"
        onMouseEnter={() => setOpen(true)}
        onMouseLeave={() => setOpen(false)}
      >
        <div className="flex items-start gap-2">
          <FileText className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
          <div className="min-w-0">
            <p className="text-sm leading-tight font-medium">{name || code}</p>
            <p className="mt-0.5 font-mono text-xs text-muted-foreground">
              {label}: {code}
            </p>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}

function AnomalousPricesPage() {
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
    truCode = "",
    deviationType = DeviationType.UNSPECIFIED,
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

  const searchOptions: AnomalousPricesFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data: yearsData, isPending: yearsPending } =
    useAnomalousPricesYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = useAnomalousPrices(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          truCode: truCode || undefined,
          deviationType: deviationType || undefined,
          sortCriteria: buildSortCriteria(sort, SortIndicator.ANOMALOUS_PRICES),
        }
      : null,
  );
  const updateMutation = useUpdateAnomalousPrice();

  const items = data?.anomalousPrices ?? [];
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
          "font-mono text-xs whitespace-nowrap text-muted-foreground",
      },
    },
    {
      accessorKey: "contractId",
      header: copy.contract,
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName: "whitespace-nowrap",
      },
      cell: ({ row }) => <ContractLink id={row.original.contractId} />,
    },
    {
      id: "customer",
      header: copy.customer,
      cell: ({ row }) => {
        const name = localizedName(row.original.customer, locale);
        return (
          <div>
            <p className="text-sm leading-5 break-words">
              {name || row.original.customerBin || "—"}
            </p>
            {row.original.customerBin && (
              <BinLabel bin={row.original.customerBin} name={name} linkable />
            )}
          </div>
        );
      },
    },
    {
      id: "supplier",
      header: copy.supplier,
      cell: ({ row }) => {
        const name = localizedName(row.original.supplier, locale);
        return (
          <div>
            <p className="text-sm leading-5 break-words">
              {name || row.original.supplierBin || "—"}
            </p>
            {row.original.supplierBin && (
              <BinLabel bin={row.original.supplierBin} name={name} linkable />
            )}
          </div>
        );
      },
    },
    {
      accessorKey: "refEnstruCode",
      header: copy.truCode,
      meta: {
        headerClassName: "w-40 whitespace-nowrap",
        cellClassName: "whitespace-nowrap",
      },
      cell: ({ row }) =>
        row.original.refEnstruCode ? (
          <TruCodeLabel
            code={row.original.refEnstruCode}
            name={row.original.refEnstruName}
            label={copy.truCode}
          />
        ) : (
          "—"
        ),
    },
    {
      accessorKey: "actualPrice",
      header: () => (
        <SortableHeader
          field="ACTUAL_PRICE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.sum}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm font-medium",
      },
      cell: ({ row }) =>
        row.original.actualPrice != null
          ? formatCurrency(row.original.actualPrice)
          : "—",
    },
    {
      id: "deviation",
      header: copy.deviation,
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right",
      },
      cell: ({ row }) => {
        const comparison = getAnomalousPriceComparison(row.original);
        const medianPrice = comparison?.medianPrice;
        const deviation = comparison?.deviationPercent;
        const isOverpriced =
          row.original.actualPrice != null &&
          medianPrice != null &&
          isOverpricedPrice(row.original.actualPrice, medianPrice);
        return deviation != null ? (
          <span
            className={`text-xs font-medium ${isOverpriced ? "text-red-600 dark:text-red-400" : "text-blue-600 dark:text-blue-400"}`}
          >
            {`${isOverpriced ? "+" : "-"}${formatPercent(deviation).replace(/^[+-]/, "")}`}
          </span>
        ) : (
          "—"
        );
      },
    },
    {
      id: "deviationType",
      header: copy.deviationType,
      meta: { headerClassName: "whitespace-nowrap" },
      cell: ({ row }) => {
        const comparison = getAnomalousPriceComparison(row.original);
        const medianPrice = comparison?.medianPrice;
        const isOverpriced =
          row.original.actualPrice != null &&
          medianPrice != null &&
          isOverpricedPrice(row.original.actualPrice, medianPrice);
        if (medianPrice == null) return "—";
        return (
          <span
            className={`inline-flex rounded px-1.5 py-0.5 text-xs font-medium whitespace-nowrap ${isOverpriced ? "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400" : "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400"}`}
          >
            {isOverpriced ? copy.overpriced : copy.underpriced}
          </span>
        );
      },
    },
    {
      id: "comparison",
      header: copy.comparedTo,
      meta: {
        headerClassName: "w-40 whitespace-nowrap text-right",
        cellClassName: "text-right text-xs text-muted-foreground",
      },
      cell: ({ row }) => {
        const comparison = getAnomalousPriceComparison(row.original);
        if (!comparison) return "—";

        return (
          <div className="space-y-0.5">
            <p>
              {copy.comparedToLabel}
              {": "}
              {comparison.label}
            </p>
            {comparison.comparedTo && <p>{comparison.comparedTo}</p>}
            {comparison.comparedPrice != null && (
              <p className="font-mono text-xs">
                {formatCurrency(comparison.comparedPrice)}
              </p>
            )}
            <p className="font-mono text-xs">
              median: {formatCurrency(comparison.medianPrice)}
            </p>
          </div>
        );
      },
    },
    ...(!isViewer
      ? [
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
          } satisfies ColumnDef<(typeof items)[number]>,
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
          className="w-52 font-mono"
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
      label={copy.anomalousPrices}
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
      filters={
        <div className="flex flex-wrap items-end gap-3">
          <Select
            value={deviationType.toString()}
            onValueChange={(v) =>
              update({
                deviationType:
                  v === DeviationType.UNSPECIFIED.toString()
                    ? undefined
                    : Number(v),
              })
            }
          >
            <SelectTrigger className="w-52">
              <SelectValue placeholder={copy.deviationType} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={DeviationType.UNSPECIFIED.toString()}>
                {copy.all}
              </SelectItem>
              <SelectItem value={DeviationType.OVERPRICED.toString()}>
                {copy.overpriced}
              </SelectItem>
              <SelectItem value={DeviationType.UNDERPRICED.toString()}>
                {copy.underpriced}
              </SelectItem>
            </SelectContent>
          </Select>
          {truFilter}
        </div>
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isPageLoading}
      isFetching={isFetching}
      unloadIndicator={Indicator.ANOMALOUS_PRICES}
      allowAllYears={false}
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

import type { AnomalousPrice } from "@proto/anomalous_prices/v1/anomalous_prices_pb";
import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import {
  AlertTriangle,
  EyeOff,
  FileText,
  Files,
  LoaderCircle,
} from "lucide-react";
import { useEffect, useState } from "react";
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
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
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
  useAnomalousPriceComparison,
  useAnomalousPrices,
  useAnomalousPricesYears,
  useUpdateAnomalousPrice,
} from "@/lib/api/indicators/anomalous-prices";
import type { AnomalousPricesFilters } from "@/lib/api/indicators/anomalous-prices";
import { SortIndicator } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency, formatPercent } from "@/lib/formatters";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  getIndicatorRouteStatus,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";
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

function searchBoolean(value: unknown) {
  return value === true || value === "true" ? true : undefined;
}

function normalizeExtremeThreshold(value: unknown) {
  const parsed = z.coerce.number().safeParse(value);
  if (!parsed.success || !Number.isFinite(parsed.data) || parsed.data <= 0) {
    return undefined;
  }
  return parsed.data;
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
    hideExtreme: z.preprocess(searchBoolean, z.boolean().optional()),
    extremeThreshold: z.preprocess(
      normalizeExtremeThreshold,
      z.number().optional(),
    ),
  }),
  component: AnomalousPricesPage,
});

const PAGE_SIZE = 20;
const DEFAULT_EXTREME_DEVIATION_THRESHOLD = 10000;

function getComparisonCopy() {
  return {
    button: m.anomalous_comparison_button(),
    title: m.anomalous_comparison_title(),
    description: m.anomalous_comparison_description(),
    actual: m.anomalous_comparison_actual(),
    median: m.anomalous_comparison_median(),
    referenceMedian: m.anomalous_comparison_reference_median(),
    source: m.anomalous_comparison_source(),
    deviation: m.indicator_copy_deviation(),
    comparedPrice: m.anomalous_comparison_compared_price(),
    unit: m.anomalous_comparison_unit(),
    customer: m.public_indicators_customer(),
    supplier: m.public_indicators_supplier(),
    emptyMedian: m.anomalous_comparison_empty_median(),
    quantityHint: m.anomalous_comparison_quantity_hint(),
  };
}

function getExtremeCopy() {
  return {
    description: m.anomalous_extreme_description(),
    hideButton: m.anomalous_extreme_hide_button(),
    showButton: m.anomalous_extreme_show_button(),
    threshold: m.anomalous_extreme_threshold(),
  };
}

function toBigInt(value: bigint | number | string) {
  return typeof value === "bigint" ? value : BigInt(value);
}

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

function AnomalousPriceComparisonDialog({
  id,
}: {
  id: bigint | number | string;
}) {
  const copy = getComparisonCopy();
  const [open, setOpen] = useState(false);
  const { data, isLoading } = useAnomalousPriceComparison(toBigInt(id), open);

  const renderContract = (
    title: string,
    contract:
      | NonNullable<typeof data>["actual"]
      | NonNullable<typeof data>["median"]
      | undefined,
  ) => {
    if (!contract) {
      return (
        <div className="rounded-md border p-4 text-sm text-muted-foreground">
          {copy.emptyMedian}
        </div>
      );
    }

    return (
      <div className="rounded-md border p-4">
        <div className="flex items-start justify-between gap-4">
          <div className="min-w-0">
            <p className="text-sm font-medium">{title}</p>
            <ContractLink
              id={contract.contractId}
              label={`#${String(contract.contractId)}`}
              className="mt-1 inline-flex text-sm"
            />
          </div>
          <p className="shrink-0 text-sm font-medium tabular-nums">
            {formatCurrency(contract.price)}
          </p>
        </div>
        <p className="mt-3 text-sm leading-5 break-words">
          {contract.refEnstruName || contract.refEnstruCode}
        </p>
        <div className="mt-3 grid gap-2 text-xs text-muted-foreground sm:grid-cols-2">
          <p>
            {copy.customer}:{" "}
            <span className="font-mono">{contract.customerBin || "—"}</span>
          </p>
          <p>
            {copy.supplier}:{" "}
            <span className="font-mono">{contract.supplierBin || "—"}</span>
          </p>
          <p>
            {copy.unit}:{" "}
            <span className="font-mono">
              {contract.comparedUnitCode || contract.refUnitsCode || "—"}
            </span>
          </p>
          {contract.comparedPrice != null && (
            <p>
              {copy.comparedPrice}:{" "}
              <span className="font-mono">
                {formatCurrency(contract.comparedPrice)}
              </span>
            </p>
          )}
        </div>
      </div>
    );
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button variant="outline" size="sm" className="gap-1.5">
          <Files className="h-3.5 w-3.5" />
          {copy.button}
        </Button>
      </DialogTrigger>
      <DialogContent className="grid max-h-[90dvh] grid-rows-[auto_minmax(0,1fr)] gap-0 p-0 sm:max-w-[760px]">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle>{copy.title}</DialogTitle>
          <DialogDescription>{copy.description}</DialogDescription>
        </DialogHeader>
        <div className="overflow-y-auto p-6">
          {isLoading ? (
            <div className="flex min-h-24 items-center justify-center text-sm text-muted-foreground">
              <LoaderCircle className="mr-2 h-4 w-4 animate-spin" />
              {m.common_loading()}
            </div>
          ) : data ? (
            <div className="space-y-4">
              <div className="grid gap-3 rounded-md border bg-muted/30 p-4 text-sm sm:grid-cols-3">
                <p>
                  <span className="text-muted-foreground">{copy.source}: </span>
                  <span className="font-medium">{data.comparedToSource}</span>
                </p>
                <p>
                  <span className="text-muted-foreground">
                    {copy.referenceMedian}:{" "}
                  </span>
                  <span className="font-medium tabular-nums">
                    {formatCurrency(data.medianPrice)}
                  </span>
                </p>
                <p>
                  <span className="text-muted-foreground">
                    {copy.deviation}:{" "}
                  </span>
                  <span className="font-medium tabular-nums">
                    {formatPercent(data.deviationPercentage)}
                  </span>
                </p>
              </div>
              <div className="rounded-md border border-amber-200 bg-amber-50/70 p-3 text-sm text-amber-950 dark:border-amber-900/60 dark:bg-amber-950/20 dark:text-amber-100">
                {copy.quantityHint}
              </div>
              <div className="grid gap-4 md:grid-cols-2">
                {renderContract(copy.actual, data.actual)}
                {renderContract(copy.median, data.median)}
              </div>
            </div>
          ) : null}
        </div>
      </DialogContent>
    </Dialog>
  );
}

function createAnomalousPriceColumns({
  copy,
  locale,
  sort,
  isViewer,
  isUpdating,
  onSort,
  onStatusChange,
}: {
  copy: ReturnType<typeof useIndicatorCopy>;
  locale: ReturnType<typeof getLocale>;
  sort: string;
  isViewer: boolean;
  isUpdating: boolean;
  onSort: (sort: string) => void;
  onStatusChange: (id: bigint, status: number, reason?: string) => void;
}): ColumnDef<AnomalousPrice>[] {
  return [
    {
      id: "id",
      header: () => (
        <SortableHeader field="ID" sort={sort} onSort={onSort}>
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
      meta: {
        headerClassName: "w-[280px]",
        cellClassName: "w-[280px] max-w-[280px] whitespace-normal",
      },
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
      meta: {
        headerClassName: "w-[240px]",
        cellClassName: "w-[240px] max-w-[240px] whitespace-normal",
      },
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
          onSort={onSort}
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
        cellClassName: "text-right",
      },
      cell: ({ row }) => {
        const comparison = getAnomalousPriceComparison(row.original);
        if (!comparison) return "—";

        return <AnomalousPriceComparisonDialog id={row.original.id} />;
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
          } satisfies ColumnDef<AnomalousPrice>,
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
                  onStatusChange(row.original.id, status, reason)
                }
                disabled={isUpdating}
              />
            ),
          } satisfies ColumnDef<AnomalousPrice>,
        ]
      : []),
  ] as ColumnDef<AnomalousPrice>[];
}

type AnomalousPricesSearch = ReturnType<typeof Route.useSearch>;

type AnomalousPricesFiltersProps = {
  copy: ReturnType<typeof useIndicatorCopy>;
  deviationType: number;
  truCode: string;
  hideExtreme?: boolean;
  extremeThreshold?: number;
  onUpdate: (updates: Partial<AnomalousPricesSearch>) => void;
};

function AnomalousPricesFilters({
  copy,
  deviationType,
  truCode,
  hideExtreme,
  extremeThreshold,
  onUpdate,
}: AnomalousPricesFiltersProps) {
  const extremeCopy = getExtremeCopy();
  const [truCodeInput, setTruCodeInput] = useState(truCode);
  const [extremeThresholdInput, setExtremeThresholdInput] = useState(
    (extremeThreshold ?? DEFAULT_EXTREME_DEVIATION_THRESHOLD).toString(),
  );

  useEffect(() => {
    setExtremeThresholdInput(
      (extremeThreshold ?? DEFAULT_EXTREME_DEVIATION_THRESHOLD).toString(),
    );
  }, [extremeThreshold]);

  const commitExtremeThreshold = () => {
    const value = normalizeExtremeThreshold(extremeThresholdInput);
    const next = value ?? DEFAULT_EXTREME_DEVIATION_THRESHOLD;
    setExtremeThresholdInput(next.toString());
    onUpdate({
      extremeThreshold:
        next === DEFAULT_EXTREME_DEVIATION_THRESHOLD ? undefined : next,
      hideExtreme: true,
    });
  };

  return (
    <div className="flex flex-wrap items-end gap-3">
      <Select
        value={deviationType.toString()}
        onValueChange={(value) =>
          onUpdate({
            deviationType:
              value === DeviationType.UNSPECIFIED.toString()
                ? undefined
                : Number(value),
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
      <div className="flex items-center gap-1">
        <Input
          className="w-52 font-mono"
          placeholder={copy.truCodePlaceholder}
          value={truCodeInput}
          onChange={(event) => setTruCodeInput(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "Enter") {
              event.preventDefault();
              onUpdate({ truCode: truCodeInput.trim() || undefined });
            }
          }}
        />
        {truCode && (
          <button
            className="h-8 rounded-2xl border px-3 text-sm text-muted-foreground hover:bg-muted"
            onClick={() => {
              setTruCodeInput("");
              onUpdate({ truCode: undefined });
            }}
          >
            ×
          </button>
        )}
      </div>
      <Button
        type="button"
        variant={hideExtreme ? "secondary" : "outline"}
        className="h-9 gap-2"
        aria-pressed={hideExtreme ? "true" : "false"}
        onClick={() => {
          if (hideExtreme) {
            onUpdate({ hideExtreme: undefined, extremeThreshold: undefined });
            return;
          }
          setExtremeThresholdInput(
            (
              extremeThreshold ?? DEFAULT_EXTREME_DEVIATION_THRESHOLD
            ).toString(),
          );
          onUpdate({ hideExtreme: true });
        }}
      >
        <EyeOff className="h-4 w-4" />
        {hideExtreme ? extremeCopy.showButton : extremeCopy.hideButton}
      </Button>
      {hideExtreme && (
        <div className="flex flex-col gap-1">
          <label className="text-xs font-medium text-muted-foreground">
            {extremeCopy.threshold}
          </label>
          <Input
            className="h-9 w-36"
            inputMode="numeric"
            min={1}
            step={1}
            type="number"
            value={extremeThresholdInput}
            onChange={(event) => setExtremeThresholdInput(event.target.value)}
            onBlur={commitExtremeThreshold}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.preventDefault();
                event.currentTarget.blur();
              }
            }}
          />
        </div>
      )}
    </div>
  );
}

function AnomalousPricesPage() {
  const isViewer = useAuth().isViewer;
  const locale = getLocale();
  const copy = useIndicatorCopy();
  const extremeCopy = getExtremeCopy();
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
    hideExtreme,
    extremeThreshold,
  } = Route.useSearch();
  function update(updates: Partial<AnomalousPricesSearch>, resetPage = true) {
    void navigate({
      search: (previous: AnomalousPricesSearch) =>
        updateIndicatorSearch(previous, updates, resetPage),
    });
  }

  const searchOptions: AnomalousPricesFilters["searchText"] =
    buildIndicatorSearchOptions(searchText, searchVariant);

  const { data: yearsData, isPending: yearsPending } =
    useAnomalousPricesYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = getIndicatorRouteStatus(status, isViewer);
  const activeExtremeThreshold = hideExtreme
    ? (extremeThreshold ?? DEFAULT_EXTREME_DEVIATION_THRESHOLD)
    : undefined;
  const { data, isLoading, isFetching } = useAnomalousPrices(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          truCode: truCode || undefined,
          deviationType: deviationType || undefined,
          extremeDeviationThreshold: activeExtremeThreshold,
          sortCriteria: buildSortCriteria(sort, SortIndicator.ANOMALOUS_PRICES),
        }
      : null,
  );
  const updateMutation = useUpdateAnomalousPrice();

  const items = data?.anomalousPrices ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;
  const totalCount = pagination?.totalCount ?? (isPageLoading ? undefined : 0);
  const columns = createAnomalousPriceColumns({
    copy,
    locale,
    sort,
    isViewer,
    isUpdating: updateMutation.isPending,
    onSort: (nextSort) => update({ sort: nextSort }),
    onStatusChange: (id, nextStatus, reason) =>
      updateMutation.mutate({ id, status: nextStatus, reason }),
  });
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
        <AnomalousPricesFilters
          copy={copy}
          deviationType={deviationType}
          truCode={truCode}
          hideExtreme={hideExtreme}
          extremeThreshold={extremeThreshold}
          onUpdate={update}
        />
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isPageLoading}
      isFetching={isFetching}
      unloadIndicator={Indicator.ANOMALOUS_PRICES}
    >
      <div className="space-y-3">
        <div className="rounded-lg border border-amber-200 bg-amber-50/70 p-4 text-sm text-amber-950 dark:border-amber-900/60 dark:bg-amber-950/20 dark:text-amber-100">
          <div className="flex gap-3">
            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
            <div>
              <p className="leading-5">{extremeCopy.description}</p>
            </div>
          </div>
        </div>
        <DataTable
          columns={columns}
          data={items}
          getRowId={(item) => String(item.id)}
          emptyMessage={copy.noData}
        />
      </div>
    </IndicatorLayout>
  );
}

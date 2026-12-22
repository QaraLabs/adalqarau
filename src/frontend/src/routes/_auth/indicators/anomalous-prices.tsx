import type { AnomalousPrice } from "@proto/indicators/v1/anomalous_prices_pb";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { Files, LoaderCircle } from "lucide-react";
import { useEffect, useState } from "react";
import { z } from "zod";
import { CompanyLink } from "@/components/indicators/company-link";
import { ContractLink } from "@/components/indicators/contract-link";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { buildIndicatorDimensionColumns } from "@/components/indicators/indicator-dimension-column";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { SortableHeader } from "@/components/indicators/sortable-header";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import { Button } from "@/components/ui/button";
import type { DataTableColumnDef } from "@/components/ui/data-table";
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
  useAnomalousPriceComparison,
  useAnomalousPrices,
  useAnomalousPricesFilterOptions,
} from "@/lib/api/indicators/anomalous-prices";
import type { SearchFilterInput } from "@/lib/api/proto";
import { SortIndicator } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useRegionLabels } from "@/lib/bindings";
import { formatPercent, formatPrice } from "@/lib/formatters";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { localizedName } from "@/lib/localized-domain";
import { procurementUnitLabel } from "@/lib/procurement-units";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import {
  ExplainedHeader,
  ItemPrice,
  PriceDecision,
  UsualRange,
} from "./-anomalous-price-group";

export const Route = createFileRoute("/_auth/indicators/anomalous-prices")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z
      .union([z.number(), z.literal("all")])
      .optional()
      .catch(undefined),
    month: z.number().optional().catch(undefined),
    region: z.number().optional().catch(undefined),
    tradeMethod: z.coerce.string().optional(),
    sort: z.coerce.string().optional(),
    truCode: z.coerce.string().optional(),
    minDeviation: z.number().optional().catch(undefined),
    maxDeviation: z.number().optional().catch(undefined),
  }),
  component: AnomalousPricesPage,
});

const PAGE_SIZE = 20;
function getComparisonCopy() {
  return {
    button: m.anomalous_comparison_button(),
    title: m.anomalous_comparison_title(),
    description: m.anomalous_comparison_description(),
    actual: m.anomalous_comparison_actual(),
    median: m.anomalous_comparison_median(),
    comparedPrice: m.anomalous_comparison_compared_price(),
    unit: m.anomalous_comparison_unit(),
    customer: m.public_indicators_customer(),
    supplier: m.public_indicators_supplier(),
    emptyMedian: m.anomalous_comparison_empty_median(),
    caution: m.anomalous_comparison_caution(),
    quantityHint: m.anomalous_comparison_quantity_hint(),
  };
}

function toBigInt(value: bigint | number | string) {
  return typeof value === "bigint" ? value : BigInt(value);
}

function AnomalousPriceComparisonDialog({
  id,
  referencePrice,
}: {
  id: bigint | number | string;
  referencePrice?: number;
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
            {formatPrice(contract.price)}
          </p>
        </div>
        <div className="mt-3">
          <TruCodeLabel
            code={contract.refEnstruCode}
            name={contract.refEnstruName}
          />
        </div>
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
              {procurementUnitLabel(
                contract.comparedUnitCode || contract.refUnitsCode,
                getLocale(),
              )}
            </span>
          </p>
          {contract.comparedPrice != null && (
            <p>
              {copy.comparedPrice}:{" "}
              <span className="font-mono">
                {formatPrice(contract.comparedPrice)}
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
              <PriceDecision
                comparison={data}
                referencePrice={referencePrice}
              />
              <div className="rounded-md border border-amber-200 bg-amber-50/70 p-3 text-sm text-amber-950 dark:border-amber-900/60 dark:bg-amber-950/20 dark:text-amber-100">
                <p>{copy.caution}</p>
                <p className="mt-2">{copy.quantityHint}</p>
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
  onSort,
}: {
  copy: ReturnType<typeof useIndicatorCopy>;
  locale: ReturnType<typeof getLocale>;
  sort: string;
  onSort: (sort: string) => void;
}): DataTableColumnDef<AnomalousPrice>[] {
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
        return row.original.customerBin ? (
          <CompanyLink bin={row.original.customerBin} name={name} />
        ) : (
          <span className="text-sm text-muted-foreground">—</span>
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
        return row.original.supplierBin ? (
          <CompanyLink bin={row.original.supplierBin} name={name} />
        ) : (
          <span className="text-sm text-muted-foreground">—</span>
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
          {m.risk_indicator_price()}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm font-medium",
      },
      cell: ({ row }) => <ItemPrice item={row.original} />,
    },
    {
      id: "usualRange",
      header: () => (
        <ExplainedHeader explanation={m.anomalous_usual_range_hint()}>
          {m.anomalous_usual_range()}
        </ExplainedHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm whitespace-nowrap",
      },
      cell: ({ row }) => <UsualRange item={row.original} />,
    },
    {
      id: "boundary",
      header: () => (
        <ExplainedHeader explanation={m.anomalous_boundary_hint()}>
          {m.anomalous_boundary()}
        </ExplainedHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm tabular-nums whitespace-nowrap",
      },
      cell: ({ row }) => formatPrice(row.original.goszakupBoundaryPrice),
    },
    {
      id: "deviation",
      header: () => (
        <SortableHeader
          field="DEVIATION_PERCENTAGE"
          sort={sort}
          onSort={onSort}
          className="justify-end"
        >
          {m.anomalous_above_median()}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm font-medium tabular-nums",
      },
      cell: ({ row }) =>
        formatPercent(row.original.goszakupDeviationPercentage),
    },
    {
      id: "comparison",
      header: copy.comparedTo,
      meta: {
        headerClassName: "w-40 whitespace-nowrap text-right",
        cellClassName: "text-right",
      },
      cell: ({ row }) => (
        <AnomalousPriceComparisonDialog
          id={row.original.id}
          referencePrice={row.original.enstruMedianPrice}
        />
      ),
    },
  ] as DataTableColumnDef<AnomalousPrice>[];
}

type AnomalousPricesSearch = ReturnType<typeof Route.useSearch>;

type AnomalousPricesFiltersProps = {
  copy: ReturnType<typeof useIndicatorCopy>;
  truCode: string;
  minDeviation?: number;
  maxDeviation?: number;
  onUpdate: (updates: Partial<AnomalousPricesSearch>) => void;
};

function AnomalousPricesFilters({
  copy,
  truCode,
  minDeviation,
  maxDeviation,
  onUpdate,
}: AnomalousPricesFiltersProps) {
  const [truCodeInput, setTruCodeInput] = useState(truCode);
  const [minDeviationInput, setMinDeviationInput] = useState(
    minDeviation?.toString() ?? "",
  );
  const [maxDeviationInput, setMaxDeviationInput] = useState(
    maxDeviation?.toString() ?? "",
  );

  useEffect(() => {
    setMinDeviationInput(minDeviation?.toString() ?? "");
  }, [minDeviation]);
  useEffect(() => {
    setMaxDeviationInput(maxDeviation?.toString() ?? "");
  }, [maxDeviation]);

  function commitDeviation(key: "minDeviation" | "maxDeviation", raw: string) {
    const value = raw === "" ? undefined : Number(raw);
    onUpdate({
      [key]:
        value != null && Number.isFinite(value) && value >= 0
          ? value
          : undefined,
    });
  }

  return (
    <div className="flex flex-wrap items-end gap-3">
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
            className="h-8 rounded-lg border px-3 text-sm text-muted-foreground hover:bg-muted"
            onClick={() => {
              setTruCodeInput("");
              onUpdate({ truCode: undefined });
            }}
          >
            ×
          </button>
        )}
      </div>
      <Input
        className="w-32"
        type="number"
        min={0}
        value={minDeviationInput}
        placeholder={m.anomalous_min_deviation()}
        onChange={(event) => setMinDeviationInput(event.target.value)}
        onBlur={() => commitDeviation("minDeviation", minDeviationInput)}
        onKeyDown={(event) => {
          if (event.key === "Enter") event.currentTarget.blur();
        }}
      />
      <Input
        className="w-32"
        type="number"
        min={0}
        value={maxDeviationInput}
        placeholder={m.anomalous_max_deviation()}
        onChange={(event) => setMaxDeviationInput(event.target.value)}
        onBlur={() => commitDeviation("maxDeviation", maxDeviationInput)}
        onKeyDown={(event) => {
          if (event.key === "Enter") event.currentTarget.blur();
        }}
      />
    </div>
  );
}

function AnomalousPricesPage() {
  const locale = getLocale();
  const copy = useIndicatorCopy();
  const regionLabels = useRegionLabels();
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    month,
    region,
    tradeMethod,
    sort = "",
    truCode = "",
    minDeviation,
    maxDeviation,
  } = Route.useSearch();
  function update(updates: Partial<AnomalousPricesSearch>, resetPage = true) {
    void navigate({
      search: (previous: AnomalousPricesSearch) =>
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
  } = useAnomalousPricesFilterOptions();
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = useAnomalousPrices(
    selectedYear == null
      ? null
      : {
          pagination: { page, limit: PAGE_SIZE },
          commonFilters: {
            years: selectedYear === "all" ? [] : [selectedYear],
            months: month ? [month] : [],
            regions: region ? [region] : [],
            tradeMethods: tradeMethod ? [tradeMethod] : [],
            search: searchOptions,
          },
          truCode: truCode || undefined,
          minDeviation,
          maxDeviation,
          sort: buildSortCriteria(sort, SortIndicator.ANOMALOUS_PRICES),
        },
  );

  const items = data?.anomalousPrices ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;
  const totalCount = pagination?.totalCount ?? (isPageLoading ? undefined : 0);
  const onSortChange = (nextSort: string) =>
    update({ sort: nextSort || undefined });
  const dimensionColumns = buildIndicatorDimensionColumns<AnomalousPrice>({
    year: selectedYear === "all" ? undefined : selectedYear,
    region,
    sort,
    onSortChange,
    regionLabels,
  });
  const [idColumn, ...indicatorColumns] = createAnomalousPriceColumns({
    copy,
    locale,
    sort,
    onSort: onSortChange,
  });
  const columns = [idColumn, ...dimensionColumns, ...indicatorColumns];
  return (
    <IndicatorLayout
      indicator="anomalous-prices"
      label={copy.anomalousPrices}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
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
      tradeMethod={tradeMethod}
      onTradeMethodChange={(v) => update({ tradeMethod: v })}
      filters={
        <AnomalousPricesFilters
          copy={copy}
          truCode={truCode}
          minDeviation={minDeviation}
          maxDeviation={maxDeviation}
          onUpdate={update}
        />
      }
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
      unloadIndicator={Indicator.ANOMALOUS_PRICES}
      sort={sort}
      unloadRequest={{
        truCode: truCode || undefined,
        minDeviation,
        maxDeviation,
      }}
    >
      <div className="space-y-3">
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

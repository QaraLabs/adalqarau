import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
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
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency, formatPercent } from "@/lib/formatters";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";
import {
  DeviationType,
  useAnomalousPrices,
  useAnomalousPricesYears,
  useUpdateAnomalousPrice,
} from "@/shared/api/indicators/anomalous-prices";
import type { AnomalousPricesFilters } from "@/shared/api/indicators/anomalous-prices";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/indicators/anomalous-prices")({
  validateSearch: zodValidator(
    z.object({
      page: z.number().optional().catch(undefined),
      searchText: z.coerce.string().optional(),
      searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
      year: z.number().optional().catch(undefined),
      status: z.number().optional().catch(undefined),
      sort: z.string().optional(),
      truCode: z.string().optional(),
      deviationType: z.number().optional().catch(undefined),
    }),
  ),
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
      search: (prev) => ({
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

  const { data, isLoading } = useAnomalousPrices({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? 0,
    status,
    truCode: truCode || undefined,
    deviationType: deviationType || undefined,
    sortCriteria: buildSortCriteria(sort, SortIndicator.ANOMALOUS_PRICES),
  });
  const { data: yearsData } = useAnomalousPricesYears();
  const updateMutation = useUpdateAnomalousPrice();

  const items = data?.anomalousPrices ?? [];
  const pagination = data?.page;

  const truFilter = (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-1">
        <Input
          className="h-10 w-52 font-mono text-sm"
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
      label={copy.anomalousPrices}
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
      extraFilters={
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
            <SelectTrigger className="w-52 text-sm">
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
      isLoading={isLoading}
      unloadIndicator={Indicator.ANOMALOUS_PRICES}
    >
      {!items.length ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          {copy.noData}
        </div>
      ) : (
        <div className="max-w-full">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-20 whitespace-nowrap">
                  <SortableHeader
                    field="ID"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                  >
                    ID
                  </SortableHeader>
                </TableHead>
                <TableHead className="whitespace-nowrap">
                  {copy.contract}
                </TableHead>
                <TableHead>{copy.customer}</TableHead>
                <TableHead>{copy.supplier}</TableHead>
                <TableHead className="w-40 whitespace-nowrap">
                  {copy.truCode}
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="ACTUAL_PRICE"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.sum}
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  {copy.deviation}
                </TableHead>
                <TableHead className="whitespace-nowrap">
                  {copy.deviationType}
                </TableHead>
                <TableHead className="w-[140px] whitespace-nowrap">
                  {copy.status}
                </TableHead>
                {!isViewer && (
                  <TableHead className="w-[160px] whitespace-nowrap">
                    {copy.action}
                  </TableHead>
                )}
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item) => {
                const customerName = localizedName(item.customer, locale);
                const supplierName = localizedName(item.supplier, locale);
                const medianPrice =
                  item.goszakupMedianPrice ?? item.enstruMedianPrice;
                const dev =
                  item.goszakupDeviationPercentage ??
                  item.enstruDeviationPercentage;
                const isOverpriced =
                  item.actualPrice != null &&
                  medianPrice != null &&
                  item.actualPrice >= medianPrice;
                return (
                  <TableRow key={String(item.id)}>
                    <TableCell className="font-mono text-xs whitespace-nowrap text-muted-foreground">
                      {String(item.id)}
                    </TableCell>
                    <TableCell className="whitespace-nowrap">
                      <ContractLink id={item.contractId} />
                    </TableCell>
                    <TableCell>
                      <p className="text-sm leading-5 break-words">
                        {customerName || item.customerBin || "—"}
                      </p>
                      {item.customerBin && (
                        <BinLabel
                          bin={item.customerBin}
                          name={customerName}
                          linkable
                        />
                      )}
                    </TableCell>
                    <TableCell>
                      <p className="text-sm leading-5 break-words">
                        {supplierName || item.supplierBin || "—"}
                      </p>
                      {item.supplierBin && (
                        <BinLabel
                          bin={item.supplierBin}
                          name={supplierName}
                          linkable
                        />
                      )}
                    </TableCell>
                    <TableCell className="whitespace-nowrap">
                      {item.refEnstruCode ? (
                        <TruCodeLabel
                          code={item.refEnstruCode}
                          name={item.refEnstruName}
                          label={copy.truCode}
                        />
                      ) : (
                        "—"
                      )}
                    </TableCell>
                    <TableCell className="text-right text-sm font-medium">
                      {item.actualPrice != null
                        ? formatCurrency(item.actualPrice)
                        : "—"}
                    </TableCell>
                    <TableCell className="text-right">
                      {dev != null ? (
                        <span
                          className={`text-xs font-medium ${isOverpriced ? "text-red-600 dark:text-red-400" : "text-blue-600 dark:text-blue-400"}`}
                        >
                          {`${isOverpriced ? "+" : "-"}${formatPercent(dev).replace(/^[+-]/, "")}`}
                        </span>
                      ) : (
                        "—"
                      )}
                    </TableCell>
                    <TableCell>
                      {(() => {
                        if (medianPrice == null) {
                          return "—";
                        }
                        return (
                          <span
                            className={`inline-flex rounded px-1.5 py-0.5 text-xs font-medium whitespace-nowrap ${isOverpriced ? "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400" : "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400"}`}
                          >
                            {isOverpriced ? copy.overpriced : copy.underpriced}
                          </span>
                        );
                      })()}
                    </TableCell>
                    <TableCell className="whitespace-nowrap">
                      <StatusBadge
                        status={item.status ?? 1}
                        reason={item.reason}
                        assignedToName={item.assignedToName}
                      />
                    </TableCell>
                    {!isViewer && (
                      <TableCell className="whitespace-nowrap">
                        <StatusActions
                          currentStatus={item.status ?? 1}
                          onStatusChange={(s, r) =>
                            updateMutation.mutate({
                              id: BigInt(item.id),
                              status: s,
                              reason: r,
                            })
                          }
                          disabled={updateMutation.isPending}
                        />
                      </TableCell>
                    )}
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        </div>
      )}
    </IndicatorLayout>
  );
}

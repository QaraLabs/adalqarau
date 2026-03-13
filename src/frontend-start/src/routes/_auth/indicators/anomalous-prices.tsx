import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { BinLabel } from "@/components/indicators/bin-label";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { SortableHeader } from "@/components/indicators/sortable-header";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency } from "@/lib/formatters";
import { buildSortCriteria } from "@/lib/sort";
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
  component: AnomalousPricesPage,
});

const PAGE_SIZE = 20;

function AnomalousPricesPage() {
  const isViewer = useAuth().isViewer;
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] = useState<
    "id" | "customer" | "supplier"
  >("customer");
  const [year, setYear] = useState<number | undefined>();
  const [status, setStatus] = useState<number | undefined>();
  const [truCode, setTruCode] = useState("");
  const [truCodeInput, setTruCodeInput] = useState("");
  const [deviationType, setDeviationType] = useState<number>(
    DeviationType.UNSPECIFIED,
  );
  const [sort, setSort] = useState("");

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
      <p className="text-xs text-muted-foreground">Код ТРУ</p>
      <div className="flex gap-1">
        <Input
          className="h-7 w-36 font-mono text-xs"
          placeholder="Код ТРУ..."
          value={truCodeInput}
          onChange={(e) => setTruCodeInput(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              setTruCode(truCodeInput.trim());
              setPage(1);
            }
          }}
        />
        <button
          className="h-7 rounded border px-2 text-xs hover:bg-muted"
          onClick={() => {
            setTruCode(truCodeInput.trim());
            setPage(1);
          }}
        >
          →
        </button>
        {truCode && (
          <button
            className="h-7 rounded border px-1.5 text-xs text-muted-foreground hover:bg-muted"
            onClick={() => {
              setTruCode("");
              setTruCodeInput("");
              setPage(1);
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
      label="Аномальные цены"
      totalCount={pagination?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={setSearchVariant}
      onSearchTextChange={setSearchText}
      years={yearsData?.years}
      year={year}
      onYearChange={setYear}
      status={status}
      onStatusChange={setStatus}
      extraFilters={
        <div className="flex flex-wrap gap-3">
          <div className="flex flex-col gap-1">
            <p className="text-xs text-muted-foreground">Тип отклонения</p>
            <div className="flex gap-1">
              {[
                { value: DeviationType.UNSPECIFIED, label: "Все" },
                { value: DeviationType.OVERPRICED, label: "Завышена" },
                { value: DeviationType.UNDERPRICED, label: "Занижена" },
              ].map(({ value, label }) => (
                <button
                  key={value}
                  className={`h-7 rounded border px-2.5 text-xs transition-colors ${
                    deviationType === value
                      ? "border-foreground bg-foreground text-background"
                      : "hover:bg-muted"
                  }`}
                  onClick={() => {
                    setDeviationType(value);
                    setPage(1);
                  }}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>
          {truFilter}
        </div>
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      unloadIndicator={Indicator.ANOMALOUS_PRICES}
    >
      {!items.length ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          Нет данных по заданным фильтрам
        </div>
      ) : (
        <div className="overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-16">
                  <SortableHeader
                    field="ID"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                  >
                    ID
                  </SortableHeader>
                </TableHead>
                <TableHead>Заказчик</TableHead>
                <TableHead>Поставщик</TableHead>
                <TableHead>Код ТРУ</TableHead>
                <TableHead className="text-right">
                  <SortableHeader
                    field="ACTUAL_PRICE"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Сумма
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right">Отклонение</TableHead>
                <TableHead>Тип</TableHead>
                <TableHead>Статус</TableHead>
                {!isViewer && <TableHead>Действие</TableHead>}
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item) => {
                const dev =
                  item.enstruDeviationPercentage ??
                  item.goszakupDeviationPercentage;
                const isOverpriced = (dev ?? 0) > 0;
                return (
                  <TableRow key={String(item.id)}>
                    <TableCell className="font-mono text-xs text-muted-foreground">
                      {String(item.id)}
                    </TableCell>
                    <TableCell>
                      <p className="line-clamp-1 text-sm font-medium">
                        {item.customer?.name ?? item.customerBin ?? "—"}
                      </p>
                      {item.customerBin && (
                        <BinLabel
                          bin={item.customerBin}
                          name={item.customer?.name}
                          linkable
                        />
                      )}
                    </TableCell>
                    <TableCell>
                      <p className="line-clamp-1 text-sm">
                        {item.supplier?.name ?? item.supplierBin ?? "—"}
                      </p>
                      {item.supplierBin && (
                        <BinLabel
                          bin={item.supplierBin}
                          name={item.supplier?.name}
                          linkable
                        />
                      )}
                    </TableCell>
                    <TableCell>
                      {item.refEnstruCode ? (
                        <TooltipProvider>
                          <Tooltip>
                            <TooltipTrigger asChild>
                              <span className="cursor-help font-mono text-xs underline decoration-dotted">
                                {item.refEnstruCode}
                              </span>
                            </TooltipTrigger>
                            <TooltipContent>
                              <p className="max-w-xs text-xs">
                                {item.refEnstruName ?? item.refEnstruCode}
                              </p>
                            </TooltipContent>
                          </Tooltip>
                        </TooltipProvider>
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
                          {isOverpriced ? "+" : ""}
                          {dev.toFixed(1)}%
                        </span>
                      ) : (
                        "—"
                      )}
                    </TableCell>
                    <TableCell>
                      {(() => {
                        const inflated =
                          (item.enstruDeviationPercentage ??
                            item.goszakupDeviationPercentage ??
                            0) > 0;
                        return (
                          <span
                            className={`rounded px-1.5 py-0.5 text-xs font-medium ${inflated ? "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400" : "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400"}`}
                          >
                            {inflated ? "Завышена" : "Занижена"}
                          </span>
                        );
                      })()}
                    </TableCell>
                    <TableCell>
                      <StatusBadge
                        status={item.status ?? 1}
                        reason={item.reason}
                        assignedToName={item.assignedToName}
                      />
                    </TableCell>
                    {!isViewer && (
                      <TableCell>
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

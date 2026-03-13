import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { BinLabel } from "@/components/indicators/bin-label";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { MethodPicker } from "@/components/indicators/method-picker";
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
  component: ContractFragmentationPage,
});

const PAGE_SIZE = 20;

function ContractFragmentationPage() {
  const isViewer = useAuth().isViewer;
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] = useState<
    "id" | "customer" | "supplier"
  >("customer");
  const [year, setYear] = useState<number | undefined>();
  const [status, setStatus] = useState<number | undefined>();
  const [faktTradeMethod, setFaktTradeMethod] = useState<string | undefined>();
  const [truCodeInput, setTruCodeInput] = useState("");
  const [truCode, setTruCode] = useState("");
  const [sort, setSort] = useState("");

  const searchOptions: ContractFragmentationFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data, isLoading } = useContractFragmentations({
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
      label="Дробление контракта"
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
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      unloadIndicator={Indicator.CONTRACT_FRAGMENTATION}
      extraFilters={
        <div className="flex flex-wrap gap-3">
          <MethodPicker
            value={faktTradeMethod}
            onChange={(v) => {
              setFaktTradeMethod(v);
              setPage(1);
            }}
          />
          {truFilter}
        </div>
      }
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
                <TableHead>Способ закупки</TableHead>
                <TableHead className="text-right">
                  <SortableHeader
                    field="COUNT"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Кол-во
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right">Сумма</TableHead>
                <TableHead>Статус</TableHead>
                {!isViewer && <TableHead>Действие</TableHead>}
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item) => (
                <TableRow key={String(item.id)}>
                  <TableCell className="font-mono text-xs text-muted-foreground">
                    {String(item.id)}
                  </TableCell>
                  <TableCell>
                    <p className="line-clamp-1 text-sm font-medium">
                      {item.customer?.name ?? "—"}
                    </p>
                    {item.customer?.bin && (
                      <BinLabel
                        bin={item.customer.bin}
                        name={item.customer.name}
                        linkable
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    <p className="line-clamp-1 text-sm">
                      {item.supplier?.name ?? "—"}
                    </p>
                    {item.supplier?.bin && (
                      <BinLabel
                        bin={item.supplier.bin}
                        name={item.supplier.name}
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
                  <TableCell className="max-w-32 truncate text-xs text-muted-foreground">
                    {item.faktTradeMethod || "—"}
                  </TableCell>
                  <TableCell className="text-right text-sm font-medium">
                    {item.contractCount ?? "—"}
                  </TableCell>
                  <TableCell className="text-right text-sm font-medium">
                    {item.totalSum != null
                      ? formatCurrency(item.totalSum)
                      : "—"}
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
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </IndicatorLayout>
  );
}

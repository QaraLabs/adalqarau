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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAuth } from "@/lib/auth-context";
import { formatCurrency } from "@/lib/formatters";
import { buildSortCriteria } from "@/lib/sort";
import {
  useMinimalDumpingContracts,
  useMinimalDumpingFaktTradeMethods,
  useMinimalDumpingYears,
  useUpdateMinimalDumping,
} from "@/shared/api/indicators/minimal-dumping";
import type { MinimalDumpingFilters } from "@/shared/api/indicators/minimal-dumping";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/indicators/minimal-dumping")({
  component: MinimalDumpingPage,
});

const PAGE_SIZE = 20;

function MinimalDumpingPage() {
  const isViewer = useAuth().isViewer;
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] = useState<
    "id" | "customer" | "supplier"
  >("customer");
  const [year, setYear] = useState<number | undefined>();
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const [faktTradeMethod, setFaktTradeMethod] = useState<string | undefined>();

  const { data: methodsData } = useMinimalDumpingFaktTradeMethods();

  const searchOptions: MinimalDumpingFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data, isLoading } = useMinimalDumpingContracts({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? 0,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.MINIMAL_DUMPING),
    faktTradeMethod,
  });
  const { data: yearsData } = useMinimalDumpingYears();
  const updateMutation = useUpdateMinimalDumping();

  const items = data?.contracts ?? [];
  const pagination = data?.page;

  return (
    <IndicatorLayout
      label="Минимальный демпинг"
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
      unloadIndicator={Indicator.MINIMAL_DUMPING}
      extraFilters={
        <MethodPicker
          value={faktTradeMethod}
          onChange={(v) => {
            setFaktTradeMethod(v);
            setPage(1);
          }}
          methods={methodsData?.faktTradeMethods}
        />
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
                <TableHead className="text-right">
                  <SortableHeader
                    field="TOTAL_PLANNED_SUM"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Пл. сумма
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right">
                  <SortableHeader
                    field="TOTAL_CONTRACT_SUM"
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
                <TableHead className="text-right">
                  <SortableHeader
                    field="DUMPING_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Демпинг
                  </SortableHeader>
                </TableHead>
                <TableHead>Способ закупки</TableHead>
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
                  <TableCell className="text-right text-sm font-medium">
                    {item.totalPlannedSum != null
                      ? formatCurrency(item.totalPlannedSum)
                      : "—"}
                  </TableCell>
                  <TableCell className="text-right text-sm font-medium">
                    {item.totalContractSum != null
                      ? formatCurrency(item.totalContractSum)
                      : "—"}
                  </TableCell>
                  <TableCell className="text-right">
                    <span className="text-sm font-medium text-destructive">
                      -{item.dumpingPercentage?.toFixed(1) ?? "—"}%
                    </span>
                  </TableCell>
                  <TableCell className="max-w-28 truncate text-xs text-muted-foreground">
                    {item.faktTradeMethod || "—"}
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

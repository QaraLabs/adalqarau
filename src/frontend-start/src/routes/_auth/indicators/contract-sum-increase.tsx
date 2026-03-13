import { createFileRoute } from "@tanstack/react-router";
import { ExternalLink } from "lucide-react";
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
import { buildSortCriteria } from "@/lib/sort";
import {
  useContractSumIncreases,
  useContractSumIncreaseFaktTradeMethods,
  useContractSumIncreaseYears,
  useUpdateContractSumIncrease,
} from "@/shared/api/indicators/contract-sum-increase";
import type { ContractSumIncreaseFilters } from "@/shared/api/indicators/contract-sum-increase";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/indicators/contract-sum-increase")(
  {
    component: ContractSumIncreasePage,
  },
);

const PAGE_SIZE = 20;
const GOSZAKUP_URL = (id: bigint | number) =>
  `https://goszakup.gov.kz/ru/contract/info/${String(id)}`;

function ContractSumIncreasePage() {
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

  const { data: methodsData } = useContractSumIncreaseFaktTradeMethods();

  const searchOptions: ContractSumIncreaseFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data, isLoading } = useContractSumIncreases({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? 0,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.CONTRACT_SUM_INCREASE),
    faktTradeMethod,
  });
  const { data: yearsData } = useContractSumIncreaseYears();
  const updateMutation = useUpdateContractSumIncrease();

  const items = data?.contractSumIncreases ?? [];
  const pagination = data?.page;

  return (
    <IndicatorLayout
      label="Изменение суммы контракта"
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
      unloadIndicator={Indicator.CONTRACT_SUM_INCREASE}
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
                <TableHead>
                  <SortableHeader
                    field="FIRST_ID"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                  >
                    Осн. договор
                  </SortableHeader>
                </TableHead>
                <TableHead>
                  <SortableHeader
                    field="LAST_ID"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                  >
                    Доп. соглашение
                  </SortableHeader>
                </TableHead>
                <TableHead>Заказчик</TableHead>
                <TableHead>Поставщик</TableHead>
                <TableHead className="text-right">
                  <SortableHeader
                    field="CONTRACT_SUM_DIFF_PERCENT"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Изм. суммы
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
                    {item.firstId ? (
                      <a
                        href={GOSZAKUP_URL(item.firstId)}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="flex items-center gap-1 font-mono text-xs text-primary hover:underline"
                      >
                        {String(item.firstId)}
                        <ExternalLink className="h-2.5 w-2.5 shrink-0 opacity-60" />
                      </a>
                    ) : (
                      "—"
                    )}
                  </TableCell>
                  <TableCell>
                    {item.lastId ? (
                      <a
                        href={GOSZAKUP_URL(item.lastId)}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="flex items-center gap-1 font-mono text-xs text-primary hover:underline"
                      >
                        {String(item.lastId)}
                        <ExternalLink className="h-2.5 w-2.5 shrink-0 opacity-60" />
                      </a>
                    ) : (
                      "—"
                    )}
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
                    {item.contractSumDiffPercent != null
                      ? `+${item.contractSumDiffPercent.toFixed(1)}%`
                      : "—"}
                  </TableCell>
                  <TableCell className="max-w-32 truncate text-xs text-muted-foreground">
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

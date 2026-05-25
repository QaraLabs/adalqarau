import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractLink } from "@/components/indicators/contract-link";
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
  validateSearch: zodValidator(
    z.object({
      page: z.number().optional().catch(undefined),
      searchText: z.coerce.string().optional(),
      searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
      year: z.number().optional().catch(undefined),
      status: z.number().optional().catch(undefined),
      sort: z.string().optional(),
      faktTradeMethod: z.string().optional(),
    }),
  ),
  component: MinimalDumpingPage,
});

const PAGE_SIZE = 20;

function MinimalDumpingPage() {
  const isViewer = useAuth().isViewer;
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    status,
    sort = "",
    faktTradeMethod,
  } = Route.useSearch();

  function update(updates: Record<string, unknown>, resetPage = true) {
    void navigate({
      search: (prev) => ({
        ...prev,
        ...updates,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  }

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
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isLoading}
      unloadIndicator={Indicator.MINIMAL_DUMPING}
      extraFilters={
        <MethodPicker
          value={faktTradeMethod}
          onChange={(v) => update({ faktTradeMethod: v || undefined })}
          methods={methodsData?.faktTradeMethods}
        />
      }
    >
      {!items.length ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          Нет данных по заданным фильтрам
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
                <TableHead>Заказчик</TableHead>
                <TableHead>Поставщик</TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="TOTAL_PLANNED_SUM"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    Пл. сумма
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="TOTAL_CONTRACT_SUM"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    Сумма
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="DUMPING_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    Демпинг
                  </SortableHeader>
                </TableHead>
                <TableHead>Способ закупки</TableHead>
                <TableHead className="w-[140px] whitespace-nowrap">
                  Статус
                </TableHead>
                {!isViewer && (
                  <TableHead className="w-[160px] whitespace-nowrap">
                    Действие
                  </TableHead>
                )}
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item) => (
                <TableRow key={String(item.id)}>
                  <TableCell className="font-mono text-xs whitespace-nowrap text-muted-foreground">
                    <ContractLink id={item.id} />
                  </TableCell>
                  <TableCell>
                    <p className="text-sm leading-5 break-words">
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
                    <p className="text-sm leading-5 break-words">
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
                  <TableCell className="text-right text-sm font-medium whitespace-nowrap">
                    {item.totalPlannedSum != null
                      ? formatCurrency(item.totalPlannedSum)
                      : "—"}
                  </TableCell>
                  <TableCell className="text-right text-sm font-medium whitespace-nowrap">
                    {item.totalContractSum != null
                      ? formatCurrency(item.totalContractSum)
                      : "—"}
                  </TableCell>
                  <TableCell className="text-right">
                    <span className="text-sm font-medium text-destructive">
                      -{item.dumpingPercentage?.toFixed(1) ?? "—"}%
                    </span>
                  </TableCell>
                  <TableCell className="text-xs leading-5 break-words text-muted-foreground">
                    {item.faktTradeMethod || "—"}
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
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </IndicatorLayout>
  );
}

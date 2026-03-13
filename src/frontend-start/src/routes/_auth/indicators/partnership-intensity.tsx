import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { BinLabel } from "@/components/indicators/bin-label";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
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
  usePartnershipIntensities,
  useUpdatePartnershipIntensity,
} from "@/shared/api/indicators/partnership-intensity";
import type { PartnershipIntensityFilters } from "@/shared/api/indicators/partnership-intensity";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/indicators/partnership-intensity")(
  {
    component: PartnershipIntensityPage,
  },
);

const PAGE_SIZE = 20;
const currentYear = new Date().getFullYear();
const YEARS = Array.from(
  { length: currentYear - 2017 },
  (_, i) => currentYear - i,
);

function PartnershipIntensityPage() {
  const isViewer = useAuth().isViewer;
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] = useState<
    "id" | "customer" | "supplier"
  >("customer");
  const [year, setYear] = useState<number | undefined>();
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");

  const searchOptions: PartnershipIntensityFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data, isLoading } = usePartnershipIntensities({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? 0,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.PARTNERSHIP_INTENSITY),
  });
  const updateMutation = useUpdatePartnershipIntensity();

  const items = data?.pairs ?? [];
  const pagination = data?.page;

  return (
    <IndicatorLayout
      label="Интенсивность партнёрства"
      totalCount={pagination?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={setSearchVariant}
      onSearchTextChange={setSearchText}
      years={YEARS}
      year={year}
      onYearChange={setYear}
      status={status}
      onStatusChange={setStatus}
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      unloadIndicator={Indicator.PARTNERSHIP_INTENSITY}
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
                    field="CUSTOMER_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Заказчик, %
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right">
                  <SortableHeader
                    field="SUPPLIER_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Исполнитель, %
                  </SortableHeader>
                </TableHead>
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
                    Контрактов
                  </SortableHeader>
                </TableHead>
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
                    <p className="line-clamp-1 text-sm">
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
                  <TableCell className="text-right">
                    <span className="text-xs font-medium">
                      {item.customerPercentage != null
                        ? `${item.customerPercentage.toFixed(1)}%`
                        : "—"}
                    </span>
                  </TableCell>
                  <TableCell className="text-right">
                    <span className="text-xs font-medium">
                      {item.supplierPercentage != null
                        ? `${item.supplierPercentage.toFixed(1)}%`
                        : "—"}
                    </span>
                  </TableCell>
                  <TableCell className="text-right">
                    <span className="text-sm font-medium">
                      {item.count ?? "—"}
                    </span>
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

import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import { useState } from "react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { RelatedContractsDialog } from "@/components/indicators/related-contracts-dialog";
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
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";
import {
  usePartnershipContracts,
  usePartnershipIntensities,
  useUpdatePartnershipIntensity,
} from "@/shared/api/indicators/partnership-intensity";
import type { PartnershipIntensityFilters } from "@/shared/api/indicators/partnership-intensity";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/indicators/partnership-intensity")(
  {
    validateSearch: zodValidator(
      z.object({
        page: z.number().optional().catch(undefined),
        searchText: z.coerce.string().optional(),
        searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
        year: z.number().optional().catch(undefined),
        status: z.number().optional().catch(undefined),
        sort: z.string().optional(),
      }),
    ),
    component: PartnershipIntensityPage,
  },
);

const PAGE_SIZE = 20;
const currentYear = new Date().getFullYear();
const YEARS = Array.from(
  { length: currentYear - 2017 },
  (_, i) => currentYear - i,
);

function PartnershipContractsDialog({
  customerBin,
  supplierBin,
  year,
  count,
}: {
  customerBin: string;
  supplierBin: string;
  year: number;
  count: number;
}) {
  const copy = useIndicatorCopy();
  const [open, setOpen] = useState(false);
  const [page, setPage] = useState(1);
  const { data, isLoading, isError } = usePartnershipContracts(
    {
      customerBin,
      supplierBin,
      year,
      pagination: { page, limit: PAGE_SIZE },
    },
    open && !!customerBin && !!supplierBin,
  );

  return (
    <RelatedContractsDialog
      title={copy.partnershipContracts}
      count={count}
      contracts={data?.contracts ?? []}
      open={open}
      onOpenChange={setOpen}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isError={isError}
    />
  );
}

function PartnershipIntensityPage() {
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
      label={copy.partnershipIntensity}
      showTitle={false}
      totalCount={pagination?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
      years={YEARS}
      year={year}
      onYearChange={(v) => update({ year: v || undefined })}
      status={status}
      onStatusChange={(v) => update({ status: v || undefined })}
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isLoading}
      unloadIndicator={Indicator.PARTNERSHIP_INTENSITY}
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
                <TableHead>{copy.customer}</TableHead>
                <TableHead>{copy.supplier}</TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="CUSTOMER_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.customerPercent}
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="SUPPLIER_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.supplierPercent}
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="COUNT"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.contracts}
                  </SortableHeader>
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
              {items.map((item) => (
                <TableRow key={String(item.id)}>
                  <TableCell className="font-mono text-xs whitespace-nowrap text-muted-foreground">
                    {String(item.id)}
                  </TableCell>
                  <TableCell>
                    <p className="text-sm leading-5 break-words">
                      {localizedName(item.customer, locale) || "—"}
                    </p>
                    {item.customer?.bin && (
                      <BinLabel
                        bin={item.customer.bin}
                        name={localizedName(item.customer, locale)}
                        linkable
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    <p className="text-sm leading-5 break-words">
                      {localizedName(item.supplier, locale) || "—"}
                    </p>
                    {item.supplier?.bin && (
                      <BinLabel
                        bin={item.supplier.bin}
                        name={localizedName(item.supplier, locale)}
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
                    <PartnershipContractsDialog
                      customerBin={item.customer?.bin ?? ""}
                      supplierBin={item.supplier?.bin ?? ""}
                      year={item.year ?? year ?? 0}
                      count={item.count ?? 0}
                    />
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

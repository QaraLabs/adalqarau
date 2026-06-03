import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import { ExternalLink } from "lucide-react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractSumIncreaseHistoryDialog } from "@/components/indicators/contract-sum-increase-history-dialog";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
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
import { createContractURL } from "@/lib/goszakup";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";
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
    component: ContractSumIncreasePage,
  },
);

const PAGE_SIZE = 20;

function ContractSumIncreasePage() {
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
      label={copy.contractSumIncrease}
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
      unloadIndicator={Indicator.CONTRACT_SUM_INCREASE}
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
                  <SortableHeader
                    field="FIRST_ID"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                  >
                    {copy.mainContract}
                  </SortableHeader>
                </TableHead>
                <TableHead className="whitespace-nowrap">
                  <SortableHeader
                    field="LAST_ID"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                  >
                    {copy.additionalAgreement}
                  </SortableHeader>
                </TableHead>
                <TableHead>{copy.customer}</TableHead>
                <TableHead>{copy.supplier}</TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="CONTRACT_SUM_DIFF_PERCENT"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.sumChange}
                  </SortableHeader>
                </TableHead>
                <TableHead>{copy.procurementMethod}</TableHead>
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
                    {item.firstId ? (
                      <a
                        href={createContractURL(item.firstId)}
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
                        href={createContractURL(item.lastId)}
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
                  <TableCell className="text-right text-sm font-medium">
                    {item.contractSumDiffPercent != null
                      ? `+${item.contractSumDiffPercent.toFixed(1)}%`
                      : "—"}
                  </TableCell>
                  <TableCell className="text-xs leading-5 break-words text-muted-foreground">
                    {localizedTradeMethod(item, locale) || "—"}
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
                      <div className="flex items-center gap-2">
                        <ContractSumIncreaseHistoryDialog
                          rootContractId={item.firstId || item.id}
                        />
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
                      </div>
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

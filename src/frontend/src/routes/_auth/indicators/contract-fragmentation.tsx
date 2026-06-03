import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import { useState } from "react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { ContractFragmentationContractsDialog } from "@/components/indicators/contract-fragmentation-contracts-dialog";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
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
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";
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
  validateSearch: zodValidator(
    z.object({
      page: z.number().optional().catch(undefined),
      searchText: z.coerce.string().optional(),
      searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
      year: z.number().optional().catch(undefined),
      status: z.number().optional().catch(undefined),
      sort: z.string().optional(),
      faktTradeMethod: z.string().optional(),
      truCode: z.string().optional(),
    }),
  ),
  component: ContractFragmentationPage,
});

const PAGE_SIZE = 20;

function ContractFragmentationPage() {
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
    truCode = "",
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
      <div className="flex items-center gap-1">
        <Input
          className="h-10 w-32 font-mono text-sm"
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
      label={copy.contractFragmentation}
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
      unloadIndicator={Indicator.CONTRACT_FRAGMENTATION}
      extraFilters={
        <div className="flex flex-wrap items-end gap-3">
          <MethodPicker
            value={faktTradeMethod}
            onChange={(v) => update({ faktTradeMethod: v || undefined })}
          />
          {truFilter}
        </div>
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
                <TableHead>{copy.customer}</TableHead>
                <TableHead>{copy.supplier}</TableHead>
                <TableHead className="w-36 whitespace-nowrap">
                  {copy.truCode}
                </TableHead>
                <TableHead>{copy.procurementMethod}</TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="COUNT"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.count}
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  {copy.sum}
                </TableHead>
                <TableHead className="whitespace-nowrap">
                  {copy.contracts}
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
                  <TableCell className="font-mono text-xs text-muted-foreground">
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
                  <TableCell className="whitespace-nowrap">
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
                  <TableCell className="text-xs leading-5 break-words text-muted-foreground">
                    {localizedTradeMethod(item, locale) || "—"}
                  </TableCell>
                  <TableCell className="text-right text-sm font-medium">
                    {item.contractCount ?? "—"}
                  </TableCell>
                  <TableCell className="text-right text-sm font-medium whitespace-nowrap">
                    {item.totalSum != null
                      ? formatCurrency(item.totalSum)
                      : "—"}
                  </TableCell>
                  <TableCell className="whitespace-nowrap">
                    <ContractFragmentationContractsDialog
                      contracts={item.contracts}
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

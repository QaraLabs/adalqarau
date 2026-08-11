import type { UnloadInfo } from "@proto/unload_excel/v1/unload_excel_pb";
import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute } from "@tanstack/react-router";
import { Download, List, Loader2, RotateCcw, X } from "lucide-react";
import { useState } from "react";
import { Page } from "@/components/page-shell";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { useListMyCompanyReports } from "@/lib/api/company-indicators";
import type {
  IndicatorCounts,
  MyCompanyReport,
} from "@/lib/api/company-indicators";
import { SortOrder } from "@/lib/api/proto";
import {
  useUnloadList,
  useCreateUnload,
  useCancelUnload,
  useDownloadUnload,
  Indicator,
} from "@/lib/api/unloads";
import type { UnloadRequest } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import {
  useIndicatorLabels,
  useSortIndicatorLabels,
  useUnloadIndicatorTokenLabels,
} from "@/lib/bindings";
import {
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/unloads")({
  component: UnloadsPage,
});

const UNLOAD_STATUS_COLORS: Record<number, string> = {
  1: "bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400",
  2: "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400",
  3: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  4: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  5: "bg-gray-100 text-gray-700 dark:bg-gray-800 dark:text-gray-400",
};

const CREATE_UNLOAD_INDICATORS = [
  Indicator.CONTRACT_SUM_INCREASE,
  Indicator.PARTNERSHIP_INTENSITY,
  Indicator.ACCELERATED_PAYMENTS,
  Indicator.ALL,
  Indicator.SUPER_DUMPING,
  Indicator.MINIMAL_DUMPING,
  Indicator.JOINT_BIDDERS,
  Indicator.ANOMALOUS_PRICES,
  Indicator.CONTRACT_FRAGMENTATION,
  Indicator.SUSPICIOUS_CONTRACTS,
  Indicator.SEASONAL_YEAR_END_SPIKE,
  Indicator.DUPLICATE_PLAN_COSTS,
  Indicator.UNIT_QUANTITY_ANOMALIES,
  Indicator.DIRECT_AWARD_CONCENTRATION,
  Indicator.REPEATED_NEED,
  Indicator.MULTI_SUPPLIER_FRAGMENTATION,
  Indicator.PAYMENT_WITHOUT_ACT,
  Indicator.SHARED_SUPPLIER_CONTACTS,
  Indicator.ANOMALOUS_PREPAYMENT,
] as const;

const DEFAULT_UNLOAD_YEAR = new Date().getFullYear() - 1;

function getUnloadsCopy() {
  return {
    statuses: {
      1: m.unloads_status_pending(),
      2: m.unloads_status_processing(),
      3: m.unloads_status_ready(),
      4: m.unloads_status_error(),
      5: m.unloads_status_cancelled(),
    },
    indicatorUnknown: m.unloads_indicator_unknown(),
    allIndicators: m.indicator_all(),
    suspiciousContracts: m.common_suspicious_contracts(),
    noSavedParams: m.unloads_no_saved_params(),
    allFoundRecords: m.unloads_all_found_records(),
    pageLimit: (page: number, limit: number | string) =>
      m.unloads_page_limit({ page, limit }),
    year: (year: number) => m.unloads_year({ year }),
    customer: (value: string) => m.unloads_customer({ value }),
    supplier: (value: string) => m.unloads_supplier({ value }),
    sortAsc: m.unloads_sort_asc(),
    sortDesc: m.unloads_sort_desc(),
    sort: (field: string, direction: string, indicator?: string) =>
      indicator
        ? m.unloads_sort_with_indicator({ field, direction, indicator })
        : m.unloads_sort({ field, direction }),
    moreSorts: (count: number) => m.unloads_more_sorts({ count }),
    noExtraFilters: m.unloads_no_extra_filters(),
    noUpdateTime: m.unloads_no_update_time(),
    noUpdates: (time: string) => m.unloads_no_updates({ time }),
    updated: (time: string) => m.unloads_updated({ time }),
    changed: (time: string) => m.unloads_changed({ time }),
    hints: {
      1: m.unloads_hint_pending(),
      2: m.unloads_hint_processing(),
      3: m.unloads_hint_ready(),
      4: m.unloads_hint_error(),
      5: m.unloads_hint_cancelled(),
      fallback: m.unloads_hint_fallback(),
    },
    pageTitle: m.unloads_page_title(),
    createUnload: m.unloads_create_unload(),
    emptyAll: m.unloads_empty_all(),
    companyReports: m.unloads_company_reports(),
    companyReportFallback: m.notification_company_report_default(),
    noCompanyReports: m.unloads_no_company_reports(),
    name: m.unloads_name(),
    bin: m.common_bin(),
    date: m.unloads_date(),
    indicators: m.common_indicators(),
    action: m.indicator_copy_action(),
    generating: m.unloads_generating(),
    show: m.company_graph_show(),
    download: m.unloads_download(),
    dataUnloads: m.unloads_data_unloads(),
    noDataUnloads: m.unloads_no_data_unloads(),
    indicator: m.unloads_indicator(),
    params: m.unloads_params(),
    created: m.unloads_created(),
    updatedHead: m.suspicious_contracts_updated(),
    status: m.indicator_layout_status(),
    cancel: m.common_cancel(),
    repeat: m.unloads_repeat(),
    reportIndicatorsTitle: m.unloads_report_indicators_title(),
    noIndicatorData: m.unloads_no_indicator_data(),
    create: m.unloads_create(),
    creating: m.create_unload_button_creating(),
  };
}

type UnloadsCopy = ReturnType<typeof getUnloadsCopy>;

function buildUnloadIndicatorLabels(
  copy: UnloadsCopy,
  indicatorLabels: ReturnType<typeof useIndicatorLabels>,
): Partial<Record<Indicator, string>> {
  return {
    [Indicator.UNSPECIFIED]: copy.indicatorUnknown,
    [Indicator.CONTRACT_SUM_INCREASE]: indicatorLabels.contract_sum_increase,
    [Indicator.PARTNERSHIP_INTENSITY]: indicatorLabels.partnership_intensity,
    [Indicator.ACCELERATED_PAYMENTS]: indicatorLabels.accelerated_payments,
    [Indicator.ALL]: copy.allIndicators,
    [Indicator.SUPER_DUMPING]: indicatorLabels.super_dumping,
    [Indicator.MINIMAL_DUMPING]: indicatorLabels.minimal_dumping,
    [Indicator.JOINT_BIDDERS]: indicatorLabels.joint_bidders,
    [Indicator.ANOMALOUS_PRICES]: indicatorLabels.anomalous_prices,
    [Indicator.CONTRACT_FRAGMENTATION]: indicatorLabels.contract_fragmentation,
    [Indicator.SUSPICIOUS_CONTRACTS]: copy.suspiciousContracts,
    [Indicator.SEASONAL_YEAR_END_SPIKE]:
      indicatorLabels.seasonal_year_end_spike,
    [Indicator.DUPLICATE_PLAN_COSTS]: indicatorLabels.duplicate_plan_costs,
    [Indicator.UNIT_QUANTITY_ANOMALIES]:
      indicatorLabels.unit_quantity_anomalies,
    [Indicator.DIRECT_AWARD_CONCENTRATION]:
      indicatorLabels.direct_award_concentration,
    [Indicator.REPEATED_NEED]: indicatorLabels.repeated_need,
    [Indicator.MULTI_SUPPLIER_FRAGMENTATION]:
      indicatorLabels.multi_supplier_fragmentation,
    [Indicator.PAYMENT_WITHOUT_ACT]: indicatorLabels.payment_without_act,
    [Indicator.SHARED_SUPPLIER_CONTACTS]:
      indicatorLabels.shared_supplier_contacts,
    [Indicator.ANOMALOUS_PREPAYMENT]: indicatorLabels.anomalous_prepayment,
  };
}

function indicatorLabel(
  token: string,
  unloadIndicatorTokenLabels: ReturnType<typeof useUnloadIndicatorTokenLabels>,
): string {
  return unloadIndicatorTokenLabels[token.trim()] ?? token.trim();
}

function getUnloadIndicatorLabel(
  indicator: number,
  unloadIndicatorLabels: Readonly<Partial<Record<number, string>>>,
): string {
  return unloadIndicatorLabels[indicator] ?? String(indicator);
}

function reportDisplayName(report: MyCompanyReport, copy: UnloadsCopy) {
  return (
    report.companyName?.trim() || `${copy.companyReportFallback} ${report.bin}`
  );
}

function reportIndicators(
  report: MyCompanyReport,
  copy: UnloadsCopy,
  indicatorLabels: ReturnType<typeof useIndicatorLabels>,
  unloadIndicatorTokenLabels: ReturnType<typeof useUnloadIndicatorTokenLabels>,
): Array<{ name: string; count: number }> {
  const indicatorCountFields: Array<{
    label: string;
    key: keyof IndicatorCounts;
  }> = [
    {
      label: indicatorLabels.contract_sum_increase,
      key: "contractSumIncrease",
    },
    {
      label: indicatorLabels.partnership_intensity,
      key: "partnershipIntensity",
    },
    { label: indicatorLabels.accelerated_payments, key: "acceleratedPayments" },
    { label: indicatorLabels.super_dumping, key: "superDumping" },
    { label: indicatorLabels.minimal_dumping, key: "minimalDumping" },
    { label: indicatorLabels.joint_bidders, key: "jointBidders" },
    { label: indicatorLabels.anomalous_prices, key: "anomalousPrices" },
    {
      label: indicatorLabels.contract_fragmentation,
      key: "contractFragmentation",
    },
  ];
  if (report.indicatorCounts) {
    return indicatorCountFields.map((f) => ({
      name: f.label,
      count: Number((report.indicatorCounts as IndicatorCounts)[f.key] ?? 0),
    }));
  }
  const scope = report.indicatorsScope.trim();
  if (!scope) return [];
  if (scope === "all") return [{ name: copy.allIndicators, count: 1 }];
  return scope
    .split(",")
    .filter(Boolean)
    .map((t) => ({
      name: indicatorLabel(t, unloadIndicatorTokenLabels),
      count: 1,
    }));
}

function formatSortField(field: string): string {
  return field.replaceAll("_", " ");
}

function getRequestChips(
  request: UnloadRequest | undefined,
  copy: UnloadsCopy,
  sortIndicatorLabels: ReturnType<typeof useSortIndicatorLabels>,
): Array<{ label: string; muted?: boolean }> {
  if (!request) return [{ label: copy.noSavedParams, muted: true }];

  const chips: Array<{ label: string; muted?: boolean }> = [];
  if (request.isFetchAll) {
    chips.push({ label: copy.allFoundRecords });
  } else if (request.pagination?.page || request.pagination?.limit) {
    chips.push({
      label: copy.pageLimit(
        request.pagination?.page || 1,
        request.pagination?.limit || "—",
      ),
    });
  }

  request.commonFilters?.years.forEach((year) =>
    chips.push({ label: copy.year(year) }),
  );

  const search = request.commonFilters?.search;
  if (search?.customer) chips.push({ label: copy.customer(search.customer) });
  if (search?.supplier) chips.push({ label: copy.supplier(search.supplier) });
  if (search?.id) chips.push({ label: `ID: ${search.id}` });

  if (request.sort) {
    const criteria = request.sort;
    const direction =
      criteria.sortOrder === SortOrder.ASC ? copy.sortAsc : copy.sortDesc;
    const indicator = sortIndicatorLabels[criteria.indicator];
    chips.push({
      label: copy.sort(
        formatSortField(criteria.sortField),
        direction,
        indicator,
      ),
    });
  }

  return chips.length ? chips : [{ label: copy.noExtraFilters }];
}

function createCompanyReportColumns(
  copy: UnloadsCopy,
  onSelectReport: (report: MyCompanyReport) => void,
): ColumnDef<MyCompanyReport>[] {
  return [
    {
      accessorKey: "companyName",
      header: copy.name,
      cell: ({ row }) => {
        const report = row.original;
        const isGenerating = !report.url;
        return (
          <div>
            <div className="font-medium">{reportDisplayName(report, copy)}</div>
            {isGenerating && (
              <div className="mt-1 flex items-center gap-1 text-xs text-muted-foreground">
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
                {copy.generating}
              </div>
            )}
          </div>
        );
      },
    },
    {
      accessorKey: "bin",
      header: copy.bin,
      cell: ({ row }) => (
        <span className="font-mono text-sm">{row.original.bin}</span>
      ),
    },
    {
      accessorKey: "reportDate",
      header: copy.date,
      cell: ({ row }) => (
        <span className="text-sm text-muted-foreground">
          {formatTimestamp(row.original.reportDate ?? row.original.createdAt)}
        </span>
      ),
    },
    {
      id: "indicators",
      header: copy.indicators,
      cell: ({ row }) => {
        const report = row.original;
        return (
          <Button
            variant="outline"
            size="sm"
            className="h-7 gap-2"
            disabled={!report.url}
            onClick={() => onSelectReport(report)}
          >
            <List className="h-4 w-4" />
            {copy.show}
          </Button>
        );
      },
    },
    {
      id: "action",
      header: copy.action,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right",
      },
      cell: ({ row }) =>
        row.original.url ? (
          <Button
            size="sm"
            variant="outline"
            className="h-7 text-xs"
            onClick={() =>
              window.open(row.original.url, "_blank", "noopener,noreferrer")
            }
          >
            <Download className="mr-1 h-3 w-3" />
            {copy.download}
          </Button>
        ) : null,
    },
  ];
}

function createDataUnloadColumns({
  copy,
  unloadIndicatorLabels,
  sortIndicatorLabels,
  createPending,
  cancelPending,
  downloadPending,
  onRepeat,
  onCancel,
  onDownload,
}: {
  copy: UnloadsCopy;
  unloadIndicatorLabels: Readonly<Partial<Record<number, string>>>;
  sortIndicatorLabels: ReturnType<typeof useSortIndicatorLabels>;
  createPending: boolean;
  cancelPending: boolean;
  downloadPending: boolean;
  onRepeat: (unload: UnloadInfo) => void;
  onCancel: (id: bigint) => void;
  onDownload: (id: bigint) => void;
}): ColumnDef<UnloadInfo>[] {
  return [
    {
      accessorKey: "indicator",
      header: copy.indicator,
      meta: { cellClassName: "min-w-48 text-sm font-medium" },
      cell: ({ row }) => (
        <div className="flex flex-wrap items-center gap-2">
          {getUnloadIndicatorLabel(
            row.original.indicator,
            unloadIndicatorLabels,
          )}
        </div>
      ),
    },
    {
      accessorKey: "request",
      header: copy.params,
      meta: { cellClassName: "max-w-md" },
      cell: ({ row }) => (
        <div className="flex flex-wrap gap-1.5">
          {getRequestChips(row.original.request, copy, sortIndicatorLabels).map(
            (chip) => (
              <span
                key={chip.label}
                className={`rounded border px-2 py-0.5 text-xs ${
                  chip.muted
                    ? "border-dashed text-muted-foreground"
                    : "bg-muted/40"
                }`}
              >
                {chip.label}
              </span>
            ),
          )}
        </div>
      ),
    },
    {
      accessorKey: "createdAt",
      header: copy.created,
      meta: { cellClassName: "text-sm text-muted-foreground" },
      cell: ({ row }) => (
        <div>
          <div>{formatTimestamp(row.original.createdAt)}</div>
          <div className="text-xs">
            {formatRelativeTime(timestampToDate(row.original.createdAt))}
          </div>
        </div>
      ),
    },
    {
      accessorKey: "updatedAt",
      header: copy.updatedHead,
      meta: { cellClassName: "text-sm text-muted-foreground" },
      cell: ({ row }) => (
        <div>
          <div>{formatTimestamp(row.original.updatedAt)}</div>
          <div className="text-xs">
            {formatRelativeTime(timestampToDate(row.original.updatedAt))}
          </div>
        </div>
      ),
    },
    {
      accessorKey: "status",
      header: copy.status,
      cell: ({ row }) => (
        <div>
          <span
            className={`rounded px-1.5 py-0.5 text-xs font-medium ${UNLOAD_STATUS_COLORS[row.original.status] ?? "bg-muted text-muted-foreground"}`}
          >
            {row.original.status === 2 && (
              <Loader2 className="mr-1 inline h-3 w-3 animate-spin" />
            )}
            {copy.statuses[row.original.status as keyof typeof copy.statuses] ??
              String(row.original.status)}
          </span>
        </div>
      ),
    },
    {
      id: "action",
      header: copy.action,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right",
      },
      cell: ({ row }) => {
        const unload = row.original;
        const canRepeat = unload.indicator !== 0;
        return (
          <div className="flex justify-end gap-2">
            {unload.status === 3 && (
              <Button
                size="sm"
                variant="outline"
                className="h-7 text-xs"
                onClick={() => onDownload(unload.unloadId)}
                disabled={downloadPending}
              >
                <Download className="mr-1 h-3 w-3" />
                {copy.download}
              </Button>
            )}
            {unload.status === 1 || unload.status === 2 ? (
              <Button
                size="sm"
                variant="ghost"
                className="h-7 text-xs text-muted-foreground"
                onClick={() => onCancel(unload.unloadId)}
                disabled={cancelPending}
              >
                <X className="mr-1 h-3 w-3" />
                {copy.cancel}
              </Button>
            ) : null}
            {canRepeat && (
              <Button
                size="sm"
                variant="ghost"
                className="h-7 text-xs"
                onClick={() => onRepeat(unload)}
                disabled={createPending}
              >
                <RotateCcw className="mr-1 h-3 w-3" />
                {copy.repeat}
              </Button>
            )}
          </div>
        );
      },
    },
  ];
}

function CompanyReportsSection({
  copy,
  reports,
  columns,
}: {
  copy: UnloadsCopy;
  reports: MyCompanyReport[];
  columns: ColumnDef<MyCompanyReport>[];
}) {
  return (
    <section className="space-y-3">
      <div className="flex items-center gap-3">
        <h3 className="text-base font-medium">{copy.companyReports}</h3>
        <Badge variant="secondary">{reports.length}</Badge>
      </div>
      <DataTable
        columns={columns}
        data={reports}
        getRowId={(report) => String(report.id)}
        emptyMessage={copy.noCompanyReports}
      />
    </section>
  );
}

function DataUnloadsSection({
  copy,
  unloads,
  columns,
}: {
  copy: UnloadsCopy;
  unloads: UnloadInfo[];
  columns: ColumnDef<UnloadInfo>[];
}) {
  return (
    <section className="space-y-3">
      <div className="flex items-center gap-3">
        <h3 className="text-base font-medium">{copy.dataUnloads}</h3>
        <Badge variant="secondary">{unloads.length}</Badge>
      </div>
      <DataTable
        columns={columns}
        data={unloads}
        getRowId={(unload) => String(unload.unloadId)}
        emptyMessage={copy.noDataUnloads}
      />
    </section>
  );
}

function CompanyReportDetailsDialog({
  report,
  copy,
  indicatorLabels,
  unloadIndicatorTokenLabels,
  onClose,
}: {
  report: MyCompanyReport | null;
  copy: UnloadsCopy;
  indicatorLabels: ReturnType<typeof useIndicatorLabels>;
  unloadIndicatorTokenLabels: ReturnType<typeof useUnloadIndicatorTokenLabels>;
  onClose: () => void;
}) {
  const items = report
    ? reportIndicators(
        report,
        copy,
        indicatorLabels,
        unloadIndicatorTokenLabels,
      )
    : [];

  return (
    <Dialog open={!!report} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>{copy.reportIndicatorsTitle}</DialogTitle>
        </DialogHeader>
        {report && (
          <div className="space-y-3">
            <div className="space-y-1 rounded-md bg-muted/60 p-3 text-sm">
              <div>
                <span className="text-muted-foreground">{copy.name}: </span>
                {reportDisplayName(report, copy)}
              </div>
              <div>
                <span className="text-muted-foreground">{copy.bin}: </span>
                {report.bin}
              </div>
            </div>
            {items.length === 0 ? (
              <div className="py-4 text-center text-sm text-muted-foreground">
                {copy.noIndicatorData}
              </div>
            ) : (
              <div className="max-h-[50vh] space-y-2 overflow-y-auto pr-1">
                {items.map((item, index) => (
                  <div
                    key={`${item.name}-${index}`}
                    className="flex items-center justify-between rounded-md border px-3 py-2 text-sm"
                  >
                    <span className="mr-3 flex min-w-0 items-center gap-2">
                      <span>{item.name}</span>
                    </span>
                    <Badge variant="secondary">{item.count}</Badge>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}

function CreateUnloadDialog({
  open,
  copy,
  unloadIndicatorLabels,
  isPending,
  onOpenChange,
  onCreate,
  isAdmin,
}: {
  open: boolean;
  copy: UnloadsCopy;
  unloadIndicatorLabels: Readonly<Partial<Record<number, string>>>;
  isPending: boolean;
  onOpenChange: (open: boolean) => void;
  onCreate: (indicator: Indicator) => void;
  isAdmin: boolean;
}) {
  const [selectedIndicator, setSelectedIndicator] = useState<string>("4");

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{copy.createUnload}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="space-y-2">
            <label className="text-sm font-medium">{copy.indicator}</label>
            <Select
              value={selectedIndicator}
              onValueChange={setSelectedIndicator}
            >
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {CREATE_UNLOAD_INDICATORS.filter(
                  (indicator) =>
                    indicator < Indicator.SEASONAL_YEAR_END_SPIKE || isAdmin,
                ).map((indicator) => (
                  <SelectItem key={indicator} value={String(indicator)}>
                    {unloadIndicatorLabels[indicator]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {copy.cancel}
          </Button>
          <Button
            onClick={() => onCreate(Number(selectedIndicator))}
            disabled={isPending}
          >
            {isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            {isPending ? copy.creating : copy.create}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function UnloadsPage() {
  const copy = getUnloadsCopy();
  const indicatorLabels = useIndicatorLabels();
  const sortIndicatorLabels = useSortIndicatorLabels();
  const unloadIndicatorTokenLabels = useUnloadIndicatorTokenLabels();
  const unloadIndicatorLabels = buildUnloadIndicatorLabels(
    copy,
    indicatorLabels,
  );
  const { user, isAdmin } = useAuth();
  const [createOpen, setCreateOpen] = useState(false);
  const [selectedReport, setSelectedReport] = useState<MyCompanyReport | null>(
    null,
  );

  const { data: unloadData, isLoading: unloadsLoading } = useUnloadList(
    user?.username ?? "",
    true,
  );
  const { data: reportsData, isLoading: reportsLoading } =
    useListMyCompanyReports(true);
  const createMutation = useCreateUnload({
    onSuccess: () => setCreateOpen(false),
  });
  const cancelMutation = useCancelUnload();
  const downloadMutation = useDownloadUnload();

  const unloads = unloadData?.unloads ?? [];
  const reports = reportsData?.reports ?? [];
  const isEmpty =
    !unloads.length && !reports.length && !unloadsLoading && !reportsLoading;
  const reportColumns = createCompanyReportColumns(copy, setSelectedReport);
  const unloadColumns = createDataUnloadColumns({
    copy,
    unloadIndicatorLabels,
    sortIndicatorLabels,
    createPending: createMutation.isPending,
    cancelPending: cancelMutation.isPending,
    downloadPending: downloadMutation.isPending,
    onCancel: (id) => cancelMutation.mutate(id),
    onDownload: (id) => downloadMutation.mutate(id),
    onRepeat: (unload) =>
      createMutation.mutate({
        indicator: unload.indicator,
        author: user?.username ?? "",
        request: {
          isFetchAll: unload.request?.isFetchAll ?? true,
          commonFilters: unload.request?.commonFilters,
          sort: unload.request?.sort,
          pagination: unload.request?.pagination,
          truCode: unload.request?.truCode,
          participantCount: unload.request?.participantCount,
          participantBins: unload.request?.participantBins,
          minRiskScore: unload.request?.minRiskScore,
          maxRiskScore: unload.request?.maxRiskScore,
          deviationType: unload.request?.deviationType,
          minDeviation: unload.request?.minDeviation,
          maxDeviation: unload.request?.maxDeviation,
          minimumJointTenderCount: unload.request?.minimumJointTenderCount,
        },
      }),
  });

  return (
    <Page>
      <Page.Header>
        <div>
          <Page.Heading>{copy.pageTitle}</Page.Heading>
          <Page.Description>{m.unloads_page_description()}</Page.Description>
        </div>
        <Page.Actions>
          <Button onClick={() => setCreateOpen(true)}>
            <Download className="mr-2 h-4 w-4" />
            {copy.createUnload}
          </Button>
        </Page.Actions>
      </Page.Header>

      {unloadsLoading && reportsLoading ? (
        <div className="space-y-2">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-12 w-full" />
          ))}
        </div>
      ) : isEmpty ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          {copy.emptyAll}
        </div>
      ) : (
        <div className="space-y-6">
          <CompanyReportsSection
            copy={copy}
            reports={reports}
            columns={reportColumns}
          />
          <DataUnloadsSection
            copy={copy}
            unloads={unloads}
            columns={unloadColumns}
          />
        </div>
      )}

      <CompanyReportDetailsDialog
        report={selectedReport}
        copy={copy}
        indicatorLabels={indicatorLabels}
        unloadIndicatorTokenLabels={unloadIndicatorTokenLabels}
        onClose={() => setSelectedReport(null)}
      />
      <CreateUnloadDialog
        isAdmin={isAdmin}
        open={createOpen}
        copy={copy}
        unloadIndicatorLabels={unloadIndicatorLabels}
        isPending={createMutation.isPending}
        onOpenChange={setCreateOpen}
        onCreate={(indicator) =>
          createMutation.mutate({
            indicator,
            author: user?.username ?? "",
            request: {
              isFetchAll: true,
              commonFilters: { years: [DEFAULT_UNLOAD_YEAR] },
            },
          })
        }
      />
    </Page>
  );
}

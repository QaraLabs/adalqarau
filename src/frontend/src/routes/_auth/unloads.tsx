import type { UnloadInfo } from "@proto/unload_excel/v1/unload_excel_pb";
import type { ReactNode } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { Download, List, Loader2, RotateCcw, X } from "lucide-react";
import { useState } from "react";
import { LoadingRows, RetryableErrorState } from "@/components/data-state";
import { Page } from "@/components/page-shell";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { DataTable } from "@/components/ui/data-table";
import {
  Dialog,
  DialogContent,
  DialogDescription,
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
import { useListMyCompanyReports } from "@/lib/api/company-indicators";
import type {
  IndicatorCounts,
  MyCompanyReport,
} from "@/lib/api/company-indicators";
import {
  buildRepeatUnloadParams,
  useUnloadList,
  useCreateUnload,
  useCancelUnload,
  useDownloadUnload,
  Indicator,
} from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import {
  useIndicatorLabels,
  useRegionLabels,
  useSortIndicatorLabels,
  useUnloadIndicatorTokenLabels,
} from "@/lib/bindings";
import {
  almatyCalendar,
  formatNumber,
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { pageHead } from "@/lib/page-title";
import { PRODUCT_INDICATORS } from "@/lib/product-catalog";
import { UNLOAD_STATUS_COLORS } from "@/lib/unload-status";
import { m } from "@/paraglide/messages.js";
import { getRequestChips } from "./-unload-request-chips";

export const Route = createFileRoute("/_auth/unloads")({
  head: () => pageHead(m.unloads_page_title()),
  component: UnloadsPage,
});

const CREATE_UNLOAD_INDICATORS = [
  ...PRODUCT_INDICATORS.map((indicator) => indicator.unloadIndicator),
  Indicator.ALL,
  Indicator.SUSPICIOUS_CONTRACTS,
] as const;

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
    ...Object.fromEntries(
      PRODUCT_INDICATORS.map((indicator) => [
        indicator.unloadIndicator,
        indicatorLabels[indicator.labelKey],
      ]),
    ),
    [Indicator.UNSPECIFIED]: copy.indicatorUnknown,
    [Indicator.ALL]: copy.allIndicators,
    [Indicator.SUSPICIOUS_CONTRACTS]: copy.suspiciousContracts,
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
): Array<{ name: string; count?: number }> {
  const indicatorCountFields = PRODUCT_INDICATORS.map((indicator) => ({
    label: indicatorLabels[indicator.labelKey],
    key: indicator.companyCountKey,
  }));
  if (report.indicatorCounts) {
    return indicatorCountFields.map((f) => ({
      name: f.label,
      count: Number((report.indicatorCounts as IndicatorCounts)[f.key] ?? 0),
    }));
  }
  const scope = report.indicatorsScope.trim();
  if (!scope) return [];
  if (scope === "all") return [{ name: copy.allIndicators }];
  return scope
    .split(",")
    .filter(Boolean)
    .map((t) => ({
      name: indicatorLabel(t, unloadIndicatorTokenLabels),
    }));
}

function createCompanyReportColumns(
  copy: UnloadsCopy,
  onSelectReport: (report: MyCompanyReport) => void,
): DataTableColumnDef<MyCompanyReport>[] {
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
            disabled={!report.url}
            onClick={() => onSelectReport(report)}
          >
            <List data-icon="inline-start" />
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
          <Button asChild size="sm" variant="outline">
            <a
              href={row.original.url}
              target="_blank"
              rel="noopener noreferrer"
            >
              <Download data-icon="inline-start" />
              {copy.download}
            </a>
          </Button>
        ) : null,
    },
  ];
}

function createDataUnloadColumns({
  copy,
  unloadIndicatorLabels,
  regionLabels,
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
  regionLabels: ReturnType<typeof useRegionLabels>;
  sortIndicatorLabels: ReturnType<typeof useSortIndicatorLabels>;
  createPending: boolean;
  cancelPending: boolean;
  downloadPending: boolean;
  onRepeat: (unload: UnloadInfo) => void;
  onCancel: (id: bigint) => void;
  onDownload: (id: bigint) => void;
}): DataTableColumnDef<UnloadInfo>[] {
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
          {getRequestChips(
            row.original.request,
            regionLabels,
            sortIndicatorLabels,
          ).map((chip) => (
            <span
              key={chip}
              className="rounded border bg-muted/40 px-2 py-0.5 text-xs"
            >
              {chip}
            </span>
          ))}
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
            className={`inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-xs font-medium whitespace-nowrap ${UNLOAD_STATUS_COLORS[row.original.status] ?? "bg-muted text-muted-foreground"}`}
          >
            {row.original.status === 2 && (
              <Loader2 className="size-3 animate-spin" />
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
        const inProgress = unload.status === 1 || unload.status === 2;
        // Repeating an export that is still running would only queue a copy.
        const canRepeat = unload.indicator !== 0 && !inProgress;
        return (
          <div className="flex justify-end gap-2">
            {unload.status === 3 && unload.downloadAvailable && (
              <Button
                size="sm"
                variant="outline"
                onClick={() => onDownload(unload.unloadId)}
                disabled={downloadPending}
              >
                <Download data-icon="inline-start" />
                {copy.download}
              </Button>
            )}
            {inProgress ? (
              <Button
                size="sm"
                variant="ghost"
                onClick={() => onCancel(unload.unloadId)}
                disabled={cancelPending}
              >
                <X data-icon="inline-start" />
                {copy.cancel}
              </Button>
            ) : null}
            {canRepeat && (
              <Button
                size="sm"
                variant="ghost"
                onClick={() => onRepeat(unload)}
                disabled={createPending}
              >
                <RotateCcw data-icon="inline-start" />
                {copy.repeat}
              </Button>
            )}
          </div>
        );
      },
    },
  ];
}

type ListQuery = {
  isLoading: boolean;
  isError: boolean;
  refetch: () => unknown;
};

/** One list of the page. A failed or running request is not an empty list. */
function ListSection({
  title,
  count,
  query,
  children,
}: {
  title: string;
  count: number;
  query: ListQuery;
  children: ReactNode;
}) {
  // A failed background refresh keeps the rows loaded before it.
  const missing = count === 0 && query.isError;
  return (
    <section className="space-y-3">
      <div className="flex items-center gap-3">
        <Page.SectionHeading>{title}</Page.SectionHeading>
        {query.isLoading || missing ? null : (
          <Badge variant="secondary">{formatNumber(count)}</Badge>
        )}
      </div>
      {query.isLoading ? (
        <LoadingRows rows={3} />
      ) : missing ? (
        <RetryableErrorState
          title={m.admin_load_error()}
          onRetry={() => void query.refetch()}
        />
      ) : (
        children
      )}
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
                    {item.count == null ? null : (
                      <Badge variant="secondary">
                        {formatNumber(item.count)}
                      </Badge>
                    )}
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
  year,
  unloadIndicatorLabels,
  isPending,
  onOpenChange,
  onCreate,
}: {
  open: boolean;
  copy: UnloadsCopy;
  /** The year whose rows the export holds. */
  year: number;
  unloadIndicatorLabels: Readonly<Partial<Record<number, string>>>;
  isPending: boolean;
  onOpenChange: (open: boolean) => void;
  onCreate: (indicator: Indicator) => void;
}) {
  const [selectedIndicator, setSelectedIndicator] = useState<string>("4");

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{copy.createUnload}</DialogTitle>
          <DialogDescription>
            {m.unloads_create_description({ year })}
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="space-y-2">
            <label
              htmlFor="create-unload-indicator"
              className="text-sm font-medium"
            >
              {copy.indicator}
            </label>
            <Select
              value={selectedIndicator}
              onValueChange={setSelectedIndicator}
            >
              <SelectTrigger id="create-unload-indicator">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {CREATE_UNLOAD_INDICATORS.map((indicator) => (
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
  const { user } = useAuth();
  const [createOpen, setCreateOpen] = useState(false);
  const [exportYear] = useState(() => almatyCalendar(new Date()).year - 1);
  const [selectedReport, setSelectedReport] = useState<MyCompanyReport | null>(
    null,
  );

  const unloadsQuery = useUnloadList(user?.username ?? "", true);
  const reportsQuery = useListMyCompanyReports(true);
  const createMutation = useCreateUnload({
    onSuccess: () => setCreateOpen(false),
  });
  const cancelMutation = useCancelUnload();
  const downloadMutation = useDownloadUnload();

  const unloads = unloadsQuery.data?.unloads ?? [];
  const reports = reportsQuery.data?.reports ?? [];
  const isEmpty =
    unloadsQuery.data != null &&
    reportsQuery.data != null &&
    !unloads.length &&
    !reports.length;
  const reportColumns = createCompanyReportColumns(copy, setSelectedReport);
  const unloadColumns = createDataUnloadColumns({
    copy,
    unloadIndicatorLabels,
    regionLabels: useRegionLabels(),
    sortIndicatorLabels,
    createPending: createMutation.isPending,
    cancelPending: cancelMutation.isPending,
    downloadPending: downloadMutation.isPending,
    onCancel: (id) => cancelMutation.mutate(id),
    onDownload: (id) => downloadMutation.mutate(id),
    onRepeat: (unload) =>
      createMutation.mutate(
        buildRepeatUnloadParams(unload, user?.username ?? ""),
      ),
  });

  return (
    <Page>
      <Page.Header>
        <Page.Intro>
          <Page.Heading>{copy.pageTitle}</Page.Heading>
        </Page.Intro>
        <Page.Actions>
          <Button onClick={() => setCreateOpen(true)}>
            <Download className="mr-2 h-4 w-4" />
            {copy.createUnload}
          </Button>
        </Page.Actions>
      </Page.Header>

      {isEmpty ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          {copy.emptyAll}
        </div>
      ) : (
        <div className="space-y-6">
          <ListSection
            title={copy.companyReports}
            count={reports.length}
            query={reportsQuery}
          >
            <DataTable
              columns={reportColumns}
              data={reports}
              getRowId={(report) => String(report.id)}
              emptyMessage={copy.noCompanyReports}
            />
          </ListSection>
          <ListSection
            title={copy.dataUnloads}
            count={unloads.length}
            query={unloadsQuery}
          >
            <DataTable
              columns={unloadColumns}
              data={unloads}
              getRowId={(unload) => String(unload.unloadId)}
              emptyMessage={copy.noDataUnloads}
            />
          </ListSection>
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
        open={createOpen}
        copy={copy}
        year={exportYear}
        unloadIndicatorLabels={unloadIndicatorLabels}
        isPending={createMutation.isPending}
        onOpenChange={setCreateOpen}
        onCreate={(indicator) =>
          createMutation.mutate({
            indicator,
            author: user?.username ?? "",
            request: {
              isFetchAll: true,
              commonFilters: { years: [exportYear] },
            },
          })
        }
      />
    </Page>
  );
}

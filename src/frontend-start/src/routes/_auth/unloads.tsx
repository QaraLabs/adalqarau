import { createFileRoute } from "@tanstack/react-router";
import { ChevronDown, Download, List, Loader2, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAuth } from "@/lib/auth-context";
import { formatTimestamp } from "@/lib/formatters";
import { useListMyCompanyReports } from "@/shared/api/company-indicators";
import type {
  IndicatorCounts,
  MyCompanyReport,
} from "@/shared/api/company-indicators";
import {
  useUnloadList,
  useCreateUnload,
  useCancelUnload,
  useDownloadUnload,
  Indicator,
} from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/unloads")({
  component: UnloadsPage,
});

const UNLOAD_STATUS_LABELS: Record<number, string> = {
  1: "Ожидание",
  2: "Обработка",
  3: "Готово",
  4: "Ошибка",
  5: "Отменено",
};

const UNLOAD_STATUS_COLORS: Record<number, string> = {
  1: "bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400",
  2: "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400",
  3: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  4: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  5: "bg-gray-100 text-gray-700 dark:bg-gray-800 dark:text-gray-400",
};

const UNLOAD_INDICATOR_LABELS: Record<Indicator, string> = {
  [Indicator.UNSPECIFIED]: "Неизвестно",
  [Indicator.CONTRACT_SUM_INCREASE]: "Увеличение суммы договора",
  [Indicator.PARTNERSHIP_INTENSITY]: "Анализ интенсивности партнёрства",
  [Indicator.ACCELERATED_PAYMENTS]: "Ускоренное согласование оплаты",
  [Indicator.ALL]: "Все индикаторы",
  [Indicator.SUPER_DUMPING]: "Сверхдемпинговые договоры",
  [Indicator.MINIMAL_DUMPING]: "Договоры с минимальным демпингом",
  [Indicator.JOINT_BIDDERS]: "Частые совместные участия в тендерах",
  [Indicator.ANOMALOUS_PRICES]: "Аномальные цены",
  [Indicator.CONTRACT_FRAGMENTATION]: "Фрагментация договора",
  [Indicator.SUSPICIOUS_CONTRACTS]: "Подозрительные договоры",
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
] as const;

const PRIORITY_LABELS: Record<number, string> = {
  1: "Низкий",
  2: "Средний",
  3: "Высокий",
};

const INDICATOR_TOKEN_LABEL: Record<string, string> = {
  "1": "Увеличение суммы договора",
  "2": "Анализ интенсивности партнерства",
  "3": "Ускоренное согласование оплаты",
  "4": "Все индикаторы",
  "5": "Сверх демпинговые договора",
  "6": "Договора с минимальным демпингом",
  "7": "Частые совместные участия в тендерах",
  "8": "Аномальные цены",
  "9": "Фрагментация договора",
};

const INDICATOR_COUNT_FIELDS: Array<{
  label: string;
  key: keyof IndicatorCounts;
}> = [
  { label: "Увеличение суммы договора", key: "contractSumIncrease" },
  { label: "Анализ интенсивности партнерства", key: "partnershipIntensity" },
  { label: "Ускоренное согласование оплаты", key: "acceleratedPayments" },
  { label: "Сверх демпинговые договора", key: "superDumping" },
  { label: "Договора с минимальным демпингом", key: "minimalDumping" },
  { label: "Частые совместные участия в тендерах", key: "jointBidders" },
  { label: "Аномальные цены", key: "anomalousPrices" },
  { label: "Фрагментация договора", key: "contractFragmentation" },
];

function indicatorLabel(token: string): string {
  return INDICATOR_TOKEN_LABEL[token.trim()] ?? token.trim();
}

function getUnloadIndicatorLabel(indicator: number): string {
  return UNLOAD_INDICATOR_LABELS[indicator as Indicator] ?? String(indicator);
}

function reportIndicators(
  report: MyCompanyReport,
): Array<{ name: string; count: number }> {
  if (report.indicatorCounts) {
    return INDICATOR_COUNT_FIELDS.map((f) => ({
      name: f.label,
      count: Number((report.indicatorCounts as IndicatorCounts)[f.key] ?? 0),
    }));
  }
  const scope = report.indicatorsScope.trim();
  if (!scope) return [];
  if (scope === "all") return [{ name: "Все индикаторы", count: 1 }];
  return scope
    .split(",")
    .filter(Boolean)
    .map((t) => ({ name: indicatorLabel(t), count: 1 }));
}

function CollapsibleSection({
  title,
  count,
  open,
  onToggle,
  children,
}: {
  title: string;
  count: number;
  open: boolean;
  onToggle: () => void;
  children: React.ReactNode;
}) {
  return (
    <div className="rounded-lg border">
      <button
        type="button"
        className="flex w-full items-center justify-between px-4 py-3 text-left"
        onClick={onToggle}
      >
        <div className="flex items-center gap-3">
          <span className="font-medium">{title}</span>
          <Badge variant="secondary">{count}</Badge>
        </div>
        <ChevronDown
          className={`h-4 w-4 transition-transform ${open ? "rotate-180" : ""}`}
        />
      </button>
      {open && <div className="border-t p-4 pt-3">{children}</div>}
    </div>
  );
}

function UnloadsPage() {
  const user = useAuth().user;
  const isViewer = useAuth().isViewer;
  const [createOpen, setCreateOpen] = useState(false);
  const [selectedIndicator, setSelectedIndicator] = useState<string>("4");
  const [selectedPriority, setSelectedPriority] = useState<string>("2");
  const [unloadsOpen, setUnloadsOpen] = useState(true);
  const [reportsOpen, setReportsOpen] = useState(true);
  const [selectedReport, setSelectedReport] = useState<MyCompanyReport | null>(
    null,
  );
  const unloadPollStep = useRef(0);
  const reportPollStep = useRef(0);
  const [unloadRefetch, setUnloadRefetch] = useState<number | false>(false);
  const [reportRefetch, setReportRefetch] = useState<number | false>(false);

  const { data: unloadData, isLoading: unloadsLoading } = useUnloadList(
    user?.username ?? "",
    unloadRefetch,
  );
  const { data: reportsData, isLoading: reportsLoading } =
    useListMyCompanyReports(reportRefetch);
  const createMutation = useCreateUnload({
    onSuccess: () => setCreateOpen(false),
  });
  const cancelMutation = useCancelUnload();
  const downloadMutation = useDownloadUnload();

  const unloads = unloadData?.unloads ?? [];
  const reports = reportsData?.reports ?? [];
  const hasPendingUnloads = unloads.some(
    (u) => u.status === 1 || u.status === 2,
  );
  const hasGeneratingReports = reports.some((r) => !r.url);

  // Adaptive poll while unloads are processing: 1s → 2s → 3s back-off
  useEffect(() => {
    if (!hasPendingUnloads) {
      unloadPollStep.current = 0;
      setUnloadRefetch(false);
    } else {
      unloadPollStep.current = Math.min(unloadPollStep.current + 1, 3);
      setUnloadRefetch(unloadPollStep.current * 1000);
    }
  }, [hasPendingUnloads, unloadData]);

  // Adaptive poll while reports are generating
  useEffect(() => {
    if (!hasGeneratingReports) {
      reportPollStep.current = 0;
      setReportRefetch(false);
    } else {
      reportPollStep.current = Math.min(reportPollStep.current + 1, 3);
      setReportRefetch(reportPollStep.current * 1000);
    }
  }, [hasGeneratingReports, reportsData]);

  const isEmpty =
    !unloads.length && !reports.length && !unloadsLoading && !reportsLoading;

  return (
    <div className="space-y-4 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-semibold">Выгрузки и отчёты</h2>
        </div>
        {!isViewer && (
          <Button onClick={() => setCreateOpen(true)}>
            <Download className="mr-2 h-4 w-4" />
            Создать выгрузку
          </Button>
        )}
      </div>

      {unloadsLoading && reportsLoading ? (
        <div className="space-y-2">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-12 w-full" />
          ))}
        </div>
      ) : isEmpty ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          Нет выгрузок и отчётов
        </div>
      ) : (
        <div className="space-y-4">
          <CollapsibleSection
            title="Отчёты по компаниям"
            count={reports.length}
            open={reportsOpen}
            onToggle={() => setReportsOpen((v) => !v)}
          >
            {!reports.length ? (
              <div className="py-6 text-center text-sm text-muted-foreground">
                Нет отчётов по компаниям
              </div>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Название</TableHead>
                    <TableHead>БИН</TableHead>
                    <TableHead>Дата</TableHead>
                    <TableHead>Индикаторы</TableHead>
                    <TableHead className="text-right">Действие</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {reports.map((report) => {
                    const isGenerating = !report.url;
                    return (
                      <TableRow key={String(report.id)}>
                        <TableCell>
                          <div className="font-medium">
                            {report.companyName || "—"}
                          </div>
                          {isGenerating && (
                            <div className="mt-1 flex items-center gap-1 text-xs text-muted-foreground">
                              <Loader2 className="h-3.5 w-3.5 animate-spin" />
                              Формируется
                            </div>
                          )}
                        </TableCell>
                        <TableCell className="font-mono text-sm">
                          {report.bin}
                        </TableCell>
                        <TableCell className="text-sm text-muted-foreground">
                          {formatTimestamp(
                            report.reportDate ?? report.createdAt,
                          )}
                        </TableCell>
                        <TableCell>
                          <Button
                            variant="outline"
                            size="sm"
                            className="h-7 gap-2"
                            disabled={isGenerating}
                            onClick={() => setSelectedReport(report)}
                          >
                            <List className="h-4 w-4" />
                            Показать
                          </Button>
                        </TableCell>
                        <TableCell className="text-right">
                          {report.url && (
                            <Button
                              variant="link"
                              size="sm"
                              onClick={() =>
                                window.open(
                                  report.url,
                                  "_blank",
                                  "noopener,noreferrer",
                                )
                              }
                            >
                              Скачать
                            </Button>
                          )}
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
            )}
          </CollapsibleSection>

          <CollapsibleSection
            title="Выгрузки данных"
            count={unloads.length}
            open={unloadsOpen}
            onToggle={() => setUnloadsOpen((v) => !v)}
          >
            {!unloads.length ? (
              <div className="py-6 text-center text-sm text-muted-foreground">
                Нет выгрузок данных
              </div>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Индикатор</TableHead>
                    <TableHead>Приоритет</TableHead>
                    <TableHead>Создано</TableHead>
                    <TableHead>Обновлено</TableHead>
                    <TableHead>Статус</TableHead>
                    <TableHead>Действие</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {unloads.map((unload) => (
                    <TableRow key={String(unload.unloadId)}>
                      <TableCell className="text-sm font-medium">
                        {getUnloadIndicatorLabel(unload.indicator)}
                      </TableCell>
                      <TableCell className="text-sm text-muted-foreground">
                        {PRIORITY_LABELS[unload.priority] ??
                          String(unload.priority)}
                      </TableCell>
                      <TableCell className="text-sm text-muted-foreground">
                        {formatTimestamp(unload.createdAt)}
                      </TableCell>
                      <TableCell className="text-sm text-muted-foreground">
                        {formatTimestamp(unload.updatedAt)}
                      </TableCell>
                      <TableCell>
                        <span
                          className={`rounded px-1.5 py-0.5 text-xs font-medium ${UNLOAD_STATUS_COLORS[unload.status] ?? "bg-muted text-muted-foreground"}`}
                        >
                          {unload.status === 2 && (
                            <Loader2 className="mr-1 inline h-3 w-3 animate-spin" />
                          )}
                          {UNLOAD_STATUS_LABELS[unload.status] ??
                            String(unload.status)}
                        </span>
                      </TableCell>
                      <TableCell>
                        {unload.status === 3 ? (
                          <Button
                            size="sm"
                            variant="outline"
                            className="h-7 text-xs"
                            onClick={() =>
                              downloadMutation.mutate(unload.unloadId)
                            }
                            disabled={downloadMutation.isPending}
                          >
                            <Download className="mr-1 h-3 w-3" />
                            Скачать
                          </Button>
                        ) : unload.status === 1 || unload.status === 2 ? (
                          <Button
                            size="sm"
                            variant="ghost"
                            className="h-7 text-xs text-muted-foreground"
                            onClick={() =>
                              cancelMutation.mutate(unload.unloadId)
                            }
                            disabled={cancelMutation.isPending}
                          >
                            <X className="mr-1 h-3 w-3" />
                            Отмена
                          </Button>
                        ) : null}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </CollapsibleSection>
        </div>
      )}

      {/* Indicators detail modal */}
      <Dialog
        open={!!selectedReport}
        onOpenChange={(open) => !open && setSelectedReport(null)}
      >
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>Индикаторы по отчёту</DialogTitle>
          </DialogHeader>
          {selectedReport &&
            (() => {
              const items = reportIndicators(selectedReport);
              return (
                <div className="space-y-3">
                  <div className="space-y-1 rounded-md bg-muted/60 p-3 text-sm">
                    <div>
                      <span className="text-muted-foreground">Название: </span>
                      {selectedReport.companyName || "—"}
                    </div>
                    <div>
                      <span className="text-muted-foreground">БИН: </span>
                      {selectedReport.bin}
                    </div>
                  </div>
                  {items.length === 0 ? (
                    <div className="py-4 text-center text-sm text-muted-foreground">
                      Нет данных по индикаторам
                    </div>
                  ) : (
                    <div className="max-h-[50vh] space-y-2 overflow-y-auto pr-1">
                      {items.map((item, i) => (
                        <div
                          key={i}
                          className="flex items-center justify-between rounded-md border px-3 py-2 text-sm"
                        >
                          <span className="mr-3">{item.name}</span>
                          <Badge variant="secondary">{item.count}</Badge>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              );
            })()}
        </DialogContent>
      </Dialog>

      {/* Create unload dialog */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Создать выгрузку</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-2">
              <label className="text-sm font-medium">Индикатор</label>
              <Select
                value={selectedIndicator}
                onValueChange={setSelectedIndicator}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {CREATE_UNLOAD_INDICATORS.map((indicator) => (
                    <SelectItem key={indicator} value={String(indicator)}>
                      {UNLOAD_INDICATOR_LABELS[indicator]}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium">Приоритет</label>
              <Select
                value={selectedPriority}
                onValueChange={setSelectedPriority}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(PRIORITY_LABELS).map(([k, v]) => (
                    <SelectItem key={k} value={k}>
                      {v}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              Отмена
            </Button>
            <Button
              onClick={() =>
                createMutation.mutate({
                  priority: Number(selectedPriority),
                  indicator: Number(selectedIndicator),
                  author: user?.username ?? "",
                })
              }
              disabled={createMutation.isPending}
            >
              {createMutation.isPending ? "Создание..." : "Создать"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

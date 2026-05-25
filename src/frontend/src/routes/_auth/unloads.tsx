import { createFileRoute } from "@tanstack/react-router";
import {
  AlertTriangle,
  ChevronDown,
  Clock,
  Download,
  List,
  Loader2,
  RotateCcw,
  X,
} from "lucide-react";
import { useState } from "react";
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
import {
  INDICATOR_LABELS,
  SORT_INDICATOR_LABELS,
  UNLOAD_INDICATOR_TOKEN_LABELS,
} from "@/lib/bindings";
import {
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { useListMyCompanyReports } from "@/shared/api/company-indicators";
import type {
  IndicatorCounts,
  MyCompanyReport,
} from "@/shared/api/company-indicators";
import { SortOrder } from "@/shared/api/proto";
import {
  useUnloadList,
  useCreateUnload,
  useCancelUnload,
  useDownloadUnload,
  Indicator,
} from "@/shared/api/unloads";
import type { UnloadRequest } from "@/shared/api/unloads";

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
  [Indicator.CONTRACT_SUM_INCREASE]: INDICATOR_LABELS.contract_sum_increase,
  [Indicator.PARTNERSHIP_INTENSITY]: INDICATOR_LABELS.partnership_intensity,
  [Indicator.ACCELERATED_PAYMENTS]: INDICATOR_LABELS.accelerated_payments,
  [Indicator.ALL]: "Все индикаторы",
  [Indicator.SUPER_DUMPING]: INDICATOR_LABELS.super_dumping,
  [Indicator.MINIMAL_DUMPING]: INDICATOR_LABELS.minimal_dumping,
  [Indicator.JOINT_BIDDERS]: INDICATOR_LABELS.joint_bidders,
  [Indicator.ANOMALOUS_PRICES]: INDICATOR_LABELS.anomalous_prices,
  [Indicator.CONTRACT_FRAGMENTATION]: INDICATOR_LABELS.contract_fragmentation,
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

const INDICATOR_COUNT_FIELDS: Array<{
  label: string;
  key: keyof IndicatorCounts;
}> = [
  { label: INDICATOR_LABELS.contract_sum_increase, key: "contractSumIncrease" },
  {
    label: INDICATOR_LABELS.partnership_intensity,
    key: "partnershipIntensity",
  },
  { label: INDICATOR_LABELS.accelerated_payments, key: "acceleratedPayments" },
  { label: INDICATOR_LABELS.super_dumping, key: "superDumping" },
  { label: INDICATOR_LABELS.minimal_dumping, key: "minimalDumping" },
  { label: INDICATOR_LABELS.joint_bidders, key: "jointBidders" },
  { label: INDICATOR_LABELS.anomalous_prices, key: "anomalousPrices" },
  {
    label: INDICATOR_LABELS.contract_fragmentation,
    key: "contractFragmentation",
  },
];

const STALE_ACTIVE_UNLOAD_MS = 15 * 60 * 1000;

function indicatorLabel(token: string): string {
  return UNLOAD_INDICATOR_TOKEN_LABELS[token.trim()] ?? token.trim();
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

function formatSortField(field: string): string {
  return field.replaceAll("_", " ");
}

function getRequestChips(
  request: UnloadRequest | undefined,
): Array<{ label: string; muted?: boolean }> {
  if (!request) return [{ label: "Параметры не сохранены", muted: true }];

  const chips: Array<{ label: string; muted?: boolean }> = [];
  if (request.isFetchAll) {
    chips.push({ label: "Все найденные записи" });
  } else if (request.page || request.limit) {
    chips.push({
      label: `Страница ${request.page || 1}, лимит ${request.limit || "—"}`,
    });
  }

  if (request.year) chips.push({ label: `Год: ${request.year}` });

  const search = request.searchText;
  if (search?.customer) chips.push({ label: `Заказчик: ${search.customer}` });
  if (search?.supplier) chips.push({ label: `Поставщик: ${search.supplier}` });
  if (search?.id) chips.push({ label: `ID: ${search.id}` });

  request.sortCriteria.slice(0, 2).forEach((criteria) => {
    const direction =
      criteria.sortOrder === SortOrder.ASC ? "по возрастанию" : "по убыванию";
    const indicator = SORT_INDICATOR_LABELS[criteria.indicator];
    chips.push({
      label: `Сортировка: ${formatSortField(criteria.sortField)} ${direction}${
        indicator ? `, ${indicator}` : ""
      }`,
    });
  });

  if (request.sortCriteria.length > 2) {
    chips.push({ label: `Ещё сортировок: ${request.sortCriteria.length - 2}` });
  }

  return chips.length ? chips : [{ label: "Без дополнительных фильтров" }];
}

function getUnloadAgeCue(unload: {
  status: number;
  createdAt?: { seconds?: bigint; nanos?: number };
  updatedAt?: { seconds?: bigint; nanos?: number };
}): {
  label: string;
  variant: "default" | "warning" | "muted";
  icon: typeof Clock | typeof AlertTriangle;
} {
  const updatedAt = timestampToDate(unload.updatedAt);
  const createdAt = timestampToDate(unload.createdAt);
  const referenceDate = updatedAt ?? createdAt;
  const active = unload.status === 1 || unload.status === 2;

  if (!referenceDate) {
    return {
      label: "Нет времени обновления",
      variant: "muted",
      icon: AlertTriangle,
    };
  }

  const ageMs = Date.now() - referenceDate.getTime();
  if (active && ageMs > STALE_ACTIVE_UNLOAD_MS) {
    return {
      label: `Нет обновлений ${formatRelativeTime(referenceDate)}`,
      variant: "warning",
      icon: AlertTriangle,
    };
  }

  if (active) {
    return {
      label: `Обновлено ${formatRelativeTime(referenceDate)}`,
      variant: "default",
      icon: Clock,
    };
  }

  return {
    label: `Изменено ${formatRelativeTime(referenceDate)}`,
    variant: "muted",
    icon: Clock,
  };
}

function getUnloadStatusHint(status: number): string {
  if (status === 1)
    return "Задача в очереди, список обновляется автоматически.";
  if (status === 2)
    return "Файл формируется, скачивание появится после готовности.";
  if (status === 3)
    return "Файл готов. Ссылка на скачивание откроется в новой вкладке.";
  if (status === 4)
    return "Выгрузка завершилась ошибкой, её можно запустить повторно.";
  if (status === 5)
    return "Выгрузка отменена, параметры можно использовать снова.";
  return "Статус выгрузки получен от сервера.";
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
  const [unloadsOpen, setUnloadsOpen] = useState(true);
  const [reportsOpen, setReportsOpen] = useState(true);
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

  return (
    <div className="space-y-4">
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
                    <TableHead>Параметры</TableHead>
                    <TableHead>Создано</TableHead>
                    <TableHead>Обновлено</TableHead>
                    <TableHead>Статус</TableHead>
                    <TableHead className="text-right">Действие</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {unloads.map((unload) => {
                    const ageCue = getUnloadAgeCue(unload);
                    const AgeIcon = ageCue.icon;
                    const canRepeat = !isViewer && unload.indicator !== 0;
                    return (
                      <TableRow key={String(unload.unloadId)}>
                        <TableCell className="min-w-48 text-sm font-medium">
                          {getUnloadIndicatorLabel(unload.indicator)}
                        </TableCell>
                        <TableCell className="max-w-md">
                          <div className="flex flex-wrap gap-1.5">
                            {getRequestChips(unload.request).map((chip) => (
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
                            ))}
                          </div>
                        </TableCell>
                        <TableCell className="text-sm text-muted-foreground">
                          <div>{formatTimestamp(unload.createdAt)}</div>
                          <div className="text-xs">
                            {formatRelativeTime(
                              timestampToDate(unload.createdAt),
                            )}
                          </div>
                        </TableCell>
                        <TableCell className="text-sm text-muted-foreground">
                          <div>{formatTimestamp(unload.updatedAt)}</div>
                          <div
                            className={`flex items-center gap-1 text-xs ${
                              ageCue.variant === "warning"
                                ? "text-amber-700 dark:text-amber-400"
                                : ""
                            }`}
                          >
                            <AgeIcon className="h-3 w-3" />
                            {ageCue.label}
                          </div>
                        </TableCell>
                        <TableCell>
                          <div className="space-y-1">
                            <span
                              className={`rounded px-1.5 py-0.5 text-xs font-medium ${UNLOAD_STATUS_COLORS[unload.status] ?? "bg-muted text-muted-foreground"}`}
                            >
                              {unload.status === 2 && (
                                <Loader2 className="mr-1 inline h-3 w-3 animate-spin" />
                              )}
                              {UNLOAD_STATUS_LABELS[unload.status] ??
                                String(unload.status)}
                            </span>
                            <div className="max-w-56 text-xs text-muted-foreground">
                              {getUnloadStatusHint(unload.status)}
                            </div>
                          </div>
                        </TableCell>
                        <TableCell className="text-right">
                          <div className="flex justify-end gap-2">
                            {unload.status === 3 && (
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
                            )}
                            {unload.status === 1 || unload.status === 2 ? (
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
                            {canRepeat && (
                              <Button
                                size="sm"
                                variant="ghost"
                                className="h-7 text-xs"
                                onClick={() =>
                                  createMutation.mutate({
                                    indicator: unload.indicator,
                                    author: user?.username ?? "",
                                    request: unload.request,
                                  })
                                }
                                disabled={createMutation.isPending}
                              >
                                <RotateCcw className="mr-1 h-3 w-3" />
                                Повторить
                              </Button>
                            )}
                          </div>
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
            )}
          </CollapsibleSection>
        </div>
      )}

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
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              Отмена
            </Button>
            <Button
              onClick={() =>
                createMutation.mutate({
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

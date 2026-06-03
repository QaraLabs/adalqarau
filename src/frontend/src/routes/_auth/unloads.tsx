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
  useIndicatorLabels,
  useSortIndicatorLabels,
  useUnloadIndicatorTokenLabels,
} from "@/lib/bindings";
import {
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { getLocale } from "@/paraglide/runtime.js";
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
] as const;

const STALE_ACTIVE_UNLOAD_MS = 15 * 60 * 1000;

const copyByLocale = {
  ru: {
    statuses: {
      1: "Ожидание",
      2: "Обработка",
      3: "Готово",
      4: "Ошибка",
      5: "Отменено",
    },
    indicatorUnknown: "Неизвестно",
    allIndicators: "Все индикаторы",
    suspiciousContracts: "Подозрительные договоры",
    noSavedParams: "Параметры не сохранены",
    allFoundRecords: "Все найденные записи",
    pageLimit: (page: number, limit: number | string) =>
      `Страница ${page}, лимит ${limit}`,
    year: (year: number) => `Год: ${year}`,
    customer: (value: string) => `Заказчик: ${value}`,
    supplier: (value: string) => `Поставщик: ${value}`,
    sortAsc: "по возрастанию",
    sortDesc: "по убыванию",
    sort: (field: string, direction: string, indicator?: string) =>
      `Сортировка: ${field} ${direction}${indicator ? `, ${indicator}` : ""}`,
    moreSorts: (count: number) => `Ещё сортировок: ${count}`,
    noExtraFilters: "Без дополнительных фильтров",
    noUpdateTime: "Нет времени обновления",
    noUpdates: (time: string) => `Нет обновлений ${time}`,
    updated: (time: string) => `Обновлено ${time}`,
    changed: (time: string) => `Изменено ${time}`,
    hints: {
      1: "Задача в очереди, список обновляется автоматически.",
      2: "Файл формируется, скачивание появится после готовности.",
      3: "Файл готов. Ссылка на скачивание откроется в новой вкладке.",
      4: "Выгрузка завершилась ошибкой, её можно запустить повторно.",
      5: "Выгрузка отменена, параметры можно использовать снова.",
      fallback: "Статус выгрузки получен от сервера.",
    },
    pageTitle: "Выгрузки и отчёты",
    createUnload: "Создать выгрузку",
    emptyAll: "Нет выгрузок и отчётов",
    companyReports: "Отчёты по компаниям",
    noCompanyReports: "Нет отчётов по компаниям",
    name: "Название",
    bin: "БИН",
    date: "Дата",
    indicators: "Индикаторы",
    action: "Действие",
    generating: "Формируется",
    show: "Показать",
    download: "Скачать",
    dataUnloads: "Выгрузки данных",
    noDataUnloads: "Нет выгрузок данных",
    indicator: "Индикатор",
    params: "Параметры",
    created: "Создано",
    updatedHead: "Обновлено",
    status: "Статус",
    cancel: "Отмена",
    repeat: "Повторить",
    reportIndicatorsTitle: "Индикаторы по отчёту",
    noIndicatorData: "Нет данных по индикаторам",
    create: "Создать",
    creating: "Создание...",
  },
  en: {
    statuses: {
      1: "Pending",
      2: "Processing",
      3: "Ready",
      4: "Error",
      5: "Cancelled",
    },
    indicatorUnknown: "Unknown",
    allIndicators: "All indicators",
    suspiciousContracts: "Suspicious contracts",
    noSavedParams: "Parameters were not saved",
    allFoundRecords: "All found records",
    pageLimit: (page: number, limit: number | string) =>
      `Page ${page}, limit ${limit}`,
    year: (year: number) => `Year: ${year}`,
    customer: (value: string) => `Customer: ${value}`,
    supplier: (value: string) => `Supplier: ${value}`,
    sortAsc: "ascending",
    sortDesc: "descending",
    sort: (field: string, direction: string, indicator?: string) =>
      `Sort: ${field} ${direction}${indicator ? `, ${indicator}` : ""}`,
    moreSorts: (count: number) => `More sorts: ${count}`,
    noExtraFilters: "No additional filters",
    noUpdateTime: "No update time",
    noUpdates: (time: string) => `No updates ${time}`,
    updated: (time: string) => `Updated ${time}`,
    changed: (time: string) => `Changed ${time}`,
    hints: {
      1: "The job is queued, the list updates automatically.",
      2: "The file is being generated. Download will appear when it is ready.",
      3: "The file is ready. The download link opens in a new tab.",
      4: "The export failed and can be started again.",
      5: "The export was cancelled. You can reuse its parameters.",
      fallback: "Export status was received from the server.",
    },
    pageTitle: "Exports and reports",
    createUnload: "Create export",
    emptyAll: "No exports or reports",
    companyReports: "Company reports",
    noCompanyReports: "No company reports",
    name: "Name",
    bin: "BIN",
    date: "Date",
    indicators: "Indicators",
    action: "Action",
    generating: "Generating",
    show: "Show",
    download: "Download",
    dataUnloads: "Data exports",
    noDataUnloads: "No data exports",
    indicator: "Indicator",
    params: "Parameters",
    created: "Created",
    updatedHead: "Updated",
    status: "Status",
    cancel: "Cancel",
    repeat: "Repeat",
    reportIndicatorsTitle: "Report indicators",
    noIndicatorData: "No indicator data",
    create: "Create",
    creating: "Creating...",
  },
  kk: {
    statuses: {
      1: "Күтуде",
      2: "Өңделуде",
      3: "Дайын",
      4: "Қате",
      5: "Болдырылмады",
    },
    indicatorUnknown: "Белгісіз",
    allIndicators: "Барлық индикаторлар",
    suspiciousContracts: "Күдікті шарттар",
    noSavedParams: "Параметрлер сақталмаған",
    allFoundRecords: "Табылған барлық жазбалар",
    pageLimit: (page: number, limit: number | string) =>
      `${page}-бет, лимит ${limit}`,
    year: (year: number) => `Жыл: ${year}`,
    customer: (value: string) => `Тапсырыс беруші: ${value}`,
    supplier: (value: string) => `Жеткізуші: ${value}`,
    sortAsc: "өсу ретімен",
    sortDesc: "кему ретімен",
    sort: (field: string, direction: string, indicator?: string) =>
      `Сұрыптау: ${field} ${direction}${indicator ? `, ${indicator}` : ""}`,
    moreSorts: (count: number) => `Тағы сұрыптаулар: ${count}`,
    noExtraFilters: "Қосымша сүзгілер жоқ",
    noUpdateTime: "Жаңарту уақыты жоқ",
    noUpdates: (time: string) => `Жаңарту жоқ ${time}`,
    updated: (time: string) => `Жаңартылды ${time}`,
    changed: (time: string) => `Өзгертілді ${time}`,
    hints: {
      1: "Тапсырма кезекте, тізім автоматты түрде жаңартылады.",
      2: "Файл жасалып жатыр. Дайын болғанда жүктеу пайда болады.",
      3: "Файл дайын. Жүктеу сілтемесі жаңа қойындыда ашылады.",
      4: "Экспорт қатемен аяқталды, оны қайта іске қосуға болады.",
      5: "Экспорт болдырылмады, параметрлерді қайта қолдануға болады.",
      fallback: "Экспорт мәртебесі серверден алынды.",
    },
    pageTitle: "Экспорттар мен есептер",
    createUnload: "Экспорт жасау",
    emptyAll: "Экспорттар мен есептер жоқ",
    companyReports: "Компаниялар бойынша есептер",
    noCompanyReports: "Компаниялар бойынша есеп жоқ",
    name: "Атауы",
    bin: "БСН",
    date: "Күні",
    indicators: "Индикаторлар",
    action: "Әрекет",
    generating: "Жасалуда",
    show: "Көрсету",
    download: "Жүктеу",
    dataUnloads: "Деректер экспорты",
    noDataUnloads: "Деректер экспорты жоқ",
    indicator: "Индикатор",
    params: "Параметрлер",
    created: "Жасалды",
    updatedHead: "Жаңартылды",
    status: "Мәртебе",
    cancel: "Болдырмау",
    repeat: "Қайталау",
    reportIndicatorsTitle: "Есеп индикаторлары",
    noIndicatorData: "Индикаторлар бойынша дерек жоқ",
    create: "Жасау",
    creating: "Жасалуда...",
  },
};

type UnloadsCopy = (typeof copyByLocale)["ru"];

function buildUnloadIndicatorLabels(
  copy: UnloadsCopy,
  indicatorLabels: ReturnType<typeof useIndicatorLabels>,
): Record<Indicator, string> {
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
  unloadIndicatorLabels: Record<Indicator, string>,
): string {
  return unloadIndicatorLabels[indicator as Indicator] ?? String(indicator);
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
  } else if (request.page || request.limit) {
    chips.push({
      label: copy.pageLimit(request.page || 1, request.limit || "—"),
    });
  }

  if (request.year) chips.push({ label: copy.year(request.year) });

  const search = request.searchText;
  if (search?.customer) chips.push({ label: copy.customer(search.customer) });
  if (search?.supplier) chips.push({ label: copy.supplier(search.supplier) });
  if (search?.id) chips.push({ label: `ID: ${search.id}` });

  request.sortCriteria.slice(0, 2).forEach((criteria) => {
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
  });

  if (request.sortCriteria.length > 2) {
    chips.push({ label: copy.moreSorts(request.sortCriteria.length - 2) });
  }

  return chips.length ? chips : [{ label: copy.noExtraFilters }];
}

function getUnloadAgeCue(
  unload: {
    status: number;
    createdAt?: { seconds?: bigint; nanos?: number };
    updatedAt?: { seconds?: bigint; nanos?: number };
  },
  copy: UnloadsCopy,
): {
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
      label: copy.noUpdateTime,
      variant: "muted",
      icon: AlertTriangle,
    };
  }

  const ageMs = Date.now() - referenceDate.getTime();
  if (active && ageMs > STALE_ACTIVE_UNLOAD_MS) {
    return {
      label: copy.noUpdates(formatRelativeTime(referenceDate)),
      variant: "warning",
      icon: AlertTriangle,
    };
  }

  if (active) {
    return {
      label: copy.updated(formatRelativeTime(referenceDate)),
      variant: "default",
      icon: Clock,
    };
  }

  return {
    label: copy.changed(formatRelativeTime(referenceDate)),
    variant: "muted",
    icon: Clock,
  };
}

function getUnloadStatusHint(status: number, copy: UnloadsCopy): string {
  return (
    copy.hints[status as keyof Omit<typeof copy.hints, "fallback">] ??
    copy.hints.fallback
  );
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
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const indicatorLabels = useIndicatorLabels();
  const sortIndicatorLabels = useSortIndicatorLabels();
  const unloadIndicatorTokenLabels = useUnloadIndicatorTokenLabels();
  const unloadIndicatorLabels = buildUnloadIndicatorLabels(
    copy,
    indicatorLabels,
  );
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
          <h2 className="text-xl font-semibold">{copy.pageTitle}</h2>
        </div>
        {!isViewer && (
          <Button onClick={() => setCreateOpen(true)}>
            <Download className="mr-2 h-4 w-4" />
            {copy.createUnload}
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
          {copy.emptyAll}
        </div>
      ) : (
        <div className="space-y-4">
          <CollapsibleSection
            title={copy.companyReports}
            count={reports.length}
            open={reportsOpen}
            onToggle={() => setReportsOpen((v) => !v)}
          >
            {!reports.length ? (
              <div className="py-6 text-center text-sm text-muted-foreground">
                {copy.noCompanyReports}
              </div>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>{copy.name}</TableHead>
                    <TableHead>{copy.bin}</TableHead>
                    <TableHead>{copy.date}</TableHead>
                    <TableHead>{copy.indicators}</TableHead>
                    <TableHead className="text-right">{copy.action}</TableHead>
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
                              {copy.generating}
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
                            {copy.show}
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
                              {copy.download}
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
            title={copy.dataUnloads}
            count={unloads.length}
            open={unloadsOpen}
            onToggle={() => setUnloadsOpen((v) => !v)}
          >
            {!unloads.length ? (
              <div className="py-6 text-center text-sm text-muted-foreground">
                {copy.noDataUnloads}
              </div>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>{copy.indicator}</TableHead>
                    <TableHead>{copy.params}</TableHead>
                    <TableHead>{copy.created}</TableHead>
                    <TableHead>{copy.updatedHead}</TableHead>
                    <TableHead>{copy.status}</TableHead>
                    <TableHead className="text-right">{copy.action}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {unloads.map((unload) => {
                    const ageCue = getUnloadAgeCue(unload, copy);
                    const AgeIcon = ageCue.icon;
                    const canRepeat = !isViewer && unload.indicator !== 0;
                    return (
                      <TableRow key={String(unload.unloadId)}>
                        <TableCell className="min-w-48 text-sm font-medium">
                          {getUnloadIndicatorLabel(
                            unload.indicator,
                            unloadIndicatorLabels,
                          )}
                        </TableCell>
                        <TableCell className="max-w-md">
                          <div className="flex flex-wrap gap-1.5">
                            {getRequestChips(
                              unload.request,
                              copy,
                              sortIndicatorLabels,
                            ).map((chip) => (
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
                              {copy.statuses[
                                unload.status as keyof typeof copy.statuses
                              ] ?? String(unload.status)}
                            </span>
                            <div className="max-w-56 text-xs text-muted-foreground">
                              {getUnloadStatusHint(unload.status, copy)}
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
                                {copy.download}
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
                                {copy.cancel}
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
                                {copy.repeat}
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
            <DialogTitle>{copy.reportIndicatorsTitle}</DialogTitle>
          </DialogHeader>
          {selectedReport &&
            (() => {
              const items = reportIndicators(
                selectedReport,
                copy,
                indicatorLabels,
                unloadIndicatorTokenLabels,
              );
              return (
                <div className="space-y-3">
                  <div className="space-y-1 rounded-md bg-muted/60 p-3 text-sm">
                    <div>
                      <span className="text-muted-foreground">
                        {copy.name}:{" "}
                      </span>
                      {selectedReport.companyName || "—"}
                    </div>
                    <div>
                      <span className="text-muted-foreground">
                        {copy.bin}:{" "}
                      </span>
                      {selectedReport.bin}
                    </div>
                  </div>
                  {items.length === 0 ? (
                    <div className="py-4 text-center text-sm text-muted-foreground">
                      {copy.noIndicatorData}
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
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              {copy.cancel}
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
              {createMutation.isPending ? copy.creating : copy.create}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

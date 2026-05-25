import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import {
  AlertCircle,
  AlertTriangle,
  ArrowDownUp,
  Check,
  ChevronLeft,
  ChevronRight,
  Clock,
  Database,
  Download,
  ExternalLink,
  Filter,
  Link2,
  Loader2,
  ShieldAlert,
  TrendingUp,
  Users,
} from "lucide-react";
import { useState } from "react";
import { z } from "zod";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { DatePicker } from "@/components/ui/date-picker";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Textarea } from "@/components/ui/textarea";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useAuth } from "@/lib/auth-context";
import { ALL_REGIONS, REGION_LABELS } from "@/lib/bindings";
import {
  formatCurrency,
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import { useContractSumIncreaseFaktTradeMethods } from "@/shared/api/indicators/contract-sum-increase";
import { IndicatorStatus } from "@/shared/api/proto";
import {
  ContractVerdict,
  IndicatorVerdict,
  useSetContractVerdict,
  useSuspiciousContracts,
  useSuspiciousContractHistory,
} from "@/shared/api/suspicious-contracts";
import type { SuspiciousContract } from "@/shared/api/suspicious-contracts";
import { Indicator, useCreateUnload } from "@/shared/api/unloads";

const CONTRACT_STATUS_OPTIONS = [
  { value: "active", label: "Действует", statusIds: [190, 290, 310] },
  { value: "changed", label: "Изменён", statusIds: [455] },
  { value: "extra_agreement", label: "Доп. соглашение", statusIds: [450] },
  {
    value: "termination_pending",
    label: "Ожид. расторжения",
    statusIds: [345],
  },
] as const;

const QUEUE_MODES = [
  {
    value: "risk",
    label: "Сначала высокий риск",
    description: "Максимальный балл и активные факторы",
  },
  {
    value: "review",
    label: "Очередь разбора",
    description: "Неразобранные договоры с баллом от 60",
  },
  {
    value: "fresh",
    label: "Недавно обновлены",
    description: "Свежие пересчёты сверху",
  },
  {
    value: "amount",
    label: "Крупные суммы",
    description: "Финансово значимые договоры",
  },
] as const;

type QueueMode = (typeof QUEUE_MODES)[number]["value"];

export const Route = createFileRoute("/_auth/suspicious-contracts")({
  validateSearch: zodValidator(
    z.object({
      page: z.number().optional().catch(undefined),
      pageSize: z.number().optional().catch(undefined),
      regionId: z.number().optional().catch(undefined),
      riskLevel: z.coerce.string().optional(),
      minScore: z.coerce.string().optional(),
      fromDate: z.coerce.string().optional(),
      toDate: z.coerce.string().optional(),
      customerBin: z.coerce.string().optional(),
      supplierBin: z.coerce.string().optional(),
      sortBy: z.coerce.string().optional(),
      sortOrder: z.enum(["asc", "desc"]).optional(),
      contractStatus: z.coerce.string().optional(),
      faktTradeMethod: z.coerce.string().optional(),
      queueMode: z.enum(["risk", "review", "fresh", "amount"]).optional(),
    }),
  ),
  component: SuspiciousContractsPage,
});

const FACTOR_LABELS: Record<string, string> = {
  low_competition: "Низкая конкуренция",
  price_deviation: "Отклонение цены",
  fragmentation_risk: "Риск фрагментации",
  link_concentration: "Концентрация связей",
  historical_issues: "Исторические нарушения",
  single_bidder: "Единственный участник",
  direct_award: "Прямое заключение",
  short_deadline: "Сжатые сроки",
  suspicious_supplier: "Подозрительный поставщик",
  supplier_dominance: "Доминирование поставщика",
  customer_supplier_link: "Связь заказчик-поставщик",
};

const RISK_LEVELS: Record<string, { label: string; class: string }> = {
  high: {
    label: "Высокий",
    class: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  },
  medium: {
    label: "Средний",
    class:
      "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400",
  },
  low: {
    label: "Низкий",
    class:
      "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  },
  // legacy uppercase keys
  HIGH: {
    label: "Высокий",
    class: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  },
  MEDIUM: {
    label: "Средний",
    class:
      "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400",
  },
  LOW: {
    label: "Низкий",
    class:
      "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  },
  CRITICAL: {
    label: "Критический",
    class: "bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300",
  },
};

const INDICATOR_VERDICT_LABELS: Record<IndicatorVerdict, string> = {
  [IndicatorVerdict.UNSPECIFIED]: "Не задано",
  [IndicatorVerdict.CONFIRMED]: "Подтверждён",
  [IndicatorVerdict.IRRELEVANT]: "Не сыграл роли",
};

function riskBadgeClass(score: number) {
  if (score >= 80)
    return "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400";
  if (score >= 60)
    return "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400";
  return "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400";
}

function formatPrecision(precision: number) {
  return `${Math.round(precision * 100)}%`;
}

function getRiskInfo(riskLevel: string) {
  return (
    RISK_LEVELS[riskLevel] ??
    RISK_LEVELS[riskLevel?.toLowerCase()] ?? {
      label: riskLevel || "Не определён",
      class: "bg-muted text-muted-foreground",
    }
  );
}

function getActiveFactors(contract: SuspiciousContract) {
  return [...contract.factorBreakdowns]
    .filter((factor) => factor.value > 0 || factor.contribution > 0)
    .sort((a, b) => b.contribution - a.contribution);
}

function getFactorLabel(factor: string) {
  return FACTOR_LABELS[factor] ?? factor;
}

function formatContribution(value: number) {
  return `+${value.toFixed(1)}`;
}

function getQueueModeConfig(mode: QueueMode) {
  if (mode === "review") {
    return { sortBy: "score", sortOrder: "desc" as const, minScore: "60" };
  }
  if (mode === "fresh") {
    return {
      sortBy: "lastUpdateDate",
      sortOrder: "desc" as const,
      minScore: undefined,
    };
  }
  if (mode === "amount") {
    return {
      sortBy: "contractSum",
      sortOrder: "desc" as const,
      minScore: undefined,
    };
  }
  return { sortBy: "score", sortOrder: "desc" as const, minScore: undefined };
}

function isPendingReview(contract: SuspiciousContract) {
  return (
    contract.contractVerdict === ContractVerdict.UNSPECIFIED ||
    contract.contractVerdict === ContractVerdict.IN_REVIEW
  );
}

function SuspiciousContractsPage() {
  const { user, isViewer } = useAuth();
  const navigate = useNavigate({ from: Route.fullPath });
  const filterControlClassName = "h-9 w-full text-sm";
  const {
    page = 1,
    pageSize = 50,
    regionId,
    riskLevel,
    minScore = "",
    fromDate = "",
    toDate = "",
    customerBin = "",
    supplierBin = "",
    sortBy = "score",
    sortOrder = "desc",
    contractStatus = "",
    faktTradeMethod,
    queueMode = "risk",
  } = Route.useSearch();

  // UI state (not in URL)
  const [selectedId, setSelectedId] = useState<bigint | null>(null);
  const [copied, setCopied] = useState(false);
  const [verdictDialog, setVerdictDialog] = useState<{
    contract: SuspiciousContract;
    verdict: ContractVerdict;
  } | null>(null);
  const [verdictComment, setVerdictComment] = useState("");
  const [indicatorSelection, setIndicatorSelection] = useState<
    Record<string, boolean>
  >({});

  function update(updates: Record<string, unknown>, resetPage = true) {
    void navigate({
      search: (prev) => ({
        ...prev,
        ...updates,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  }

  // User region access
  const userRegions: number[] = user?.regions ?? [];
  const hasAllRegions = !userRegions.length || userRegions.includes(0);
  const accessibleRegions: number[] = hasAllRegions
    ? ALL_REGIONS
    : userRegions.filter((r) => r !== 0);

  const selectedStatusIds = contractStatus
    ? (CONTRACT_STATUS_OPTIONS.find((o) => o.value === contractStatus)
        ?.statusIds ?? [])
    : [];

  const { data: methodsData } = useContractSumIncreaseFaktTradeMethods();

  const { data, isLoading, isFetching } = useSuspiciousContracts({
    page,
    pageSize,
    regionId,
    fromDate: fromDate || undefined,
    toDate: toDate || undefined,
    minScore: minScore ? Number(minScore) : undefined,
    riskLevel: riskLevel || undefined,
    customerBin: customerBin || undefined,
    supplierBin: supplierBin || undefined,
    sortBy,
    sortOrder,
    statusIds: selectedStatusIds.length ? [...selectedStatusIds] : undefined,
    faktTradeMethod: faktTradeMethod || undefined,
  });

  const { data: historyData } = useSuspiciousContractHistory(selectedId);
  const exportMutation = useCreateUnload();
  const setVerdictMutation = useSetContractVerdict();

  const items = data?.items ?? [];
  const meta = data?.meta;
  const total = meta ? Number(meta.total) : 0;
  const totalPages = meta ? Math.max(1, Math.ceil(total / pageSize)) : 1;
  const isStale = meta?.stale ?? false;
  const dataFreshness = meta?.dataFreshness
    ? timestampToDate(meta.dataFreshness)
    : null;
  const activeQueueMode = QUEUE_MODES.some((mode) => mode.value === queueMode)
    ? queueMode
    : "risk";
  const displayedItems =
    activeQueueMode === "review" ? items.filter(isPendingReview) : items;

  // Summary stats (from current page)
  const highRiskCount = displayedItems.filter((c) => c.score >= 80).length;
  const mediumRiskCount = displayedItems.filter(
    (c) => c.score >= 60 && c.score < 80,
  ).length;
  const avgScore = displayedItems.length
    ? Math.round(
        displayedItems.reduce((s, c) => s + c.score, 0) / displayedItems.length,
      )
    : null;
  const pendingReviewCount = items.filter(isPendingReview).length;
  const inProgressCount = items.filter(
    (c) => c.contractVerdict === ContractVerdict.IN_PROGRESS,
  ).length;
  const confirmedFeedbackCount = items.reduce(
    (sum, contract) =>
      sum +
      contract.indicatorFeedback.filter(
        (item) => item.verdict === IndicatorVerdict.CONFIRMED,
      ).length,
    0,
  );

  // Preset dates
  const yesterday = new Date();
  yesterday.setDate(yesterday.getDate() - 1);
  const yesterdayStr = yesterday.toISOString().slice(0, 10);

  const highPresetActive = riskLevel === "high";
  const score80PresetActive = minScore === "80";
  const new24PresetActive = fromDate === yesterdayStr;

  const hasActiveFilters =
    !!regionId ||
    !!fromDate ||
    !!toDate ||
    !!minScore ||
    !!riskLevel ||
    !!customerBin ||
    !!supplierBin ||
    !!contractStatus ||
    !!faktTradeMethod ||
    activeQueueMode !== "risk";

  function applyPreset(type: "high" | "score80" | "new24") {
    if (type === "high")
      update({ riskLevel: highPresetActive ? undefined : "high" });
    else if (type === "score80")
      update({ minScore: score80PresetActive ? undefined : "80" });
    else update({ fromDate: new24PresetActive ? undefined : yesterdayStr });
  }

  function clearFilters() {
    void navigate({
      search: () => ({
        sortBy: "score",
        sortOrder: "desc",
        pageSize: 50,
      }),
    });
  }

  function applyQueueMode(mode: QueueMode) {
    const config = getQueueModeConfig(mode);
    update({
      queueMode: mode === "risk" ? undefined : mode,
      sortBy: config.sortBy,
      sortOrder: config.sortOrder,
      minScore: config.minScore,
    });
  }

  function toggleSort(field: string) {
    if (sortBy === field) {
      update({ sortOrder: sortOrder === "desc" ? "asc" : "desc" });
    } else {
      update({ sortBy: field, sortOrder: "desc" });
    }
  }

  async function copyLink() {
    await navigator.clipboard.writeText(window.location.href);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  const selectedContract = items.find((c) => c.contractId === selectedId);

  const verdictFactors = verdictDialog
    ? verdictDialog.contract.factorBreakdowns.filter(
        (factor) => factor.value > 0 || factor.contribution > 0,
      )
    : [];

  const sortIcon = (field: string) => {
    if (sortBy !== field) return "↕";
    return sortOrder === "desc" ? "↓" : "↑";
  };

  function openVerdictDialog(
    contract: SuspiciousContract,
    verdict: ContractVerdict,
  ) {
    const currentSelections = Object.fromEntries(
      contract.indicatorFeedback.map((item) => [
        item.indicatorId,
        item.verdict === IndicatorVerdict.CONFIRMED,
      ]),
    );
    const defaultSelections = Object.fromEntries(
      contract.factorBreakdowns
        .filter((factor) => factor.value > 0 || factor.contribution > 0)
        .map((factor) => [
          factor.factor,
          currentSelections[factor.factor] ?? verdict === ContractVerdict.DONE,
        ]),
    );

    setVerdictDialog({ contract, verdict });
    setVerdictComment(contract.verdictComment ?? "");
    setIndicatorSelection(defaultSelections);
  }

  async function updateContractStatus(
    contract: SuspiciousContract,
    status: number,
    comment?: string,
  ) {
    await setVerdictMutation.mutateAsync({
      contractId: contract.contractId,
      verdict: status as unknown as ContractVerdict,
      comment: comment?.trim() ?? "",
      indicatorVerdicts: [],
    });
  }

  function handleStatusChange(contract: SuspiciousContract, status: number) {
    if (
      status === IndicatorStatus.DONE ||
      status === IndicatorStatus.CANCELLED
    ) {
      openVerdictDialog(contract, status as unknown as ContractVerdict);
      return;
    }

    void updateContractStatus(contract, status);
  }

  async function submitVerdict() {
    if (!verdictDialog) return;

    await setVerdictMutation.mutateAsync({
      contractId: verdictDialog.contract.contractId,
      verdict: verdictDialog.verdict,
      comment: verdictComment.trim(),
      indicatorVerdicts: verdictFactors.map((factor) => ({
        indicatorId: factor.factor,
        verdict: indicatorSelection[factor.factor]
          ? IndicatorVerdict.CONFIRMED
          : IndicatorVerdict.IRRELEVANT,
        precision: factor.precision,
      })),
    });

    setVerdictDialog(null);
    setVerdictComment("");
    setIndicatorSelection({});
  }

  return (
    <div className="min-w-0 space-y-4">
      <div className="flex items-start justify-between">
        <div>
          <h2 className="flex items-center gap-2 text-xl font-semibold">
            <ShieldAlert className="h-5 w-5 text-amber-600" />
            Подозрительные договоры
          </h2>
          <p className="mt-0.5 text-sm text-muted-foreground">
            Закупки с признаками коррупционного риска ·{" "}
            {total.toLocaleString("ru-RU")} записей
          </p>
        </div>
        {isFetching && !isLoading && (
          <Loader2 className="mt-1 h-4 w-4 animate-spin text-muted-foreground" />
        )}
      </div>

      {/* Info banner */}
      <div className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-400">
        <p className="font-medium">Раздел превентивного контроля</p>
        <p className="mt-0.5 text-amber-700 dark:text-amber-500">
          Показывает закупки с выявленными признаками риска. Данные обновляются
          каждые 12 часов.
        </p>
      </div>

      {/* Staleness indicator */}
      <div
        className={`grid gap-3 rounded-lg border px-4 py-3 md:grid-cols-[1.4fr_repeat(3,minmax(0,1fr))] ${
          isStale
            ? "border-amber-200 bg-amber-50 dark:border-amber-900 dark:bg-amber-950/30"
            : "bg-card"
        }`}
      >
        <div className="flex min-w-0 items-start gap-3">
          {isStale ? (
            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" />
          ) : (
            <Database className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
          )}
          <div className="min-w-0">
            <p className="text-sm font-medium">
              {isStale ? "Данные требуют внимания" : "Данные актуальны"}
            </p>
            <p className="text-xs text-muted-foreground">
              {dataFreshness
                ? `Последний пересчёт: ${formatRelativeTime(dataFreshness)}`
                : "Время пересчёта не передано API"}
            </p>
          </div>
        </div>
        <QueueStat
          icon={<ShieldAlert className="h-4 w-4" />}
          label="В очереди"
          value={pendingReviewCount}
        />
        <QueueStat
          icon={<Clock className="h-4 w-4" />}
          label="В работе"
          value={inProgressCount}
        />
        <QueueStat
          icon={<Check className="h-4 w-4" />}
          label="Подтв. факторов"
          value={confirmedFeedbackCount}
        />
      </div>

      {/* Summary stats */}
      {displayedItems.length > 0 && (
        <div className="grid grid-cols-3 gap-3">
          <div className="rounded-lg border bg-card p-3 text-center">
            <div className="flex items-center justify-center gap-1.5 text-red-600 dark:text-red-400">
              <AlertCircle className="h-4 w-4" />
              <span className="text-2xl font-bold">{highRiskCount}</span>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              Высокий риск (≥80)
            </p>
          </div>
          <div className="rounded-lg border bg-card p-3 text-center">
            <div className="flex items-center justify-center gap-1.5 text-amber-600 dark:text-amber-400">
              <AlertTriangle className="h-4 w-4" />
              <span className="text-2xl font-bold">{mediumRiskCount}</span>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              Средний риск (60–79)
            </p>
          </div>
          <div className="rounded-lg border bg-card p-3 text-center">
            <div className="flex items-center justify-center gap-1.5 text-blue-600 dark:text-blue-400">
              <TrendingUp className="h-4 w-4" />
              <span className="text-2xl font-bold">{avgScore ?? "—"}</span>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              Средний балл на странице
            </p>
          </div>
        </div>
      )}

      {/* Filters */}
      <div className="min-w-0 rounded-lg border bg-card/50 p-4">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <div>
            <p className="text-sm font-medium">Очередь расследования</p>
            <p className="text-xs text-muted-foreground">
              Приоритет, фильтры и сортировка для текущего разбора
            </p>
          </div>
          <Select
            value={activeQueueMode}
            onValueChange={(value) => applyQueueMode(value as QueueMode)}
          >
            <SelectTrigger className="h-9 w-full sm:w-[260px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {QUEUE_MODES.map((mode) => (
                <SelectItem key={mode.value} value={mode.value}>
                  {mode.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="mb-3 grid gap-2 md:grid-cols-4">
          {QUEUE_MODES.map((mode) => (
            <button
              key={mode.value}
              type="button"
              className={`rounded-lg border px-3 py-2 text-left transition-colors ${
                activeQueueMode === mode.value
                  ? "border-primary bg-primary/5"
                  : "bg-background hover:bg-muted/50"
              }`}
              onClick={() => applyQueueMode(mode.value)}
            >
              <div className="flex items-center gap-2 text-sm font-medium">
                {mode.value === "fresh" ? (
                  <Clock className="h-4 w-4 text-muted-foreground" />
                ) : mode.value === "amount" ? (
                  <TrendingUp className="h-4 w-4 text-muted-foreground" />
                ) : mode.value === "review" ? (
                  <Filter className="h-4 w-4 text-muted-foreground" />
                ) : (
                  <ArrowDownUp className="h-4 w-4 text-muted-foreground" />
                )}
                {mode.label}
              </div>
              <p className="mt-1 text-xs text-muted-foreground">
                {mode.description}
              </p>
            </button>
          ))}
        </div>
        <div className="grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-3">
          {/* Region */}
          {accessibleRegions.length > 1 && (
            <div className="flex min-w-0 flex-col gap-1">
              <Label className="text-xs">Регион</Label>
              <Select
                value={regionId ? String(regionId) : "all"}
                onValueChange={(v) =>
                  update({ regionId: v === "all" ? undefined : Number(v) })
                }
              >
                <SelectTrigger className={filterControlClassName}>
                  <SelectValue placeholder="Все регионы" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Все регионы</SelectItem>
                  {accessibleRegions.map((r) => (
                    <SelectItem key={r} value={String(r)}>
                      {REGION_LABELS[r] ?? String(r)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          )}

          {/* Risk level */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">Уровень риска</Label>
            <Select
              value={riskLevel ?? "any"}
              onValueChange={(v) =>
                update({ riskLevel: v === "any" ? undefined : v })
              }
            >
              <SelectTrigger className={filterControlClassName}>
                <SelectValue placeholder="Любой" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="any">Любой</SelectItem>
                <SelectItem value="high">🔴 Высокий (≥80)</SelectItem>
                <SelectItem value="medium">🟡 Средний (60–79)</SelectItem>
                <SelectItem value="low">🟢 Низкий (&lt;60)</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {/* Min score */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">Минимальный балл</Label>
            <Input
              className={filterControlClassName}
              type="number"
              min="0"
              max="100"
              placeholder="0–100"
              value={minScore}
              onChange={(e) =>
                update({ minScore: e.target.value || undefined })
              }
            />
          </div>

          {/* Date from */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">Обновлено с</Label>
            <DatePicker
              className={filterControlClassName}
              value={fromDate}
              onChange={(value) => update({ fromDate: value || undefined })}
            />
          </div>

          {/* Date to */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">Обновлено по</Label>
            <DatePicker
              className={filterControlClassName}
              value={toDate}
              onChange={(value) => update({ toDate: value || undefined })}
            />
          </div>

          {/* Customer BIN */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">БИН заказчика</Label>
            <Input
              className={filterControlClassName}
              placeholder="Введите БИН"
              maxLength={12}
              value={customerBin}
              onChange={(e) =>
                update({ customerBin: e.target.value || undefined })
              }
            />
          </div>

          {/* Supplier BIN */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">БИН поставщика</Label>
            <Input
              className={filterControlClassName}
              placeholder="Введите БИН"
              maxLength={12}
              value={supplierBin}
              onChange={(e) =>
                update({ supplierBin: e.target.value || undefined })
              }
            />
          </div>

          {/* Contract status */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">Статус договора</Label>
            <Select
              value={contractStatus || "all"}
              onValueChange={(v) =>
                update({ contractStatus: v === "all" ? undefined : v })
              }
            >
              <SelectTrigger className={filterControlClassName}>
                <SelectValue placeholder="Все статусы" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Все статусы</SelectItem>
                {CONTRACT_STATUS_OPTIONS.map((o) => (
                  <SelectItem key={o.value} value={o.value}>
                    {o.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* Trade method */}
          {methodsData?.faktTradeMethods &&
            methodsData.faktTradeMethods.length > 0 && (
              <div className="flex min-w-0 flex-col gap-1">
                <Label className="text-xs">Тип закупки</Label>
                <Select
                  value={faktTradeMethod ?? "all"}
                  onValueChange={(v) =>
                    update({ faktTradeMethod: v === "all" ? undefined : v })
                  }
                >
                  <SelectTrigger className={filterControlClassName}>
                    <SelectValue placeholder="Все типы" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">Все типы</SelectItem>
                    {methodsData.faktTradeMethods.map((m) => (
                      <SelectItem key={m} value={m}>
                        {m}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}

          {/* Page size */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">Записей на странице</Label>
            <Select
              value={String(pageSize)}
              onValueChange={(v) => update({ pageSize: Number(v) })}
            >
              <SelectTrigger className={filterControlClassName}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="25">25</SelectItem>
                <SelectItem value="50">50</SelectItem>
                <SelectItem value="100">100</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        {/* Presets + actions */}
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <span className="text-xs text-muted-foreground">Быстро:</span>
          <Button
            variant={highPresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("high")}
          >
            Высокий риск
          </Button>
          <Button
            variant={score80PresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("score80")}
          >
            Балл ≥ 80
          </Button>
          <Button
            variant={new24PresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("new24")}
          >
            За последние 24ч
          </Button>

          <div className="ml-auto flex items-center gap-2">
            {hasActiveFilters && (
              <Button variant="ghost" size="sm" onClick={clearFilters}>
                Сбросить
              </Button>
            )}
            <Button
              variant="outline"
              size="icon"
              title={copied ? "Скопировано" : "Копировать ссылку с фильтрами"}
              onClick={copyLink}
            >
              {copied ? (
                <Check className="h-4 w-4 text-green-600" />
              ) : (
                <Link2 className="h-4 w-4" />
              )}
            </Button>
            {!isViewer && (
              <Button
                size="sm"
                variant="outline"
                disabled={exportMutation.isPending}
                onClick={() =>
                  exportMutation.mutate({
                    indicator: Indicator.SUSPICIOUS_CONTRACTS,
                    author: user?.username ?? "",
                  })
                }
              >
                {exportMutation.isPending ? (
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                ) : (
                  <Download className="mr-2 h-4 w-4" />
                )}
                Запросить выгрузку
              </Button>
            )}
          </div>
        </div>
      </div>

      {/* Table */}
      <Card className="min-w-0 overflow-hidden">
        <CardContent className="min-w-0 p-0">
          {isLoading ? (
            <div className="space-y-2 p-4">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : !displayedItems.length ? (
            <div className="py-16 text-center text-sm text-muted-foreground">
              По текущим фильтрам договоров не найдено
            </div>
          ) : (
            <div className="max-w-full min-w-0 overflow-x-auto">
              <Table className="min-w-[1180px]">
                <TableHeader>
                  <TableRow>
                    <TableHead className="min-w-[180px]">
                      Номер договора
                    </TableHead>
                    <TableHead className="min-w-[200px]">Заказчик</TableHead>
                    <TableHead className="min-w-[200px]">Поставщик</TableHead>
                    <TableHead className="min-w-[140px]">
                      <button
                        className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
                        onClick={() => toggleSort("contractSum")}
                      >
                        Сумма{" "}
                        <span className="text-muted-foreground">
                          {sortIcon("contractSum")}
                        </span>
                      </button>
                    </TableHead>
                    <TableHead className="min-w-[120px]">
                      <button
                        className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
                        onClick={() => toggleSort("score")}
                      >
                        Балл{" "}
                        <span className="text-muted-foreground">
                          {sortIcon("score")}
                        </span>
                      </button>
                    </TableHead>
                    <TableHead className="min-w-[130px]">Статус</TableHead>
                    {!isViewer && <TableHead className="w-14" />}
                    <TableHead className="min-w-[220px]">
                      Основные риски
                    </TableHead>
                    <TableHead className="min-w-[120px]">
                      <button
                        className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
                        onClick={() => toggleSort("lastUpdateDate")}
                      >
                        Обновлено{" "}
                        <span className="text-muted-foreground">
                          {sortIcon("lastUpdateDate")}
                        </span>
                      </button>
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {displayedItems.map((contract) => {
                    const isSelected = contract.contractId === selectedId;
                    const activeFactors = getActiveFactors(contract);
                    const topFactor = activeFactors[0];
                    const riskInfo = getRiskInfo(contract.riskLevel);
                    return (
                      <TableRow
                        key={String(contract.contractId)}
                        className={`cursor-pointer ${isSelected ? "bg-muted/50" : ""}`}
                        onClick={() =>
                          setSelectedId(isSelected ? null : contract.contractId)
                        }
                      >
                        {/* Contract number */}
                        <TableCell>
                          <a
                            href={createContractURL(contract.contractId)}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="flex items-center gap-1 font-mono text-xs text-primary underline-offset-4 hover:underline"
                            onClick={(e) => e.stopPropagation()}
                          >
                            <span
                              className="max-w-[160px] truncate"
                              title={
                                contract.contractNumber ||
                                String(contract.contractId)
                              }
                            >
                              {contract.contractNumber ||
                                String(contract.contractId)}
                            </span>
                            <ExternalLink className="h-3 w-3 shrink-0 opacity-60" />
                          </a>
                        </TableCell>

                        {/* Customer */}
                        <TableCell>
                          {contract.customerBin ? (
                            <Link
                              to="/indicators/company-search"
                              search={{ bin: contract.customerBin }}
                              className="block max-w-[200px] truncate text-sm text-primary underline-offset-4 hover:underline"
                              title={
                                contract.customerName || contract.customerBin
                              }
                              onClick={(e) => e.stopPropagation()}
                            >
                              {contract.customerName
                                ? `${contract.customerName} (${contract.customerBin})`
                                : contract.customerBin}
                            </Link>
                          ) : (
                            <span className="text-sm text-muted-foreground">
                              —
                            </span>
                          )}
                        </TableCell>

                        {/* Supplier */}
                        <TableCell>
                          {contract.supplierBin ? (
                            <Link
                              to="/indicators/company-search"
                              search={{ bin: contract.supplierBin }}
                              className="block max-w-[200px] truncate text-sm text-primary underline-offset-4 hover:underline"
                              title={
                                contract.supplierName || contract.supplierBin
                              }
                              onClick={(e) => e.stopPropagation()}
                            >
                              {contract.supplierName
                                ? `${contract.supplierName} (${contract.supplierBin})`
                                : contract.supplierBin}
                            </Link>
                          ) : (
                            <span className="text-sm text-muted-foreground">
                              —
                            </span>
                          )}
                        </TableCell>

                        {/* Sum */}
                        <TableCell className="text-sm font-medium whitespace-nowrap">
                          {contract.contractSum
                            ? formatCurrency(contract.contractSum)
                            : "—"}
                        </TableCell>

                        {/* Score */}
                        <TableCell>
                          <div className="flex items-center gap-1.5">
                            <span
                              className={`rounded px-1.5 py-0.5 text-xs font-semibold ${riskBadgeClass(contract.score)}`}
                            >
                              {contract.score}
                            </span>
                            <span className="hidden text-xs text-muted-foreground md:block">
                              {riskInfo.label}
                            </span>
                          </div>
                        </TableCell>

                        <TableCell>
                          <StatusBadge
                            status={contract.contractVerdict}
                            reason={contract.verdictComment}
                            assignedToName={contract.verdictUpdatedByName}
                          />
                        </TableCell>

                        {!isViewer && (
                          <TableCell className="whitespace-nowrap">
                            <StatusActions
                              currentStatus={contract.contractVerdict}
                              onStatusChange={(status) =>
                                handleStatusChange(contract, status)
                              }
                              disabled={setVerdictMutation.isPending}
                            />
                          </TableCell>
                        )}

                        {/* Top reasons */}
                        <TableCell>
                          {contract.topReasons.length === 0 && !topFactor ? (
                            <span className="text-sm text-muted-foreground">
                              —
                            </span>
                          ) : (
                            <div className="space-y-1.5">
                              {topFactor ? (
                                <div className="flex items-center gap-2 text-xs">
                                  <span className="rounded bg-muted px-1.5 py-0.5 font-medium">
                                    {getFactorLabel(topFactor.factor)}
                                  </span>
                                  <span className="text-muted-foreground">
                                    {formatContribution(topFactor.contribution)}
                                  </span>
                                </div>
                              ) : null}
                              {contract.topReasons.length > 0 ? (
                                <TooltipProvider>
                                  <Tooltip>
                                    <TooltipTrigger asChild>
                                      <div className="flex cursor-default items-center gap-1 text-sm">
                                        <span className="max-w-[180px] truncate">
                                          {contract.topReasons[0]}
                                        </span>
                                        {contract.topReasons.length > 1 ? (
                                          <span className="shrink-0 text-xs text-muted-foreground">
                                            +{contract.topReasons.length - 1}
                                          </span>
                                        ) : null}
                                      </div>
                                    </TooltipTrigger>
                                    <TooltipContent className="max-w-xs">
                                      <ul className="space-y-1">
                                        {contract.topReasons.map((r, i) => (
                                          <li key={i} className="text-xs">
                                            {r}
                                          </li>
                                        ))}
                                      </ul>
                                    </TooltipContent>
                                  </Tooltip>
                                </TooltipProvider>
                              ) : null}
                            </div>
                          )}
                        </TableCell>

                        {/* Updated */}
                        <TableCell className="text-xs whitespace-nowrap text-muted-foreground">
                          {formatRelativeTime(
                            timestampToDate(contract.lastUpdateDate),
                          )}
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Pagination */}
      <div className="flex items-center justify-between">
        <p className="text-xs text-muted-foreground">
          {total.toLocaleString("ru-RU")} записей · показано{" "}
          {displayedItems.length} · страница {page} из {totalPages}
        </p>
        <div className="flex gap-1">
          <Button
            variant="outline"
            size="sm"
            onClick={() => update({ page: Math.max(1, page - 1) }, false)}
            disabled={page <= 1}
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() =>
              update({ page: Math.min(totalPages, page + 1) }, false)
            }
            disabled={page >= totalPages}
          >
            <ChevronRight className="h-4 w-4" />
          </Button>
        </div>
      </div>

      {/* Detail drawer */}
      <Sheet
        open={!!selectedId}
        onOpenChange={(open) => !open && setSelectedId(null)}
      >
        <SheetContent className="w-full overflow-y-auto sm:max-w-lg">
          <SheetHeader>
            <SheetTitle>Детали договора</SheetTitle>
          </SheetHeader>
          {selectedContract && (
            <div className="mt-4 space-y-5">
              <ScoreExplanation contract={selectedContract} />

              {/* Basic info */}
              <div className="grid grid-cols-2 gap-3">
                <InfoItem
                  label="Номер договора"
                  value={
                    <a
                      href={createContractURL(selectedContract.contractId)}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="flex items-center gap-1 font-mono text-xs text-primary underline-offset-4 hover:underline"
                    >
                      {selectedContract.contractNumber ||
                        String(selectedContract.contractId)}
                      <ExternalLink className="h-3 w-3" />
                    </a>
                  }
                />
                <InfoItem
                  label="Балл риска"
                  value={
                    <span
                      className={`rounded px-1.5 py-0.5 text-xs font-semibold ${riskBadgeClass(selectedContract.score)}`}
                    >
                      {selectedContract.score} —{" "}
                      {
                        (
                          RISK_LEVELS[selectedContract.riskLevel] ??
                          RISK_LEVELS[
                            selectedContract.riskLevel?.toLowerCase()
                          ] ?? { label: selectedContract.riskLevel }
                        ).label
                      }
                    </span>
                  }
                />
                <InfoItem
                  label="Заказчик"
                  value={
                    selectedContract.customerBin ? (
                      <Link
                        to="/indicators/company-search"
                        search={{ bin: selectedContract.customerBin }}
                        className="text-sm text-primary underline-offset-4 hover:underline"
                      >
                        {selectedContract.customerName
                          ? `${selectedContract.customerName} (${selectedContract.customerBin})`
                          : selectedContract.customerBin}
                      </Link>
                    ) : (
                      "—"
                    )
                  }
                />
                <InfoItem
                  label="Поставщик"
                  value={
                    selectedContract.supplierBin ? (
                      <Link
                        to="/indicators/company-search"
                        search={{ bin: selectedContract.supplierBin }}
                        className="text-sm text-primary underline-offset-4 hover:underline"
                      >
                        {selectedContract.supplierName
                          ? `${selectedContract.supplierName} (${selectedContract.supplierBin})`
                          : selectedContract.supplierBin}
                      </Link>
                    ) : (
                      "—"
                    )
                  }
                />
                <InfoItem
                  label="Сумма договора"
                  value={
                    selectedContract.contractSum
                      ? formatCurrency(selectedContract.contractSum)
                      : "—"
                  }
                />
                <InfoItem
                  label="Обновлено"
                  value={formatRelativeTime(
                    timestampToDate(selectedContract.lastUpdateDate),
                  )}
                />
              </div>

              {selectedContract.participants.length > 0 && (
                <div className="rounded-lg border bg-card px-4 py-3">
                  <div className="mb-2 flex items-center gap-2 text-sm font-medium">
                    <Users className="h-4 w-4 text-muted-foreground" />
                    Участники закупки
                  </div>
                  <div className="space-y-2">
                    {selectedContract.participants.map((participant) => (
                      <div
                        key={`${participant.supplierBin}-${String(
                          participant.supplierPid,
                        )}`}
                        className="flex min-w-0 items-center justify-between gap-3 rounded-md bg-muted/50 px-3 py-2"
                      >
                        <div className="min-w-0">
                          <p className="truncate text-sm font-medium">
                            {participant.supplierName ||
                              participant.supplierBin}
                          </p>
                          <p className="text-xs text-muted-foreground">
                            {participant.supplierBin}
                          </p>
                        </div>
                        <Link
                          to="/indicators/company-search"
                          search={{ bin: participant.supplierBin }}
                          className="shrink-0 text-xs text-primary underline-offset-4 hover:underline"
                        >
                          Проверить
                        </Link>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              <div className="rounded-lg border bg-card px-4 py-3">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="space-y-2">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm text-muted-foreground">
                        Статус
                      </span>
                      <StatusBadge
                        status={selectedContract.contractVerdict}
                        reason={selectedContract.verdictComment}
                        assignedToName={selectedContract.verdictUpdatedByName}
                      />
                    </div>
                    {selectedContract.verdictUpdatedAt ? (
                      <p className="text-xs text-muted-foreground">
                        Последнее изменение:{" "}
                        {selectedContract.verdictUpdatedByName || "аналитик"} ·{" "}
                        {formatTimestamp(selectedContract.verdictUpdatedAt)}
                      </p>
                    ) : (
                      <p className="text-xs text-muted-foreground">
                        Статус ещё не изменялся.
                      </p>
                    )}
                    {selectedContract.verdictComment ? (
                      <p className="text-sm text-muted-foreground">
                        {selectedContract.verdictComment}
                      </p>
                    ) : null}
                  </div>
                  {!isViewer && (
                    <StatusActions
                      currentStatus={selectedContract.contractVerdict}
                      onStatusChange={(status) =>
                        handleStatusChange(selectedContract, status)
                      }
                      disabled={setVerdictMutation.isPending}
                    />
                  )}
                </div>
              </div>

              {/* Factor breakdowns */}
              {selectedContract.factorBreakdowns.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">
                    Разбивка факторов риска
                  </h4>
                  <div className="space-y-2">
                    {[...selectedContract.factorBreakdowns]
                      .sort((a, b) => b.contribution - a.contribution)
                      .map((f, i) => {
                        const currentFeedback =
                          selectedContract.indicatorFeedback.find(
                            (item) => item.indicatorId === f.factor,
                          );

                        return (
                          <div
                            key={i}
                            className="space-y-1 rounded-lg border px-3 py-2"
                          >
                            <div className="flex items-start justify-between gap-2">
                              <div className="space-y-1">
                                <span className="text-sm font-medium">
                                  {FACTOR_LABELS[f.factor] ?? f.factor}
                                </span>
                                <div className="flex flex-wrap gap-1">
                                  <span className="rounded bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
                                    Точность {formatPrecision(f.precision)}
                                  </span>
                                  {currentFeedback ? (
                                    <span className="rounded bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
                                      {
                                        INDICATOR_VERDICT_LABELS[
                                          currentFeedback.verdict
                                        ]
                                      }
                                    </span>
                                  ) : null}
                                </div>
                              </div>
                              <span className="shrink-0 text-xs text-muted-foreground">
                                вклад: {formatContribution(f.contribution)}
                              </span>
                            </div>
                            <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                              <div
                                className="h-full rounded-full bg-primary"
                                style={{
                                  width: `${Math.min(100, Math.max(4, f.contribution))}%`,
                                }}
                              />
                            </div>
                            <div className="flex items-center gap-3 text-xs text-muted-foreground">
                              <span>Значение: {f.value}</span>
                              <span>Вес: {(f.weight * 100).toFixed(0)}%</span>
                            </div>
                          </div>
                        );
                      })}
                  </div>
                </div>
              )}

              {/* All top reasons */}
              {selectedContract.topReasons.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">Основные риски</h4>
                  <ul className="space-y-1">
                    {selectedContract.topReasons.map((r, i) => (
                      <li
                        key={i}
                        className="flex items-start gap-2 text-sm text-muted-foreground"
                      >
                        <span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-amber-500" />
                        {r}
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {selectedContract.verdictHistory.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">История статусов</h4>
                  <div className="space-y-2">
                    {selectedContract.verdictHistory.map((entry, index) => (
                      <div
                        key={`${String(entry.createdBy)}-${index}`}
                        className="rounded-lg border px-3 py-2"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <StatusBadge status={entry.verdict} />
                            <span className="text-xs text-muted-foreground">
                              {entry.createdByName || "аналитик"}
                            </span>
                          </div>
                          <span className="text-xs text-muted-foreground">
                            {formatTimestamp(entry.createdAt)}
                          </span>
                        </div>
                        {entry.comment ? (
                          <p className="mt-2 text-sm text-muted-foreground">
                            {entry.comment}
                          </p>
                        ) : null}
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* Score history */}
              {historyData?.items && historyData.items.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">История оценки</h4>
                  <div className="space-y-1.5">
                    {groupScoreHistory(historyData.items).map((group, i) => {
                      const riskInfo = RISK_LEVELS[group.riskLevel] ??
                        RISK_LEVELS[group.riskLevel?.toLowerCase()] ?? {
                          label: group.riskLevel,
                          class: "bg-muted text-muted-foreground",
                        };
                      return (
                        <div
                          key={i}
                          className="flex items-center justify-between rounded-lg border px-3 py-2"
                        >
                          <span className="font-mono text-sm font-semibold">
                            {group.score}
                          </span>
                          <span
                            className={`rounded px-1.5 py-0.5 text-xs font-medium ${riskInfo.class}`}
                          >
                            {riskInfo.label}
                          </span>
                          <span className="text-xs text-muted-foreground">
                            {group.from === group.to
                              ? group.from
                              : `${group.to} — ${group.from}`}
                          </span>
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          )}
        </SheetContent>
      </Sheet>

      <Dialog
        open={!!verdictDialog}
        onOpenChange={(open) => {
          if (!open) {
            setVerdictDialog(null);
            setVerdictComment("");
            setIndicatorSelection({});
          }
        }}
      >
        <DialogContent className="max-w-xl">
          <DialogHeader>
            <DialogTitle>
              {verdictDialog?.verdict === ContractVerdict.DONE
                ? "Отметить как решено"
                : "Отметить как отклонено"}
            </DialogTitle>
            <DialogDescription>
              {verdictDialog?.contract.contractNumber ||
                (verdictDialog
                  ? String(verdictDialog.contract.contractId)
                  : "")}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4">
            <div className="space-y-2">
              <Label>Какие индикаторы реально сыграли роль?</Label>
              {verdictFactors.length === 0 ? (
                <div className="rounded-lg border border-dashed px-3 py-4 text-sm text-muted-foreground">
                  Для этого договора пока нет активных факторов риска.
                </div>
              ) : (
                <div className="space-y-2 rounded-lg border px-3 py-3">
                  {verdictFactors.map((factor) => (
                    <label
                      key={factor.factor}
                      className="flex items-start gap-3 rounded-md px-2 py-1.5 hover:bg-muted/50"
                    >
                      <Checkbox
                        checked={indicatorSelection[factor.factor] ?? false}
                        onCheckedChange={(checked) =>
                          setIndicatorSelection((prev) => ({
                            ...prev,
                            [factor.factor]: checked === true,
                          }))
                        }
                      />
                      <div className="space-y-1">
                        <div className="text-sm font-medium">
                          {FACTOR_LABELS[factor.factor] ?? factor.factor}
                        </div>
                        <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
                          <span>Вклад +{factor.contribution.toFixed(1)}</span>
                          <span>
                            Точность {formatPrecision(factor.precision)}
                          </span>
                        </div>
                      </div>
                    </label>
                  ))}
                </div>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="verdict-comment">Комментарий</Label>
              <Textarea
                id="verdict-comment"
                value={verdictComment}
                onChange={(event) => setVerdictComment(event.target.value)}
                placeholder="Коротко зафиксируйте изменение статуса"
                rows={4}
              />
            </div>
          </div>

          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => {
                setVerdictDialog(null);
                setVerdictComment("");
                setIndicatorSelection({});
              }}
            >
              Отмена
            </Button>
            <Button
              onClick={() => void submitVerdict()}
              disabled={setVerdictMutation.isPending}
            >
              {setVerdictMutation.isPending
                ? "Сохраняем..."
                : verdictDialog?.verdict === ContractVerdict.DONE
                  ? "Сохранить как Решено"
                  : "Сохранить как Отклонено"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

function groupScoreHistory(
  items: Array<{ score: number; riskLevel: string; calculatedAt?: unknown }>,
) {
  const groups: Array<{
    score: number;
    riskLevel: string;
    from: string;
    to: string;
  }> = [];

  for (const item of items) {
    const dateStr = formatTimestamp(
      item.calculatedAt as Parameters<typeof formatTimestamp>[0],
    );
    const last = groups[groups.length - 1];
    if (
      last &&
      last.score === item.score &&
      last.riskLevel === item.riskLevel
    ) {
      last.to = dateStr;
    } else {
      groups.push({
        score: item.score,
        riskLevel: item.riskLevel,
        from: dateStr,
        to: dateStr,
      });
    }
  }

  return groups;
}

function QueueStat({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: number;
}) {
  return (
    <div className="flex items-center gap-3 rounded-md border bg-background/70 px-3 py-2">
      <div className="text-muted-foreground">{icon}</div>
      <div>
        <p className="text-sm font-semibold">{value}</p>
        <p className="text-xs text-muted-foreground">{label}</p>
      </div>
    </div>
  );
}

function ScoreExplanation({ contract }: { contract: SuspiciousContract }) {
  const riskInfo = getRiskInfo(contract.riskLevel);
  const activeFactors = getActiveFactors(contract);
  const topFactors = activeFactors.slice(0, 3);
  const confirmedFactors = contract.indicatorFeedback.filter(
    (item) => item.verdict === IndicatorVerdict.CONFIRMED,
  ).length;

  return (
    <div className="rounded-lg border bg-card px-4 py-3">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="text-sm font-medium">Оценка риска</p>
          <p className="text-xs text-muted-foreground">
            {topFactors.length
              ? "Вклад рассчитан по активным факторам договора"
              : "API не вернул активные факторы для договора"}
          </p>
        </div>
        <span
          className={`rounded px-2 py-1 text-sm font-semibold ${riskInfo.class}`}
        >
          {contract.score} · {riskInfo.label}
        </span>
      </div>

      <div className="mt-3 h-2 overflow-hidden rounded-full bg-muted">
        <div
          className="h-full rounded-full bg-primary"
          style={{ width: `${Math.min(100, Math.max(0, contract.score))}%` }}
        />
      </div>

      <div className="mt-3 grid gap-2 sm:grid-cols-3">
        <ScoreMetric label="Активных факторов" value={activeFactors.length} />
        <ScoreMetric label="Подтверждено" value={confirmedFactors} />
        <ScoreMetric label="Участников" value={contract.participants.length} />
      </div>

      {topFactors.length > 0 && (
        <div className="mt-3 space-y-2">
          {topFactors.map((factor) => (
            <div key={factor.factor} className="space-y-1.5">
              <div className="flex items-center justify-between gap-3 text-xs">
                <span className="font-medium">
                  {getFactorLabel(factor.factor)}
                </span>
                <span className="text-muted-foreground">
                  {formatContribution(factor.contribution)} · точность{" "}
                  {formatPrecision(factor.precision)}
                </span>
              </div>
              <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                <div
                  className="h-full rounded-full bg-primary"
                  style={{
                    width: `${Math.min(100, Math.max(4, factor.contribution))}%`,
                  }}
                />
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function ScoreMetric({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-md bg-muted/50 px-3 py-2">
      <p className="text-sm font-semibold">{value}</p>
      <p className="text-xs text-muted-foreground">{label}</p>
    </div>
  );
}

function InfoItem({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="space-y-1">
      <p className="text-xs text-muted-foreground">{label}</p>
      <div className="text-sm font-medium">{value ?? "—"}</div>
    </div>
  );
}

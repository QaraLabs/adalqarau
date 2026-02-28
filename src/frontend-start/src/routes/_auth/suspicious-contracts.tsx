import { createFileRoute, Link } from "@tanstack/react-router";
import {
  AlertCircle,
  AlertTriangle,
  Check,
  ChevronLeft,
  ChevronRight,
  Clock,
  Download,
  ExternalLink,
  Link2,
  Loader2,
  ShieldAlert,
  TrendingUp,
} from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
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
import {
  useSuspiciousContracts,
  useSuspiciousContractHistory,
} from "@/shared/api/suspicious-contracts";
import { useCreateUnload } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/suspicious-contracts")({
  component: SuspiciousContractsPage,
});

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

function riskBadgeClass(score: number) {
  if (score >= 80)
    return "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400";
  if (score >= 60)
    return "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400";
  return "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400";
}

const goszakupContractUrl = (id: bigint | string) =>
  `https://goszakup.gov.kz/ru/contract/info/${String(id)}`;

function SuspiciousContractsPage() {
  const { user, isViewer } = useAuth();

  // Filters
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(50);
  const [regionId, setRegionId] = useState<number | undefined>();
  const [riskLevel, setRiskLevel] = useState<string | undefined>();
  const [minScore, setMinScore] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [customerBin, setCustomerBin] = useState("");
  const [supplierBin, setSupplierBin] = useState("");
  const [sortBy, setSortBy] = useState("score");
  const [sortOrder, setSortOrder] = useState<"asc" | "desc">("desc");

  // UI state
  const [selectedId, setSelectedId] = useState<bigint | null>(null);
  const [copied, setCopied] = useState(false);

  // User region access
  const userRegions = user?.regions as number[] | undefined;
  const hasAllRegions = !userRegions?.length || userRegions.includes(0);
  const accessibleRegions: number[] = hasAllRegions
    ? ALL_REGIONS
    : (userRegions ?? []).filter((r) => r !== 0);

  const resetPage = () => setPage(1);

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
  });

  const { data: historyData } = useSuspiciousContractHistory(selectedId);
  const exportMutation = useCreateUnload();

  const items = data?.items ?? [];
  const meta = data?.meta;
  const total = meta ? Number(meta.total) : 0;
  const totalPages = meta ? Math.max(1, Math.ceil(total / pageSize)) : 1;
  const isStale = meta?.stale ?? false;
  const dataFreshness = meta?.dataFreshness
    ? timestampToDate(meta.dataFreshness)
    : null;

  // Summary stats (from current page)
  const highRiskCount = items.filter((c) => c.score >= 80).length;
  const mediumRiskCount = items.filter(
    (c) => c.score >= 60 && c.score < 80,
  ).length;
  const avgScore = items.length
    ? Math.round(items.reduce((s, c) => s + c.score, 0) / items.length)
    : null;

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
    !!supplierBin;

  function applyPreset(type: "high" | "score80" | "new24") {
    resetPage();
    if (type === "high") setRiskLevel(highPresetActive ? undefined : "high");
    else if (type === "score80") setMinScore(score80PresetActive ? "" : "80");
    else setFromDate(new24PresetActive ? "" : yesterdayStr);
  }

  function clearFilters() {
    setPage(1);
    setPageSize(50);
    setRegionId(undefined);
    setRiskLevel(undefined);
    setMinScore("");
    setFromDate("");
    setToDate("");
    setCustomerBin("");
    setSupplierBin("");
    setSortBy("score");
    setSortOrder("desc");
  }

  function toggleSort(field: string) {
    resetPage();
    if (sortBy === field) setSortOrder(sortOrder === "desc" ? "asc" : "desc");
    else {
      setSortBy(field);
      setSortOrder("desc");
    }
  }

  async function copyLink() {
    const params = new URLSearchParams();
    if (regionId) params.set("regionId", String(regionId));
    if (riskLevel) params.set("riskLevel", riskLevel);
    if (minScore) params.set("minScore", minScore);
    if (fromDate) params.set("fromDate", fromDate);
    if (toDate) params.set("toDate", toDate);
    if (customerBin) params.set("customerBin", customerBin);
    if (supplierBin) params.set("supplierBin", supplierBin);
    const url = `${window.location.origin}${window.location.pathname}?${params.toString()}`;
    await navigator.clipboard.writeText(url);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  const selectedContract = items.find((c) => c.contractId === selectedId);

  const sortIcon = (field: string) => {
    if (sortBy !== field) return "↕";
    return sortOrder === "desc" ? "↓" : "↑";
  };

  return (
    <div className="space-y-4 p-6">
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
      {isStale ? (
        <div className="flex items-center gap-2 rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-700 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-400">
          <AlertTriangle className="h-4 w-4 shrink-0" />
          <span>
            Данные устарели.
            {dataFreshness &&
              ` Последний пересчёт: ${formatRelativeTime(dataFreshness)}.`}{" "}
            Следующий пересчёт — автоматически.
          </span>
        </div>
      ) : dataFreshness ? (
        <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
          <Clock className="h-3 w-3" />
          <span>Данные пересчитаны {formatRelativeTime(dataFreshness)}</span>
        </div>
      ) : null}

      {/* Summary stats */}
      {items.length > 0 && (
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
      <div className="rounded-lg border bg-card/50 p-4">
        <p className="mb-3 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Фильтры
        </p>
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {/* Region */}
          {accessibleRegions.length > 1 && (
            <div className="flex flex-col gap-1">
              <Label className="text-xs">Регион</Label>
              <Select
                value={regionId ? String(regionId) : "all"}
                onValueChange={(v) => {
                  setRegionId(v === "all" ? undefined : Number(v));
                  resetPage();
                }}
              >
                <SelectTrigger className="h-9 text-sm">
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
          <div className="flex flex-col gap-1">
            <Label className="text-xs">Уровень риска</Label>
            <Select
              value={riskLevel ?? "any"}
              onValueChange={(v) => {
                setRiskLevel(v === "any" ? undefined : v);
                resetPage();
              }}
            >
              <SelectTrigger className="h-9 text-sm">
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
          <div className="flex flex-col gap-1">
            <Label className="text-xs">Минимальный балл</Label>
            <Input
              className="h-9 text-sm"
              type="number"
              min="0"
              max="100"
              placeholder="0–100"
              value={minScore}
              onChange={(e) => {
                setMinScore(e.target.value);
                resetPage();
              }}
            />
          </div>

          {/* Date from */}
          <div className="flex flex-col gap-1">
            <Label className="text-xs">Обновлено с</Label>
            <Input
              className="h-9 text-sm"
              type="date"
              value={fromDate}
              onChange={(e) => {
                setFromDate(e.target.value);
                resetPage();
              }}
            />
          </div>

          {/* Date to */}
          <div className="flex flex-col gap-1">
            <Label className="text-xs">Обновлено по</Label>
            <Input
              className="h-9 text-sm"
              type="date"
              value={toDate}
              onChange={(e) => {
                setToDate(e.target.value);
                resetPage();
              }}
            />
          </div>

          {/* Customer BIN */}
          <div className="flex flex-col gap-1">
            <Label className="text-xs">БИН заказчика</Label>
            <Input
              className="h-9 text-sm"
              placeholder="Введите БИН"
              maxLength={12}
              value={customerBin}
              onChange={(e) => {
                setCustomerBin(e.target.value);
                resetPage();
              }}
            />
          </div>

          {/* Supplier BIN */}
          <div className="flex flex-col gap-1">
            <Label className="text-xs">БИН поставщика</Label>
            <Input
              className="h-9 text-sm"
              placeholder="Введите БИН"
              maxLength={12}
              value={supplierBin}
              onChange={(e) => {
                setSupplierBin(e.target.value);
                resetPage();
              }}
            />
          </div>

          {/* Page size */}
          <div className="flex flex-col gap-1">
            <Label className="text-xs">Записей на странице</Label>
            <Select
              value={String(pageSize)}
              onValueChange={(v) => {
                setPageSize(Number(v));
                resetPage();
              }}
            >
              <SelectTrigger className="h-9 text-sm">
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
                    priority: 3,
                    indicator: 10,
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
      <Card>
        <CardContent className="p-0">
          {isLoading ? (
            <div className="space-y-2 p-4">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : !items.length ? (
            <div className="py-16 text-center text-sm text-muted-foreground">
              По текущим фильтрам договоров не найдено
            </div>
          ) : (
            <div className="overflow-x-auto">
              <Table>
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
                  {items.map((contract) => {
                    const isSelected = contract.contractId === selectedId;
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
                            href={goszakupContractUrl(contract.contractId)}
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
                              search={{ bin: contract.customerBin } as any}
                              className="block max-w-[200px] truncate text-sm text-primary underline-offset-4 hover:underline"
                              title={contract.customerBin}
                              onClick={(e) => e.stopPropagation()}
                            >
                              {contract.customerBin}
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
                              search={{ bin: contract.supplierBin } as any}
                              className="block max-w-[200px] truncate text-sm text-primary underline-offset-4 hover:underline"
                              title={contract.supplierBin}
                              onClick={(e) => e.stopPropagation()}
                            >
                              {contract.supplierBin}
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
                              {
                                (
                                  RISK_LEVELS[contract.riskLevel] ??
                                  RISK_LEVELS[contract.riskLevel?.toLowerCase()]
                                ).label
                              }
                            </span>
                          </div>
                        </TableCell>

                        {/* Top reasons */}
                        <TableCell>
                          {contract.topReasons.length === 0 ? (
                            <span className="text-sm text-muted-foreground">
                              —
                            </span>
                          ) : contract.topReasons.length === 1 ? (
                            <span
                              className="block max-w-[220px] truncate text-sm"
                              title={contract.topReasons[0]}
                            >
                              {contract.topReasons[0]}
                            </span>
                          ) : (
                            <TooltipProvider>
                              <Tooltip>
                                <TooltipTrigger asChild>
                                  <div className="flex cursor-default items-center gap-1 text-sm">
                                    <span className="max-w-[180px] truncate">
                                      {contract.topReasons[0]}
                                    </span>
                                    <span className="shrink-0 text-xs text-muted-foreground">
                                      +{contract.topReasons.length - 1}
                                    </span>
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
          {total.toLocaleString("ru-RU")} записей · страница {page} из{" "}
          {totalPages}
        </p>
        <div className="flex gap-1">
          <Button
            variant="outline"
            size="sm"
            onClick={() => setPage((p) => Math.max(1, p - 1))}
            disabled={page <= 1}
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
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
              {/* Basic info */}
              <div className="grid grid-cols-2 gap-3">
                <InfoItem
                  label="Номер договора"
                  value={
                    <a
                      href={goszakupContractUrl(selectedContract.contractId)}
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
                  label="Заказчик (БИН)"
                  value={
                    selectedContract.customerBin ? (
                      <Link
                        to="/indicators/company-search"
                        search={{ bin: selectedContract.customerBin } as any}
                        className="text-sm text-primary underline-offset-4 hover:underline"
                      >
                        {selectedContract.customerBin}
                      </Link>
                    ) : (
                      "—"
                    )
                  }
                />
                <InfoItem
                  label="Поставщик (БИН)"
                  value={
                    selectedContract.supplierBin ? (
                      <Link
                        to="/indicators/company-search"
                        search={{ bin: selectedContract.supplierBin } as any}
                        className="text-sm text-primary underline-offset-4 hover:underline"
                      >
                        {selectedContract.supplierBin}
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

              {/* Factor breakdowns */}
              {selectedContract.factorBreakdowns.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">
                    Разбивка факторов риска
                  </h4>
                  <div className="space-y-2">
                    {selectedContract.factorBreakdowns
                      .sort((a, b) => b.contribution - a.contribution)
                      .map((f, i) => (
                        <div
                          key={i}
                          className="space-y-1 rounded-lg border px-3 py-2"
                        >
                          <div className="flex items-start justify-between gap-2">
                            <span className="text-sm font-medium">
                              {f.factor}
                            </span>
                            <span className="shrink-0 text-xs text-muted-foreground">
                              вклад: +{f.contribution.toFixed(1)}
                            </span>
                          </div>
                          <div className="flex items-center gap-3 text-xs text-muted-foreground">
                            <span>Значение: {f.value}</span>
                            <span>Вес: {(f.weight * 100).toFixed(0)}%</span>
                          </div>
                        </div>
                      ))}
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

              {/* Score history */}
              {historyData?.items && historyData.items.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">История оценки</h4>
                  <div className="space-y-1.5">
                    {historyData.items.map((h, i) => (
                      <div
                        key={i}
                        className="flex items-center justify-between rounded-lg border px-3 py-2"
                      >
                        <span className="font-mono text-sm font-semibold">
                          {h.score}
                        </span>
                        <span
                          className={`rounded px-1.5 py-0.5 text-xs font-medium ${(RISK_LEVELS[h.riskLevel] ?? RISK_LEVELS[h.riskLevel?.toLowerCase()] ?? { class: "bg-muted text-muted-foreground" }).class}`}
                        >
                          {
                            (
                              RISK_LEVELS[h.riskLevel] ??
                              RISK_LEVELS[h.riskLevel?.toLowerCase()] ?? {
                                label: h.riskLevel,
                              }
                            ).label
                          }
                        </span>
                        <span className="text-xs text-muted-foreground">
                          {formatTimestamp(h.calculatedAt)}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </SheetContent>
      </Sheet>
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

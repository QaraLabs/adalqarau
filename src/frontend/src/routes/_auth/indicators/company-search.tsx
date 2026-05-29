import { Link, createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import {
  AlertTriangle,
  ArrowDownUp,
  Building2,
  Check,
  ChevronRight,
  CircleDollarSign,
  Copy,
  ExternalLink,
  Eye,
  FileText,
  FileWarning,
  Scissors,
  ShieldAlert,
  Sparkles,
  TrendingDown,
  UserCheck,
  Users,
  X,
} from "lucide-react";
import { Fragment, useEffect, useMemo, useRef, useState } from "react";
import { z } from "zod";
import { RiskScore } from "@/components/risk-score";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useAuth } from "@/lib/auth-context";
import { INDICATOR_LABELS, SORT_INDICATOR_LABELS } from "@/lib/bindings";
import {
  formatCurrency,
  formatDate,
  formatPercent,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import { useLocale } from "@/lib/i18n";
import { localizedFullName, localizedName } from "@/lib/localized-domain";
import { cn } from "@/lib/utils";
import {
  CompanySearchSort,
  CompanyRole,
  RiskLevel,
  useCompanyIndicators,
  useCompanyIndicatorsSummary,
  useGenerateCompanyReport,
  useSearchCompanies,
} from "@/shared/api/company-indicators";
import type {
  CompanyRiskSummary,
  IndicatorDetails,
  IndicatorSummaryStat,
} from "@/shared/api/company-indicators";
import { SortIndicator } from "@/shared/api/proto";
import { useSuspiciousContracts } from "@/shared/api/suspicious-contracts";
import type { SuspiciousContract } from "@/shared/api/suspicious-contracts";

export const Route = createFileRoute("/_auth/indicators/company-search")({
  validateSearch: zodValidator(
    z.object({
      bin: z.coerce.string().optional(),
      tab: z.coerce.string().optional(),
      query: z.coerce.string().optional(),
    }),
  ),
  component: CompanySearchPage,
});

// ── Indicator config ──

const INDICATOR_CONFIG = [
  {
    key: "contractSumIncrease" as const,
    sortIndicator: SortIndicator.CONTRACT_SUM_INCREASE,
    label: INDICATOR_LABELS.contract_sum_increase,
    icon: ArrowDownUp,
    color: "text-blue-500",
    bgColor: "bg-blue-500/10",
    ringColor: "ring-blue-500",
  },
  {
    key: "partnershipIntensity" as const,
    sortIndicator: SortIndicator.PARTNERSHIP_INTENSITY,
    label: INDICATOR_LABELS.partnership_intensity,
    icon: Users,
    color: "text-purple-500",
    bgColor: "bg-purple-500/10",
    ringColor: "ring-purple-500",
  },
  {
    key: "acceleratedPayments" as const,
    sortIndicator: SortIndicator.ACCELERATED_PAYMENTS,
    label: INDICATOR_LABELS.accelerated_payments,
    icon: AlertTriangle,
    color: "text-amber-500",
    bgColor: "bg-amber-500/10",
    ringColor: "ring-amber-500",
  },
  {
    key: "superDumping" as const,
    sortIndicator: SortIndicator.SUPER_DUMPING,
    label: INDICATOR_LABELS.super_dumping,
    icon: TrendingDown,
    color: "text-red-500",
    bgColor: "bg-red-500/10",
    ringColor: "ring-red-500",
  },
  {
    key: "minimalDumping" as const,
    sortIndicator: SortIndicator.MINIMAL_DUMPING,
    label: INDICATOR_LABELS.minimal_dumping,
    icon: FileWarning,
    color: "text-orange-500",
    bgColor: "bg-orange-500/10",
    ringColor: "ring-orange-500",
  },
  {
    key: "jointBidders" as const,
    sortIndicator: SortIndicator.JOINT_BIDDERS,
    label: INDICATOR_LABELS.joint_bidders,
    icon: UserCheck,
    color: "text-green-500",
    bgColor: "bg-green-500/10",
    ringColor: "ring-green-500",
  },
  {
    key: "anomalousPrices" as const,
    sortIndicator: SortIndicator.ANOMALOUS_PRICES,
    label: INDICATOR_LABELS.anomalous_prices,
    icon: CircleDollarSign,
    color: "text-pink-500",
    bgColor: "bg-pink-500/10",
    ringColor: "ring-pink-500",
  },
  {
    key: "contractFragmentation" as const,
    sortIndicator: SortIndicator.CONTRACT_FRAGMENTATION,
    label: INDICATOR_LABELS.contract_fragmentation,
    icon: Scissors,
    color: "text-cyan-500",
    bgColor: "bg-cyan-500/10",
    ringColor: "ring-cyan-500",
  },
] as const;

type IndicatorKey = (typeof INDICATOR_CONFIG)[number]["key"];
type CompanySearchTabValue = "search" | "indicators";

const ROLE_LABEL: Record<number, string> = {
  [CompanyRole.CUSTOMER]: "Заказчик",
  [CompanyRole.SUPPLIER]: "Исполнитель",
  [CompanyRole.UNSPECIFIED]: "-",
};

// ─────────────────────────────────────────────────────────
// Page
// ─────────────────────────────────────────────────────────

function CompanySearchPage() {
  const {
    bin: initialBin,
    tab: initialTab,
    query: initialQuery,
  } = Route.useSearch();
  const navigate = useNavigate();

  const activeTab: CompanySearchTabValue =
    initialTab === "search"
      ? "search"
      : initialTab === "indicators" || !!initialBin
        ? "indicators"
        : "search";

  function handleTabChange(nextTab: string) {
    if (nextTab !== "search" && nextTab !== "indicators") return;

    void navigate({
      to: "/indicators/company-search",
      search: {
        bin: initialBin,
        tab: nextTab,
        query: initialQuery,
      },
    });
  }

  function openCompanyIndicators(bin: string) {
    void navigate({
      to: "/indicators/company-search",
      search: {
        bin,
        tab: "indicators",
        query: initialQuery,
      },
    });
  }

  return (
    <div className="space-y-6 pb-6">
      <div className="overflow-hidden rounded-xl border bg-card p-6">
        <div className="flex flex-col gap-5 lg:flex-row lg:items-end lg:justify-between">
          <div className="space-y-4">
            <div className="inline-flex items-center gap-2 rounded-lg border bg-background px-3 py-1 text-xs font-medium text-muted-foreground">
              <Sparkles className="h-3.5 w-3.5" />
              Исследование компаний
            </div>
            <div className="space-y-2">
              <h2 className="text-2xl font-semibold tracking-tight">
                Поиск компаний
              </h2>
              <p className="max-w-2xl text-sm leading-6 text-muted-foreground">
                Профиль компании, её риск-индикаторы, история появлений и
                связанные подозрительные договоры в одном рабочем экране.
              </p>
            </div>
          </div>
        </div>
      </div>

      <Tabs value={activeTab} onValueChange={handleTabChange}>
        <TabsList className="h-auto rounded-lg border bg-card p-1">
          <TabsTrigger value="search">Топ компаний</TabsTrigger>
          <TabsTrigger value="indicators">По компании (БИН)</TabsTrigger>
        </TabsList>
        <TabsContent value="search" className="mt-4">
          <CompanySearchTab
            onOpenIndicators={openCompanyIndicators}
            initialQuery={initialQuery}
          />
        </TabsContent>
        <TabsContent value="indicators" className="mt-4">
          <CompanyIndicatorsTab initialBin={initialBin ?? ""} />
        </TabsContent>
      </Tabs>
    </div>
  );
}

// ─────────────────────────────────────────────────────────
// Tab 1: Company Search (top companies list)
// ─────────────────────────────────────────────────────────

function CompanySearchTab({
  onOpenIndicators,
  initialQuery,
}: {
  onOpenIndicators: (bin: string) => void;
  initialQuery?: string;
}) {
  const { isViewer } = useAuth();
  const { locale } = useLocale();
  const [query, setQuery] = useState(initialQuery ?? "");
  const [page, setPage] = useState(1);
  const [sortBy, setSortBy] = useState<CompanySearchSort>(
    CompanySearchSort.TOTAL_INDICATORS,
  );
  const [enabled, setEnabled] = useState<Set<IndicatorKey>>(
    new Set(INDICATOR_CONFIG.map((c) => c.key)),
  );
  const [expandedRows, setExpandedRows] = useState<Set<number>>(new Set());

  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [debouncedQuery, setDebouncedQuery] = useState(
    initialQuery?.trim() ?? "",
  );

  function handleQueryChange(v: string) {
    setQuery(v);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setDebouncedQuery(v.trim());
      setPage(1);
    }, 500);
  }

  const isQueryValid =
    debouncedQuery.length === 0 || debouncedQuery.length >= 2;
  const hasInput = query.trim().length > 0;

  const excludedIndicators = useMemo(
    () =>
      INDICATOR_CONFIG.filter((c) => !enabled.has(c.key)).map(
        (c) => c.sortIndicator,
      ),
    [enabled],
  );

  const queryEnabled = isQueryValid && enabled.size > 0;

  const { data, isFetching, isPending } = useSearchCompanies(
    queryEnabled
      ? { query: debouncedQuery, page, excludedIndicators, sortBy }
      : { query: "\0", page: 1 },
  );

  const reportMutation = useGenerateCompanyReport();

  function toggleIndicator(key: IndicatorKey) {
    setEnabled((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
    setPage(1);
  }

  function toggleRow(index: number) {
    setExpandedRows((prev) => {
      const next = new Set(prev);
      if (next.has(index)) next.delete(index);
      else next.add(index);
      return next;
    });
  }

  const companies = data?.companies ?? [];
  const pageInfo = data?.page;

  return (
    <div className="space-y-5">
      <Card className="rounded-xl border bg-card/80 shadow-sm">
        <CardHeader className="pb-3">
          <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
            <div className="space-y-1">
              <CardTitle className="flex items-center gap-2 text-base">
                <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <Building2 className="h-4 w-4" />
                </div>
                Топ компаний по индикаторам
              </CardTitle>
              <p className="text-sm leading-6 text-muted-foreground">
                Используйте поиск по БИН или наименованию, а затем сузьте выдачу
                по нужным индикаторам риска.
              </p>
            </div>
            <div className="grid grid-cols-3 gap-2 text-center">
              <div className="rounded-lg border bg-background/70 px-3 py-2">
                <p className="text-sm font-semibold">
                  {companies.length || "—"}
                </p>
                <p className="text-[11px] text-muted-foreground">В выдаче</p>
              </div>
              <div className="rounded-lg border bg-background/70 px-3 py-2">
                <p className="text-sm font-semibold">{enabled.size}</p>
                <p className="text-[11px] text-muted-foreground">Активно</p>
              </div>
              <div className="rounded-lg border bg-background/70 px-3 py-2">
                <p className="text-sm font-semibold">
                  {pageInfo?.totalPages ?? 1}
                </p>
                <p className="text-[11px] text-muted-foreground">Страниц</p>
              </div>
            </div>
          </div>
        </CardHeader>
        <CardContent className="space-y-5">
          <div className="rounded-[1.25rem] border bg-background/60 p-4">
            <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <CardTitle className="text-sm font-medium">
                Фильтр по индикаторам
              </CardTitle>
              <div className="flex gap-2">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setEnabled(new Set(INDICATOR_CONFIG.map((c) => c.key)));
                    setPage(1);
                  }}
                >
                  Выбрать все
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setEnabled(new Set());
                    setPage(1);
                  }}
                >
                  Снять все
                </Button>
              </div>
            </div>
            <div className="grid grid-cols-1 gap-2 xl:grid-cols-2 2xl:grid-cols-4">
              {INDICATOR_CONFIG.map((config) => {
                const isEnabled = enabled.has(config.key);
                return (
                  <TooltipProvider key={config.key}>
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <button
                          className={cn(
                            "flex items-center gap-2 rounded-2xl border px-3 py-3 text-sm transition-all",
                            isEnabled
                              ? `${config.bgColor} border-transparent shadow-sm`
                              : "border-border/70 bg-muted/20 opacity-60 hover:opacity-100",
                          )}
                          onClick={() => toggleIndicator(config.key)}
                        >
                          <div
                            className={`flex h-4 w-4 shrink-0 items-center justify-center rounded-[4px] border transition-colors ${isEnabled ? "border-primary bg-primary text-primary-foreground" : "border-input bg-background"}`}
                          >
                            {isEnabled && <Check className="h-3 w-3" />}
                          </div>
                          <config.icon className={`h-4 w-4 ${config.color}`} />
                          <span className="truncate">{config.label}</span>
                        </button>
                      </TooltipTrigger>
                      <TooltipContent>{config.label}</TooltipContent>
                    </Tooltip>
                  </TooltipProvider>
                );
              })}
            </div>
          </div>

          <div className="space-y-3">
            <div className="flex flex-wrap items-center gap-3">
              <Input
                className="h-11 w-full rounded-2xl border-border/70 bg-background/70 text-sm sm:w-[26rem]"
                placeholder="БИН или наименование компании..."
                value={query}
                onChange={(e) => handleQueryChange(e.target.value)}
                autoComplete="off"
              />
              <Select
                value={String(sortBy)}
                onValueChange={(value) => {
                  setSortBy(Number(value) as CompanySearchSort);
                  setPage(1);
                }}
              >
                <SelectTrigger className="h-11 w-full rounded-2xl border-border/70 bg-background/70 sm:w-[16rem]">
                  <SelectValue placeholder="Сортировка" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem
                    value={String(CompanySearchSort.TOTAL_INDICATORS)}
                  >
                    По числу индикаторов
                  </SelectItem>
                  <SelectItem value={String(CompanySearchSort.RISK_SCORE)}>
                    По индексу риска
                  </SelectItem>
                </SelectContent>
              </Select>
              {isFetching && !isPending && (
                <span className="text-xs text-muted-foreground">
                  Загрузка...
                </span>
              )}
              {hasInput && !isQueryValid && (
                <span className="text-xs text-muted-foreground">
                  Введите минимум 2 символа
                </span>
              )}
            </div>

            {!queryEnabled && enabled.size === 0 ? (
              <div className="rounded-[1.25rem] border bg-background/50 py-12 text-center text-muted-foreground">
                <AlertTriangle className="mx-auto mb-4 h-12 w-12 opacity-50" />
                <p>Выберите хотя бы один индикатор</p>
              </div>
            ) : hasInput && !isQueryValid ? (
              <div className="rounded-[1.25rem] border bg-background/50 py-12 text-center text-muted-foreground">
                <AlertTriangle className="mx-auto mb-4 h-12 w-12 opacity-50" />
                <p>Введите минимум 2 символа для поиска</p>
              </div>
            ) : queryEnabled && isPending ? (
              <div className="space-y-2 rounded-[1.25rem] border bg-background/50 p-4">
                {Array.from({ length: 5 }).map((_, i) => (
                  <Skeleton key={i} className="h-12 w-full" />
                ))}
              </div>
            ) : companies.length === 0 ? (
              <div className="rounded-[1.25rem] border bg-background/50 py-12 text-center text-muted-foreground">
                <Building2 className="mx-auto mb-4 h-12 w-12 opacity-50" />
                <p>Компании не найдены</p>
              </div>
            ) : (
              <div className="overflow-hidden rounded-[1.25rem] border bg-background/50">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="w-12" />
                      <TableHead>Компания</TableHead>
                      <TableHead className="w-32 text-center">БИН</TableHead>
                      <TableHead className="w-40 text-center">Риск</TableHead>
                      <TableHead className="w-24 text-center">Всего</TableHead>
                      <TableHead className="w-24 text-center">
                        Действия
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {companies.map((company, index) => {
                      const bin = company.company?.bin ?? "";
                      const isExpanded = expandedRows.has(index);
                      const companyName = localizedName(
                        company.company,
                        locale,
                      );
                      const companyFullName = localizedFullName(
                        company.company,
                        locale,
                      );
                      return (
                        <Fragment key={`${bin}-${index}`}>
                          <TableRow
                            className="cursor-pointer hover:bg-muted/40"
                            onClick={() => toggleRow(index)}
                          >
                            <TableCell className="w-12">
                              <ChevronRight
                                className={`h-4 w-4 transition-transform ${isExpanded ? "rotate-90" : ""}`}
                              />
                            </TableCell>
                            <TableCell>
                              <div className="flex flex-col gap-0.5">
                                <span className="font-medium">
                                  {companyName || bin}
                                </span>
                                {companyFullName &&
                                  companyFullName !== companyName && (
                                    <span className="text-sm text-muted-foreground">
                                      {companyFullName}
                                    </span>
                                  )}
                              </div>
                            </TableCell>
                            <TableCell className="text-center font-mono text-sm">
                              {bin}
                            </TableCell>
                            <TableCell className="text-center">
                              <RiskScore
                                score={company.company?.riskScore}
                                level={company.company?.riskLevel}
                                showLabel={false}
                                className="justify-center"
                              />
                            </TableCell>
                            <TableCell className="text-center">
                              <Badge
                                variant="secondary"
                                className="text-base font-semibold"
                              >
                                {company.totalIndicatorCount}
                              </Badge>
                            </TableCell>
                            <TableCell className="text-center">
                              <div className="flex items-center justify-center gap-1">
                                <TooltipProvider>
                                  <Tooltip>
                                    <TooltipTrigger asChild>
                                      <Button
                                        variant="ghost"
                                        size="icon"
                                        onClick={(e) => {
                                          e.stopPropagation();
                                          onOpenIndicators(bin);
                                        }}
                                      >
                                        <Eye className="h-4 w-4" />
                                      </Button>
                                    </TooltipTrigger>
                                    <TooltipContent>
                                      Подробнее об индикаторах
                                    </TooltipContent>
                                  </Tooltip>
                                </TooltipProvider>
                                {!isViewer && (
                                  <TooltipProvider>
                                    <Tooltip>
                                      <TooltipTrigger asChild>
                                        <Button
                                          variant="ghost"
                                          size="icon"
                                          disabled={
                                            !bin || reportMutation.isPending
                                          }
                                          onClick={(e) => {
                                            e.stopPropagation();
                                            if (bin)
                                              reportMutation.mutate({ bin });
                                          }}
                                        >
                                          <FileText className="h-4 w-4" />
                                        </Button>
                                      </TooltipTrigger>
                                      <TooltipContent>
                                        Сформировать DOCX-отчет
                                      </TooltipContent>
                                    </Tooltip>
                                  </TooltipProvider>
                                )}
                                <TooltipProvider>
                                  <Tooltip>
                                    <TooltipTrigger asChild>
                                      <Button
                                        variant="ghost"
                                        size="icon"
                                        onClick={(e) => {
                                          e.stopPropagation();
                                          void navigator.clipboard.writeText(
                                            bin,
                                          );
                                        }}
                                      >
                                        <Copy className="h-4 w-4" />
                                      </Button>
                                    </TooltipTrigger>
                                    <TooltipContent>
                                      Скопировать БИН
                                    </TooltipContent>
                                  </Tooltip>
                                </TooltipProvider>
                              </div>
                            </TableCell>
                          </TableRow>
                          {isExpanded && (
                            <TableRow>
                              <TableCell
                                colSpan={6}
                                className="bg-muted/20 p-4"
                              >
                                <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                                  {INDICATOR_CONFIG.filter((c) =>
                                    enabled.has(c.key),
                                  ).map((config) => {
                                    const count =
                                      company.indicatorCounts?.[
                                        config.key as keyof typeof company.indicatorCounts
                                      ] ?? 0;
                                    const numericCount = Number(count);
                                    return (
                                      <div
                                        key={config.key}
                                        className="flex items-center gap-3 rounded-2xl border bg-card/80 px-4 py-3"
                                      >
                                        <div
                                          className={cn(
                                            "flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl bg-background",
                                            config.color,
                                          )}
                                        >
                                          <config.icon className="h-5 w-5" />
                                        </div>
                                        <div className="min-w-0 flex-1">
                                          <p className="text-sm leading-5 font-medium">
                                            {config.label}
                                          </p>
                                        </div>
                                        <div className="text-right">
                                          <div
                                            className={cn(
                                              "rounded-xl px-3 py-1.5 text-lg font-semibold",
                                              numericCount > 0
                                                ? "bg-primary text-primary-foreground"
                                                : "bg-muted text-muted-foreground",
                                            )}
                                          >
                                            {numericCount}
                                          </div>
                                        </div>
                                      </div>
                                    );
                                  })}
                                </div>
                              </TableCell>
                            </TableRow>
                          )}
                        </Fragment>
                      );
                    })}
                  </TableBody>
                </Table>
              </div>
            )}

            {(pageInfo?.totalPages ?? 0) > 1 && (
              <div className="flex items-center justify-center gap-2 pt-1">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => setPage((p) => p - 1)}
                >
                  Назад
                </Button>
                <span className="text-sm text-muted-foreground">
                  {page} / {pageInfo?.totalPages ?? 1}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page >= (pageInfo?.totalPages ?? 1)}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Вперед
                </Button>
              </div>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

// ─────────────────────────────────────────────────────────
// Tab 2: Company Indicators (by BIN)
// ─────────────────────────────────────────────────────────

const CARD_KEY_TO_SORT_INDICATOR: Record<string, number> = {
  contract_diff: SortIndicator.CONTRACT_SUM_INCREASE,
  problematic: SortIndicator.ACCELERATED_PAYMENTS,
  customer_supplier: SortIndicator.PARTNERSHIP_INTENSITY,
  dumping: SortIndicator.SUPER_DUMPING,
  minimal_dumping: SortIndicator.MINIMAL_DUMPING,
  frequent_cobidders: SortIndicator.JOINT_BIDDERS,
  anomalous_prices: SortIndicator.ANOMALOUS_PRICES,
  contract_fragmentation: SortIndicator.CONTRACT_FRAGMENTATION,
};

type SummaryCard = {
  key: string;
  label: string;
  count: number;
  totalCount: number;
  selectedYearCount: number;
  yearlyCounts: IndicatorSummaryStat["yearlyCounts"];
  breakdown: IndicatorSummaryStat["breakdown"];
  icon: (typeof INDICATOR_CONFIG)[number]["icon"];
  color: string;
  bgColor: string;
  ringColor: string;
};

function formatYearlyCounts(
  yearlyCounts: IndicatorSummaryStat["yearlyCounts"],
) {
  return yearlyCounts
    .slice(0, 3)
    .map((item) => `${item.year}: ${item.count}`)
    .join(", ");
}

const SUMMARY_CARD_TO_SORT_INDICATOR: Record<string, SortIndicator> = {
  contract_diff: SortIndicator.CONTRACT_SUM_INCREASE,
  problematic: SortIndicator.ACCELERATED_PAYMENTS,
  customer_supplier: SortIndicator.PARTNERSHIP_INTENSITY,
  dumping: SortIndicator.SUPER_DUMPING,
  minimal_dumping: SortIndicator.MINIMAL_DUMPING,
  frequent_cobidders: SortIndicator.JOINT_BIDDERS,
  anomalous_prices: SortIndicator.ANOMALOUS_PRICES,
  contract_fragmentation: SortIndicator.CONTRACT_FRAGMENTATION,
};

function findSummaryStat(
  stats: IndicatorSummaryStat[],
  indicator: SortIndicator,
) {
  return stats.find((stat) => stat.indicatorType === indicator);
}

function buildSummaryCard(params: {
  key: string;
  label: string;
  fallbackCount: number;
  stat?: IndicatorSummaryStat;
  year?: number;
  icon: SummaryCard["icon"];
  color: string;
  bgColor: string;
  ringColor: string;
}): SummaryCard {
  const totalCount = params.stat?.totalCount ?? params.fallbackCount;
  const selectedYearCount = params.year
    ? (params.stat?.selectedYearCount ?? params.fallbackCount)
    : 0;

  return {
    key: params.key,
    label: params.label,
    count: params.year ? selectedYearCount : totalCount,
    totalCount,
    selectedYearCount,
    yearlyCounts: params.stat?.yearlyCounts ?? [],
    breakdown: params.stat?.breakdown ?? [],
    icon: params.icon,
    color: params.color,
    bgColor: params.bgColor,
    ringColor: params.ringColor,
  };
}

type IndicatorRoutePath =
  | "/indicators/accelerated-payments"
  | "/indicators/anomalous-prices"
  | "/indicators/contract-fragmentation"
  | "/indicators/contract-sum-increase"
  | "/indicators/joint-bidders"
  | "/indicators/minimal-dumping"
  | "/indicators/partnership-intensity"
  | "/indicators/super-dumping";

const INDICATOR_ROUTE_MAP: Record<
  number,
  { to: IndicatorRoutePath; supportsSearchLink: boolean }
> = {
  [SortIndicator.CONTRACT_SUM_INCREASE]: {
    to: "/indicators/contract-sum-increase",
    supportsSearchLink: true,
  },
  [SortIndicator.SUPER_DUMPING]: {
    to: "/indicators/super-dumping",
    supportsSearchLink: true,
  },
  [SortIndicator.MINIMAL_DUMPING]: {
    to: "/indicators/minimal-dumping",
    supportsSearchLink: true,
  },
  [SortIndicator.PARTNERSHIP_INTENSITY]: {
    to: "/indicators/partnership-intensity",
    supportsSearchLink: true,
  },
  [SortIndicator.ACCELERATED_PAYMENTS]: {
    to: "/indicators/accelerated-payments",
    supportsSearchLink: true,
  },
  [SortIndicator.JOINT_BIDDERS]: {
    to: "/indicators/joint-bidders",
    supportsSearchLink: true,
  },
  [SortIndicator.ANOMALOUS_PRICES]: {
    to: "/indicators/anomalous-prices",
    supportsSearchLink: true,
  },
  [SortIndicator.CONTRACT_FRAGMENTATION]: {
    to: "/indicators/contract-fragmentation",
    supportsSearchLink: true,
  },
};

const YEARS = Array.from({ length: 8 }, (_, i) =>
  String(new Date().getFullYear() - i),
);

function CompanyIndicatorsTab({ initialBin }: { initialBin: string }) {
  const { isViewer } = useAuth();
  const { locale } = useLocale();
  const [bin, setBin] = useState(initialBin);
  const [page, setPage] = useState(1);
  const [year, setYear] = useState<number | undefined>();
  const [selectedCardKey, setSelectedCardKey] = useState<string | null>(null);

  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [debouncedBin, setDebouncedBin] = useState(initialBin);

  useEffect(() => {
    setBin(initialBin);
    setDebouncedBin(initialBin);
    setPage(1);
    setSelectedCardKey(null);
  }, [initialBin]);

  function handleBinChange(v: string) {
    setBin(v);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setDebouncedBin(v.trim());
      setPage(1);
      setSelectedCardKey(null);
    }, 500);
  }

  const isBinValid = /^\d{12}$/.test(debouncedBin);
  const hasInput = bin.trim().length > 0;

  const selectedIndicatorType = selectedCardKey
    ? CARD_KEY_TO_SORT_INDICATOR[selectedCardKey]
    : undefined;

  const req = isBinValid
    ? { bin: debouncedBin, page, year, indicatorType: selectedIndicatorType }
    : null;
  const summaryReq = isBinValid ? { bin: debouncedBin, year } : null;

  const { data, isFetching, isPending } = useCompanyIndicators(req);
  const { data: summaryData, isPending: summaryPending } =
    useCompanyIndicatorsSummary(summaryReq);

  // Suspicious contracts
  const fromDate = year ? `${year}-01-01` : undefined;
  const toDate = year ? `${year}-12-31` : undefined;
  const { data: suspCustomer } = useSuspiciousContracts(
    isBinValid
      ? {
          page: 1,
          pageSize: 50,
          customerBin: debouncedBin,
          sortBy: "lastUpdateDate",
          sortOrder: "desc",
          fromDate,
          toDate,
        }
      : { page: 1, pageSize: 0 },
  );
  const { data: suspSupplier } = useSuspiciousContracts(
    isBinValid
      ? {
          page: 1,
          pageSize: 50,
          supplierBin: debouncedBin,
          sortBy: "lastUpdateDate",
          sortOrder: "desc",
          fromDate,
          toDate,
        }
      : { page: 1, pageSize: 0 },
  );

  const suspiciousContracts = useMemo(() => {
    if (!isBinValid) return [];
    const merged = new Map<
      string,
      { contract: SuspiciousContract; isCustomer: boolean; isSupplier: boolean }
    >();
    for (const c of suspCustomer?.items ?? []) {
      merged.set(String(c.contractId), {
        contract: c,
        isCustomer: true,
        isSupplier: false,
      });
    }
    for (const c of suspSupplier?.items ?? []) {
      const key = String(c.contractId);
      const existing = merged.get(key);
      if (existing) existing.isSupplier = true;
      else
        merged.set(key, { contract: c, isCustomer: false, isSupplier: true });
    }
    return Array.from(merged.values())
      .sort(
        (a, b) =>
          (timestampToDate(b.contract.lastUpdateDate)?.getTime() ?? 0) -
          (timestampToDate(a.contract.lastUpdateDate)?.getTime() ?? 0),
      )
      .slice(0, 20);
  }, [suspCustomer, suspSupplier, isBinValid]);

  const suspiciousTotal =
    Number(suspCustomer?.meta?.total ?? 0) +
    Number(suspSupplier?.meta?.total ?? 0);

  const reportMutation = useGenerateCompanyReport();

  // Build summary cards
  const summary = summaryData?.summary;
  const summaryCards = useMemo(() => {
    if (!summary) return [];
    const stats = summary.indicatorStats ?? [];
    return [
      buildSummaryCard({
        key: "contract_diff",
        label: INDICATOR_LABELS.contract_sum_increase,
        fallbackCount: summary.contractDiffCount,
        stat: findSummaryStat(
          stats,
          SUMMARY_CARD_TO_SORT_INDICATOR.contract_diff,
        ),
        icon: ArrowDownUp,
        color: "text-blue-500",
        bgColor: "bg-blue-500/10",
        ringColor: "ring-blue-500",
        year,
      }),
      buildSummaryCard({
        key: "problematic",
        label: INDICATOR_LABELS.accelerated_payments,
        fallbackCount: summary.problematicContractsCount,
        stat: findSummaryStat(
          stats,
          SUMMARY_CARD_TO_SORT_INDICATOR.problematic,
        ),
        icon: AlertTriangle,
        color: "text-amber-500",
        bgColor: "bg-amber-500/10",
        ringColor: "ring-amber-500",
        year,
      }),
      buildSummaryCard({
        key: "customer_supplier",
        label: INDICATOR_LABELS.partnership_intensity,
        fallbackCount: summary.customerSupplierPairCount,
        stat: findSummaryStat(
          stats,
          SUMMARY_CARD_TO_SORT_INDICATOR.customer_supplier,
        ),
        icon: Users,
        color: "text-purple-500",
        bgColor: "bg-purple-500/10",
        ringColor: "ring-purple-500",
        year,
      }),
      buildSummaryCard({
        key: "dumping",
        label: INDICATOR_LABELS.super_dumping,
        fallbackCount: summary.dumpingContractsCount,
        stat: findSummaryStat(stats, SUMMARY_CARD_TO_SORT_INDICATOR.dumping),
        icon: TrendingDown,
        color: "text-red-500",
        bgColor: "bg-red-500/10",
        ringColor: "ring-red-500",
        year,
      }),
      buildSummaryCard({
        key: "minimal_dumping",
        label: INDICATOR_LABELS.minimal_dumping,
        fallbackCount: summary.minimalDumpingContractsCount,
        stat: findSummaryStat(
          stats,
          SUMMARY_CARD_TO_SORT_INDICATOR.minimal_dumping,
        ),
        icon: FileWarning,
        color: "text-orange-500",
        bgColor: "bg-orange-500/10",
        ringColor: "ring-orange-500",
        year,
      }),
      buildSummaryCard({
        key: "frequent_cobidders",
        label: INDICATOR_LABELS.joint_bidders,
        fallbackCount: summary.frequentCobiddersCount,
        stat: findSummaryStat(
          stats,
          SUMMARY_CARD_TO_SORT_INDICATOR.frequent_cobidders,
        ),
        icon: UserCheck,
        color: "text-green-500",
        bgColor: "bg-green-500/10",
        ringColor: "ring-green-500",
        year,
      }),
      buildSummaryCard({
        key: "anomalous_prices",
        label: INDICATOR_LABELS.anomalous_prices,
        fallbackCount: summary.anomalousPricesCount,
        stat: findSummaryStat(
          stats,
          SUMMARY_CARD_TO_SORT_INDICATOR.anomalous_prices,
        ),
        icon: CircleDollarSign,
        color: "text-pink-500",
        bgColor: "bg-pink-500/10",
        ringColor: "ring-pink-500",
        year,
      }),
      buildSummaryCard({
        key: "contract_fragmentation",
        label: INDICATOR_LABELS.contract_fragmentation,
        fallbackCount: summary.contractFragmentationCount,
        stat: findSummaryStat(
          stats,
          SUMMARY_CARD_TO_SORT_INDICATOR.contract_fragmentation,
        ),
        icon: Scissors,
        color: "text-cyan-500",
        bgColor: "bg-cyan-500/10",
        ringColor: "ring-cyan-500",
        year,
      }),
    ].filter((c) => c.count > 0);
  }, [summary, year]);

  const selectedCardLabel = selectedCardKey
    ? summaryCards.find((c) => c.key === selectedCardKey)?.label
    : null;

  const appearances = data?.appearances ?? [];
  const pageInfo = data?.page;
  const summaryCompanyName = localizedName(summaryData?.company, locale);
  const summaryCompanyFullName = localizedFullName(
    summaryData?.company,
    locale,
  );

  return (
    <div className="space-y-6">
      {/* Company info */}
      {isBinValid && (summaryData?.company || summaryPending) && (
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-start gap-4">
              <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-primary/10">
                <Building2 className="h-6 w-6 text-primary" />
              </div>
              {summaryPending ? (
                <div className="flex-1 space-y-2">
                  <Skeleton className="h-5 w-48" />
                  <Skeleton className="h-4 w-64" />
                </div>
              ) : (
                summaryData?.company && (
                  <div className="flex-1 space-y-3">
                    <div>
                      <h3 className="font-semibold">
                        {summaryCompanyName || summaryData.company.bin}
                      </h3>
                      <p className="text-sm text-muted-foreground">
                        БИН: {summaryData.company.bin}
                        {summaryCompanyFullName &&
                          ` | ${summaryCompanyFullName}`}
                      </p>
                    </div>
                    {summaryData.risk && (
                      <div className="flex flex-wrap items-center gap-3">
                        <RiskScore
                          score={summaryData.risk.riskScore}
                          level={summaryData.risk.riskLevel}
                        />
                        <div className="grid min-w-[18rem] grid-cols-3 gap-2 text-xs text-muted-foreground">
                          <div className="rounded-xl border bg-background/70 px-3 py-2">
                            <div className="text-lg font-semibold text-foreground">
                              {summaryData.risk.suspiciousContractsCount}
                            </div>
                            <div>подозрительных договоров</div>
                          </div>
                          <div className="rounded-xl border bg-background/70 px-3 py-2">
                            <div className="text-lg font-semibold text-rose-600">
                              {summaryData.risk.highRiskContractsCount}
                            </div>
                            <div>высокого риска</div>
                          </div>
                          <div className="rounded-xl border bg-background/70 px-3 py-2">
                            <div className="text-lg font-semibold text-amber-600">
                              {summaryData.risk.mediumRiskContractsCount}
                            </div>
                            <div>среднего риска</div>
                          </div>
                        </div>
                      </div>
                    )}
                  </div>
                )
              )}
              {summaryData?.summary && (
                <div className="flex flex-col items-end gap-2">
                  <div className="text-right">
                    <div className="text-2xl font-bold">
                      {(summaryData.summary.totalCount ?? 0) + suspiciousTotal}
                    </div>
                    <div className="text-xs text-muted-foreground">
                      всего записей
                    </div>
                  </div>
                  {!isViewer && (
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() =>
                        reportMutation.mutate({ bin: debouncedBin })
                      }
                      disabled={reportMutation.isPending}
                    >
                      <FileText className="mr-2 h-4 w-4" />
                      {reportMutation.isPending ? "Создание..." : "DOCX отчёт"}
                    </Button>
                  )}
                </div>
              )}
            </div>
          </CardContent>
        </Card>
      )}

      {isBinValid && summaryData?.risk && summaryData.risk.trend.length > 0 && (
        <Card>
          <CardContent className="space-y-4 pt-6">
            <div className="flex items-center justify-between gap-3">
              <div>
                <h3 className="text-sm font-semibold">Тренд индекса риска</h3>
                <p className="text-xs text-muted-foreground">
                  Средний риск по подозрительным договорам компании за последние
                  месяцы.
                </p>
              </div>
              <RiskScore
                score={summaryData.risk.riskScore}
                level={summaryData.risk.riskLevel}
                showLabel={false}
              />
            </div>
            <CompanyRiskTrend trend={summaryData.risk} />
          </CardContent>
        </Card>
      )}

      {/* Summary cards */}
      {isBinValid && (summaryData || summaryPending) && (
        <div className="flex flex-wrap gap-3">
          {summaryPending
            ? Array.from({ length: 6 }).map((_, i) => (
                <Card key={i} className="min-w-32 flex-1 animate-pulse">
                  <CardContent className="p-4">
                    <Skeleton className="mb-2 h-8 w-8 rounded-lg" />
                    <Skeleton className="mb-1 h-6 w-10" />
                    <Skeleton className="h-3 w-20" />
                  </CardContent>
                </Card>
              ))
            : summaryCards.map((card) => {
                const isSelected = selectedCardKey === card.key;
                return (
                  <Card
                    key={card.key}
                    className={`min-w-32 flex-1 cursor-pointer transition-all hover:bg-secondary/50 ${isSelected ? `ring-2 ${card.ringColor}` : ""}`}
                    onClick={() => {
                      setSelectedCardKey(isSelected ? null : card.key);
                      setPage(1);
                    }}
                  >
                    <CardContent className="p-4">
                      <div className="mb-3 flex items-start justify-between gap-3">
                        <div
                          className={`flex h-8 w-8 items-center justify-center rounded-lg ${card.bgColor}`}
                        >
                          <card.icon className={`h-4 w-4 ${card.color}`} />
                        </div>
                        {year && (
                          <Badge variant="outline" className="text-[11px]">
                            {year}
                          </Badge>
                        )}
                      </div>
                      <div className="text-2xl font-bold">{card.count}</div>
                      <div className="text-xs text-muted-foreground">
                        {year ? "за выбранный год" : "за все годы"}
                      </div>
                      <div className="mt-2 text-xs font-medium">
                        {card.label}
                      </div>
                      {year && (
                        <div className="mt-1 text-xs text-muted-foreground">
                          Всего за все годы: {card.totalCount}
                        </div>
                      )}
                      {!year && card.yearlyCounts.length > 0 && (
                        <div className="mt-1 text-xs text-muted-foreground">
                          По годам: {formatYearlyCounts(card.yearlyCounts)}
                        </div>
                      )}
                      {card.breakdown.length > 0 && (
                        <div className="mt-2 space-y-1 border-t pt-2 text-xs text-muted-foreground">
                          {card.breakdown.map((item) => (
                            <div
                              key={item.key}
                              className="flex justify-between gap-3"
                            >
                              <span>{item.label}</span>
                              <span className="font-medium text-foreground">
                                {year
                                  ? `${item.selectedYearCount} за год, ${item.totalCount} всего`
                                  : item.totalCount}
                              </span>
                            </div>
                          ))}
                        </div>
                      )}
                    </CardContent>
                  </Card>
                );
              })}
        </div>
      )}

      {/* BIN input + year + filter badge */}
      <div className="flex flex-wrap items-center gap-2">
        <Input
          className="h-9 w-full min-w-40 flex-1 sm:w-64"
          placeholder="Введите БИН (12 цифр)"
          inputMode="numeric"
          autoComplete="off"
          value={bin}
          onChange={(e) => handleBinChange(e.target.value)}
        />
        {hasInput && !isBinValid && debouncedBin === bin.trim() && (
          <span className="text-xs text-destructive">
            БИН должен быть 12 цифр
          </span>
        )}
        <Select
          value={year ? String(year) : "all"}
          onValueChange={(v) => {
            setYear(v === "all" ? undefined : Number(v));
            setPage(1);
          }}
        >
          <SelectTrigger className="h-9 w-32">
            <SelectValue placeholder="Год" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">Все годы</SelectItem>
            {YEARS.map((y) => (
              <SelectItem key={y} value={y}>
                {y}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {selectedCardLabel && (
          <Badge
            variant="secondary"
            className="cursor-pointer gap-1"
            onClick={() => {
              setSelectedCardKey(null);
              setPage(1);
            }}
          >
            {selectedCardLabel}
            <X className="h-3 w-3" />
          </Badge>
        )}
      </div>

      {/* Appearances table */}
      <div className="rounded-md border">
        <Table className="table-auto">
          <TableHeader>
            <TableRow>
              <TableHead className="whitespace-nowrap">ID</TableHead>
              <TableHead className="whitespace-nowrap">
                Тип индикатора
              </TableHead>
              <TableHead className="whitespace-nowrap">Роль</TableHead>
              <TableHead className="whitespace-nowrap">Партнер</TableHead>
              <TableHead className="whitespace-nowrap">Год</TableHead>
              <TableHead className="whitespace-nowrap">Детали</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {!hasInput ? (
              <TableRow>
                <TableCell
                  colSpan={6}
                  className="py-12 text-center text-muted-foreground"
                >
                  Введите БИН (12 цифр), чтобы загрузить данные
                </TableCell>
              </TableRow>
            ) : !isBinValid ? (
              <TableRow>
                <TableCell
                  colSpan={6}
                  className="py-12 text-center text-muted-foreground"
                >
                  БИН должен быть ровно 12 цифр
                </TableCell>
              </TableRow>
            ) : isPending ? (
              Array.from({ length: 5 }).map((_, i) => (
                <TableRow key={i}>
                  {Array.from({ length: 6 }).map((_, j) => (
                    <TableCell key={j}>
                      <Skeleton className="h-5 w-full" />
                    </TableCell>
                  ))}
                </TableRow>
              ))
            ) : appearances.length > 0 ? (
              appearances.map((a) => {
                const route = INDICATOR_ROUTE_MAP[a.indicatorType];
                const idStr = String(a.id);
                const counterpartyName = localizedName(a.counterparty, locale);
                return (
                  <TableRow
                    key={idStr}
                    className={isFetching ? "opacity-60" : ""}
                  >
                    <TableCell>
                      {route ? (
                        <Link
                          to={route.to}
                          search={
                            route.supportsSearchLink
                              ? {
                                  searchText: idStr,
                                  searchVariant: "id",
                                }
                              : undefined
                          }
                          className="inline-flex items-center gap-1 font-medium text-primary hover:underline"
                          target="_blank"
                        >
                          {idStr}
                          <ExternalLink className="h-3 w-3" />
                        </Link>
                      ) : (
                        idStr
                      )}
                    </TableCell>
                    <TableCell>
                      {SORT_INDICATOR_LABELS[a.indicatorType] ??
                        String(a.indicatorType)}
                    </TableCell>
                    <TableCell className="whitespace-nowrap">
                      {ROLE_LABEL[a.role] ?? String(a.role)}
                    </TableCell>
                    <TableCell>
                      {a.counterparty?.bin ? (
                        <div className="space-y-0.5">
                          <div className="font-mono text-xs">
                            {a.counterparty.bin}
                          </div>
                          {counterpartyName && (
                            <div className="text-xs text-muted-foreground">
                              {counterpartyName}
                            </div>
                          )}
                        </div>
                      ) : (
                        <span className="text-muted-foreground">-</span>
                      )}
                    </TableCell>
                    <TableCell className="whitespace-nowrap">
                      {a.year || "-"}
                    </TableCell>
                    <TableCell className="min-w-[280px]">
                      <IndicatorDetailsCell details={a.details} />
                    </TableCell>
                  </TableRow>
                );
              })
            ) : (
              <TableRow>
                <TableCell
                  colSpan={6}
                  className="py-12 text-center text-muted-foreground"
                >
                  Нет данных
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {(pageInfo?.totalPages ?? 0) > 1 && (
        <div className="flex items-center justify-center gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={page <= 1}
            onClick={() => setPage((p) => p - 1)}
          >
            Назад
          </Button>
          <span className="text-sm text-muted-foreground">
            {page} / {pageInfo?.totalPages ?? 1}
          </span>
          <Button
            variant="outline"
            size="sm"
            disabled={page >= (pageInfo?.totalPages ?? 1)}
            onClick={() => setPage((p) => p + 1)}
          >
            Вперед
          </Button>
        </div>
      )}

      {/* Suspicious contracts */}
      {isBinValid && suspiciousTotal > 0 && (
        <Card>
          <CardContent className="space-y-4 pt-6">
            <div className="flex items-start justify-between gap-3">
              <div>
                <h3 className="flex items-center gap-2 text-sm font-semibold">
                  <ShieldAlert className="h-4 w-4 text-amber-600" />
                  Подозрительные договоры
                </h3>
                <p className="text-xs text-muted-foreground">
                  Показаны последние 20 записей для выбранного БИН.
                </p>
              </div>
              <Badge variant="secondary" className="text-base font-semibold">
                {suspiciousTotal}
              </Badge>
            </div>
            {suspiciousContracts.length > 0 && (
              <div className="rounded-md border">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="whitespace-nowrap">
                        Договор
                      </TableHead>
                      <TableHead className="whitespace-nowrap">Роль</TableHead>
                      <TableHead className="whitespace-nowrap">Балл</TableHead>
                      <TableHead className="whitespace-nowrap">Сумма</TableHead>
                      <TableHead className="whitespace-nowrap">
                        Обновлено
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {suspiciousContracts.map((entry) => (
                      <TableRow key={entry.contract.contractId}>
                        <TableCell>
                          <a
                            href={createContractURL(entry.contract.contractId)}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex items-center gap-1 text-primary hover:underline"
                          >
                            {entry.contract.contractNumber ||
                              entry.contract.contractId}
                            <ExternalLink className="h-3 w-3" />
                          </a>
                        </TableCell>
                        <TableCell>
                          {entry.isCustomer && entry.isSupplier
                            ? "Заказчик и поставщик"
                            : entry.isCustomer
                              ? "Заказчик"
                              : entry.isSupplier
                                ? "Поставщик"
                                : "-"}
                        </TableCell>
                        <TableCell>
                          <RiskScore
                            score={entry.contract.score}
                            level={toRiskLevel(entry.contract.score)}
                            showLabel={false}
                          />
                        </TableCell>
                        <TableCell>
                          {formatCurrency(entry.contract.contractSum)}
                        </TableCell>
                        <TableCell>
                          {entry.contract.lastUpdateDate
                            ? formatDate(
                                timestampToDate(entry.contract.lastUpdateDate),
                                "DD.MM.YYYY",
                              )
                            : "—"}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </CardContent>
        </Card>
      )}
    </div>
  );
}

function CompanyRiskTrend({ trend }: { trend: CompanyRiskSummary }) {
  const maxScore = Math.max(
    ...trend.trend.map((point) => point.riskScore),
    trend.riskScore,
    1,
  );

  return (
    <div className="grid gap-3 md:grid-cols-[minmax(0,1fr)_13rem]">
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
        {trend.trend.map((point) => (
          <div
            key={point.period}
            className="rounded-2xl border bg-background/70 px-3 py-3"
          >
            <div className="mb-3 flex items-end gap-2">
              <div className="flex h-16 flex-1 items-end rounded-xl bg-muted/60 px-2 py-2">
                <div
                  className={cn(
                    "w-full rounded-lg",
                    riskBarClass(point.riskLevel),
                  )}
                  style={{
                    height: `${Math.max(14, Math.round((point.riskScore / maxScore) * 100))}%`,
                  }}
                />
              </div>
              <span className="text-lg font-semibold">{point.riskScore}</span>
            </div>
            <div className="text-sm font-medium">
              {formatRiskPeriod(point.period)}
            </div>
            <div className="text-xs text-muted-foreground">
              {point.contractsCount} договоров
            </div>
          </div>
        ))}
      </div>
      <div className="grid gap-2 rounded-2xl border bg-background/70 p-4 text-sm">
        <div className="flex items-center justify-between gap-3">
          <span className="text-muted-foreground">Высокий риск</span>
          <span className="font-semibold text-rose-600">
            {trend.highRiskContractsCount}
          </span>
        </div>
        <div className="flex items-center justify-between gap-3">
          <span className="text-muted-foreground">Средний риск</span>
          <span className="font-semibold text-amber-600">
            {trend.mediumRiskContractsCount}
          </span>
        </div>
        <div className="flex items-center justify-between gap-3">
          <span className="text-muted-foreground">Низкий риск</span>
          <span className="font-semibold text-emerald-600">
            {trend.lowRiskContractsCount}
          </span>
        </div>
      </div>
    </div>
  );
}

function formatRiskPeriod(period: string) {
  const [year, month] = period.split("-");
  const date = new Date(Number(year), Number(month) - 1, 1);
  return date.toLocaleDateString("ru-RU", {
    month: "short",
    year: "numeric",
  });
}

function riskBarClass(level: RiskLevel) {
  if (level === RiskLevel.HIGH) return "bg-rose-500";
  if (level === RiskLevel.MEDIUM) return "bg-amber-500";
  return "bg-emerald-500";
}

function toRiskLevel(score: number) {
  if (score >= 66) return RiskLevel.HIGH;
  if (score >= 31) return RiskLevel.MEDIUM;
  return RiskLevel.LOW;
}

function IndicatorDetailsCell({ details }: { details?: IndicatorDetails }) {
  if (!details) return <span className="text-muted-foreground">-</span>;

  if (details.dumpingContract) {
    const d = details.dumpingContract;
    return (
      <div className="space-y-1.5 rounded-md bg-red-500/5 p-2.5 text-sm">
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Демпинг:</span>
          <span className="font-semibold text-red-600">
            {formatPercent(d.dumpingPercentage)}
          </span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Пл. сумма:</span>
          <span className="font-medium">
            {formatCurrency(d.totalPlannedSum)}
          </span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Договор:</span>
          <span className="font-medium">
            {formatCurrency(d.totalContractSum)}
          </span>
        </div>
      </div>
    );
  }

  if (details.contractDiff) {
    const d = details.contractDiff;
    return (
      <div className="space-y-1.5 rounded-md bg-blue-500/5 p-2.5 text-sm">
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Увеличение суммы:</span>
          <span className="font-semibold text-blue-600">
            {formatPercent(d.contractSumDiffPercent)}
          </span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Кол-во договоров:</span>
          <span className="font-medium">{d.contractCount}</span>
        </div>
      </div>
    );
  }

  if (details.customerSupplierPair) {
    const d = details.customerSupplierPair;
    return (
      <div className="space-y-1.5 rounded-md bg-purple-500/5 p-2.5 text-sm">
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Договоров:</span>
          <span className="font-semibold text-purple-600">{d.count}</span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">% заказчика:</span>
          <span className="font-medium">
            {formatPercent(d.customerPercentage)}
          </span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">% поставщика:</span>
          <span className="font-medium">
            {formatPercent(d.supplierPercentage)}
          </span>
        </div>
      </div>
    );
  }

  if (details.problematicContract) {
    const d = details.problematicContract;
    const days =
      d.crdate && d.payDate
        ? Math.abs(
            Math.round(
              (new Date(d.payDate).getTime() - new Date(d.crdate).getTime()) /
                (1000 * 60 * 60 * 24),
            ),
          )
        : null;
    return (
      <div className="space-y-1.5 rounded-md bg-amber-500/5 p-2.5 text-sm">
        {d.contractNumberSys && (
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">№ договора:</span>
            <span className="text-xs font-medium">{d.contractNumberSys}</span>
          </div>
        )}
        {days != null && (
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">Ускорение:</span>
            <span className="font-semibold text-amber-600">{days} дней</span>
          </div>
        )}
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Сумма оплаты:</span>
          <span className="font-medium">{formatCurrency(d.paySum)}</span>
        </div>
      </div>
    );
  }

  if (details.frequentCobidders) {
    const d = details.frequentCobidders;
    return (
      <div className="space-y-1.5 rounded-md bg-green-500/5 p-2.5 text-sm">
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Совм. тендеров:</span>
          <span className="font-semibold text-green-600">
            {d.jointTenderCount}
          </span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Компания:</span>
          <span className="font-medium">
            {formatPercent(d.participantPercentage)}
          </span>
        </div>
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Партнер:</span>
          <span className="font-medium">
            {formatPercent(d.counterpartyPercentage)}
          </span>
        </div>
      </div>
    );
  }

  if (details.anomalousPrices) {
    const d = details.anomalousPrices;
    return (
      <div className="space-y-1.5 rounded-md bg-pink-500/5 p-2.5 text-sm">
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Цена:</span>
          <span className="font-semibold text-pink-600">
            {formatCurrency(d.actualPrice)}
          </span>
        </div>
        {d.enstruDeviationPercentage != null && (
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">Откл. ENS-TRU:</span>
            <span className="font-medium">
              {formatPercent(d.enstruDeviationPercentage)}
            </span>
          </div>
        )}
        {d.goszakupDeviationPercentage != null && (
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">Откл. ГосЗакуп:</span>
            <span className="font-medium">
              {formatPercent(d.goszakupDeviationPercentage)}
            </span>
          </div>
        )}
        {d.refEnstruCode && (
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">Код ТРУ:</span>
            <span className="font-mono text-xs">{d.refEnstruCode}</span>
          </div>
        )}
      </div>
    );
  }

  if (details.contractFragmentation) {
    const d = details.contractFragmentation;
    return (
      <div className="space-y-1.5 rounded-md bg-cyan-500/5 p-2.5 text-sm">
        <div className="flex items-center justify-between">
          <span className="text-muted-foreground">Период:</span>
          <span className="font-semibold text-cyan-600">
            {d.monthStart} - {d.monthEnd} мес.
          </span>
        </div>
        {d.faktTradeMethod && (
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">Метод закупки:</span>
            <span className="text-xs font-medium">{d.faktTradeMethod}</span>
          </div>
        )}
        {d.refEnstruCode && (
          <div className="flex items-center justify-between">
            <span className="text-muted-foreground">Код ТРУ:</span>
            <span className="font-mono text-xs">{d.refEnstruCode}</span>
          </div>
        )}
      </div>
    );
  }

  return <span className="text-muted-foreground">-</span>;
}

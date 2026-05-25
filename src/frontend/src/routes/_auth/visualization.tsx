import type { TrendingUp } from "lucide-react";
import type { CSSProperties, ReactNode } from "react";
import { createFileRoute, Link } from "@tanstack/react-router";
import * as echarts from "echarts";
import {
  AlertTriangle,
  ArrowRight,
  Building2,
  FileSearch,
  FileText,
  MapPin,
  Users,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import {
  applyLegendSelection,
  getLegendItems,
  WrappedChartLegend,
} from "@/components/charts/wrapped-chart-legend";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { CompanyGraphSection } from "@/components/visualization/company-graph";
import { INDICATOR_LABELS } from "@/lib/bindings";
import { formatNumber } from "@/lib/formatters";
import { IndicatorStatus } from "@/shared/api/proto";
import {
  useHighRiskCobidders,
  useIndicatorStatusDistribution,
  useIndicatorsByRegion,
  useIndicatorsByYear,
  useMarketStats,
  useProcurementByTradeMethod,
  useRegionalTrends,
  useTenderCompetition,
  useTenderDistribution,
} from "@/shared/api/visualization";
import type {
  HighRiskYearStats,
  IndicatorStatusCounts,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TradeMethodData,
  YearCount,
} from "@/shared/api/visualization";

export const Route = createFileRoute("/_auth/visualization")({
  component: VisualizationPage,
});

type IndicatorType = "main" | "partnership" | "all";
type IndicatorRoute =
  | "/indicators/contract-sum-increase"
  | "/indicators/contract-fragmentation"
  | "/indicators/super-dumping"
  | "/indicators/minimal-dumping"
  | "/indicators/accelerated-payments"
  | "/indicators/anomalous-prices"
  | "/indicators/partnership-intensity"
  | "/indicators/joint-bidders";

const CHART_COLORS = {
  blue: "#3b82f6",
  green: "#10b981",
  amber: "#f59e0b",
  red: "#ef4444",
  violet: "#8b5cf6",
  pink: "#ec4899",
  cyan: "#06b6d4",
  lime: "#84cc16",
  orange: "#f97316",
  indigo: "#6366f1",
  gray: "#6b7280",
};

const SEMANTIC_COLORS = {
  contracts: CHART_COLORS.blue,
  suppliers: CHART_COLORS.green,
  customers: CHART_COLORS.amber,
  allTenders: CHART_COLORS.blue,
  competitiveTenders: CHART_COLORS.green,
};

const CATEGORICAL_COLORS = [
  "#60a5fa",
  "#a3e635",
  "#2563eb",
  "#fb923c",
  "#22d3ee",
  "#facc15",
  "#f87171",
  "#c084fc",
  "#4ade80",
  "#818cf8",
];

const MAIN_INDICATORS = [
  "CONTRACT_SUM_INCREASE",
  "CONTRACT_FRAGMENTATION",
  "SUPER_DUMPING",
  "MINIMAL_DUMPING",
  "ACCELERATED_PAYMENTS",
  "ANOMALOUS_PRICES",
];

const PARTNERSHIP_INDICATORS = ["PARTNERSHIP_INTENSITY", "JOINT_BIDDERS"];

const INDICATOR_ROUTES: Record<string, IndicatorRoute> = {
  CONTRACT_SUM_INCREASE: "/indicators/contract-sum-increase",
  CONTRACT_FRAGMENTATION: "/indicators/contract-fragmentation",
  SUPER_DUMPING: "/indicators/super-dumping",
  MINIMAL_DUMPING: "/indicators/minimal-dumping",
  ACCELERATED_PAYMENTS: "/indicators/accelerated-payments",
  ANOMALOUS_PRICES: "/indicators/anomalous-prices",
  PARTNERSHIP_INTENSITY: "/indicators/partnership-intensity",
  JOINT_BIDDERS: "/indicators/joint-bidders",
};

const INDICATOR_FALLBACK_LABELS: Record<string, string> = {
  CONTRACT_SUM_INCREASE: INDICATOR_LABELS.contract_sum_increase,
  CONTRACT_FRAGMENTATION: INDICATOR_LABELS.contract_fragmentation,
  SUPER_DUMPING: INDICATOR_LABELS.super_dumping,
  MINIMAL_DUMPING: INDICATOR_LABELS.minimal_dumping,
  ACCELERATED_PAYMENTS: INDICATOR_LABELS.accelerated_payments,
  ANOMALOUS_PRICES: INDICATOR_LABELS.anomalous_prices,
  PARTNERSHIP_INTENSITY: INDICATOR_LABELS.partnership_intensity,
  JOINT_BIDDERS: INDICATOR_LABELS.joint_bidders,
};

const INDICATOR_COLORS: Record<string, string> = {
  CONTRACT_SUM_INCREASE: CHART_COLORS.blue,
  CONTRACT_FRAGMENTATION: CHART_COLORS.lime,
  SUPER_DUMPING: CHART_COLORS.red,
  MINIMAL_DUMPING: CHART_COLORS.orange,
  ACCELERATED_PAYMENTS: CHART_COLORS.violet,
  ANOMALOUS_PRICES: CHART_COLORS.pink,
  PARTNERSHIP_INTENSITY: CHART_COLORS.green,
  JOINT_BIDDERS: CHART_COLORS.cyan,
};

const DEFAULT_HIDDEN_YEAR_INDICATORS = ["Аномальные цены", "ANOMALOUS_PRICES"];
const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

const AXIS_COLOR = "#9ca3af";
const SPLIT_LINE_COLOR = "rgba(255,255,255,0.12)";
const TOOLTIP_BG = "rgba(17,24,39,0.96)";
const TOOLTIP_BORDER = "rgba(255,255,255,0.08)";

function VisualizationPage() {
  const currentYear = new Date().getFullYear();
  const [showCurrentYear, setShowCurrentYear] = useState(false);
  const [selectedIndicatorType, setSelectedIndicatorType] =
    useState<IndicatorType>("main");
  const [showNormalizedIndicators, setShowNormalizedIndicators] =
    useState(false);
  const [showLogScaleIndicators, setShowLogScaleIndicators] = useState(false);
  const [selectedRegionId, setSelectedRegionId] = useState<string>();
  const [selectedRegionIndicatorType, setSelectedRegionIndicatorType] =
    useState<IndicatorType>("main");
  const [selectedTrendsIndicatorType, setSelectedTrendsIndicatorType] =
    useState<IndicatorType>("main");
  const [showNormalizedRegions, setShowNormalizedRegions] = useState(false);
  const [showLogScaleRegions, setShowLogScaleRegions] = useState(false);
  const [showNormalizedRegionTrends, setShowNormalizedRegionTrends] =
    useState(false);
  const [showLogScaleRegionTrends, setShowLogScaleRegionTrends] =
    useState(false);
  const [selectedMethods, setSelectedMethods] = useState<
    Record<string, boolean>
  >({});
  const [initializedMethodSelection, setInitializedMethodSelection] =
    useState(false);

  const { data: marketStats, isLoading: marketLoading } = useMarketStats();
  const { data: competitionAll, isLoading: competitionAllLoading } =
    useTenderCompetition(false);
  const {
    data: competitionCompetitive,
    isLoading: competitionCompetitiveLoading,
  } = useTenderCompetition(true);
  const { data: tenderDistAll, isLoading: tenderDistAllLoading } =
    useTenderDistribution(false);
  const {
    data: tenderDistCompetitive,
    isLoading: tenderDistCompetitiveLoading,
  } = useTenderDistribution(true);
  const { data: byRegion, isLoading: regionLoading } = useIndicatorsByRegion();
  const { data: byYear, isLoading: yearLoading } = useIndicatorsByYear();
  const { data: tradeMethod, isLoading: tradeLoading } =
    useProcurementByTradeMethod();
  const numericRegionId = selectedRegionId
    ? Number(selectedRegionId)
    : undefined;
  const { data: regionalTrends, isLoading: regionalTrendsLoading } =
    useRegionalTrends(numericRegionId);
  const { data: statusDist, isLoading: statusLoading } =
    useIndicatorStatusDistribution();
  const { data: cobidders, isLoading: cobiddersLoading } =
    useHighRiskCobidders();

  useEffect(() => {
    if (byRegion?.regions.length && !selectedRegionId) {
      setSelectedRegionId(String(byRegion.regions[0]?.regionId));
    }
  }, [byRegion, selectedRegionId]);

  useEffect(() => {
    if (!tradeMethod?.tradeMethods.length || initializedMethodSelection) return;
    const sorted = [...tradeMethod.tradeMethods].sort(
      (a, b) =>
        sumYearCounts(b.years, true, currentYear) -
        sumYearCounts(a.years, true, currentYear),
    );
    const nextSelection: Record<string, boolean> = {};
    sorted.slice(0, 10).forEach((item) => {
      if (item.tradeMethod) nextSelection[item.tradeMethod] = true;
    });
    setSelectedMethods(nextSelection);
    setInitializedMethodSelection(true);
  }, [tradeMethod, initializedMethodSelection, currentYear]);

  const summaryStats = marketStats
    ? [
        {
          label: "Всего контрактов",
          value: Number(marketStats.totalContracts),
        },
        {
          label: "Заказчики",
          value: Number(marketStats.totalCustomers),
        },
        {
          label: "Поставщики",
          value: Number(marketStats.totalSuppliers),
        },
      ]
    : [];

  const regionOptions = byRegion?.regions ?? [];
  const allTradeMethods =
    tradeMethod?.tradeMethods
      .map((item) => item.tradeMethod)
      .filter((item): item is string => Boolean(item))
      .sort() ?? [];
  const selectedMethodsCount =
    Object.values(selectedMethods).filter(Boolean).length;
  const methodBadgeText =
    selectedMethodsCount === 0
      ? "0"
      : selectedMethodsCount === allTradeMethods.length
        ? "Все"
        : `${selectedMethodsCount}/${allTradeMethods.length}`;
  const methodColorMap = new Map(
    allTradeMethods.map((method, index) => [
      method,
      generateDistinctColor(index, allTradeMethods.length),
    ]),
  );
  const filteredTradeMethods =
    tradeMethod?.tradeMethods.filter(
      (item) => item.tradeMethod && selectedMethods[item.tradeMethod],
    ) ?? [];
  const indicatorYearOption = buildIndicatorYearChart(
    byYear?.indicators ?? [],
    marketStats?.years ?? [],
    selectedIndicatorType,
    showNormalizedIndicators,
    showLogScaleIndicators,
    showCurrentYear,
    currentYear,
  );
  const regionStackedOption = buildRegionStackedChart(
    byRegion?.regions ?? [],
    selectedRegionIndicatorType,
    showNormalizedRegions,
    showLogScaleRegions,
  );
  const regionalTrendsOption = buildRegionalTrendsChart(
    regionalTrends?.indicators ?? [],
    regionalTrends?.contracts10mByYears ?? [],
    regionalTrends?.directContractsByYears ?? [],
    regionalTrends?.items100kByYears ?? [],
    regionalTrends?.uniquePairsByYears ?? [],
    selectedTrendsIndicatorType,
    showNormalizedRegionTrends,
    showLogScaleRegionTrends,
    showCurrentYear,
    currentYear,
  );
  const latestMarketYear = getLatestMarketYear(
    marketStats?.years ?? [],
    showCurrentYear,
    currentYear,
  );
  const marketGrowth = latestMarketYear
    ? getMarketGrowth(marketStats?.years ?? [], latestMarketYear.year)
    : undefined;
  const topYearIndicator = getTopIndicatorYearStat(
    byYear?.indicators ?? [],
    selectedIndicatorType,
    showCurrentYear,
    currentYear,
  );
  const topRegion = getTopRegion(
    byRegion?.regions ?? [],
    selectedRegionIndicatorType,
  );
  const topRegionalTrend = getTopIndicatorYearStat(
    regionalTrends?.indicators ?? [],
    selectedTrendsIndicatorType,
    showCurrentYear,
    currentYear,
  );
  const selectedRegionName = selectedRegionId
    ? getRegionName(regionOptions, Number(selectedRegionId))
    : undefined;
  const topTradeMethod = getTopTradeMethod(
    filteredTradeMethods,
    showCurrentYear,
    currentYear,
  );
  const statusAction = getStatusAction(statusDist?.byIndicators ?? []);
  const cobiddersActionYear = getLatestCobiddersYear(
    cobidders?.years ?? [],
    showCurrentYear,
    currentYear,
  );

  return (
    <div className="space-y-8">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h2 className="text-xl font-semibold">Аналитика</h2>
          <p className="mt-0.5 text-sm text-muted-foreground">
            Статистика госзакупок и коррупционных рисков
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Switch
            id="show-current-year"
            checked={showCurrentYear}
            onCheckedChange={setShowCurrentYear}
          />
          <Label htmlFor="show-current-year" className="cursor-pointer">
            Показать {currentYear} год
          </Label>
        </div>
      </div>

      <section className="space-y-4">
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {marketLoading
            ? Array.from({ length: 3 }).map((_, index) => (
                <Skeleton key={index} className="h-24 rounded-lg" />
              ))
            : summaryStats.map((stat) => (
                <Card key={stat.label} size="sm" className="rounded-lg">
                  <CardContent className="space-y-2 py-0">
                    <p className="text-sm text-muted-foreground">
                      {stat.label}
                    </p>
                    <p className="text-2xl font-semibold tracking-tight sm:text-[2rem]">
                      {formatNumber(stat.value)}
                    </p>
                  </CardContent>
                </Card>
              ))}
        </div>

        {marketStats?.years.length ? (
          <div className="grid gap-6 lg:grid-cols-2">
            <ChartCard
              title="Динамика рынка по годам"
              description="Общее число контрактов, заказчиков и поставщиков"
              option={buildMarketGrowthChart(
                marketStats.years,
                showCurrentYear,
                currentYear,
              )}
              height="380px"
            />
            <ChartCard
              title="Накопительный рост рынка"
              description="Суммарная динамика по годам"
              option={buildCumulativeMarketChart(
                marketStats.years,
                showCurrentYear,
                currentYear,
              )}
              height="380px"
            />
          </div>
        ) : null}

        <div className="grid gap-3 lg:grid-cols-3">
          <ActionSummaryCard
            icon={FileSearch}
            title="Проверить договоры"
            description={
              latestMarketYear
                ? `${latestMarketYear.year}: ${formatNumber(Number(latestMarketYear.contractCount))} договоров в выборке`
                : "Открыть список рискованных договоров с сортировкой по оценке"
            }
            meta={
              marketGrowth == null
                ? "По умолчанию первыми идут высокие риски"
                : `Год к году: ${formatSignedPercent(marketGrowth)}`
            }
            action={
              <Button asChild size="sm" variant="outline">
                <Link
                  to="/suspicious-contracts"
                  search={{ sortBy: "score", sortOrder: "desc" }}
                >
                  Договоры
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            }
          />
          <ActionSummaryCard
            icon={Building2}
            title="Разобрать компанию"
            description="Перейти к карточке компании, её индикаторам и связям"
            meta="Подходит после выбора БИН из графа или таблиц"
            action={
              <Button asChild size="sm" variant="outline">
                <Link
                  to="/indicators/company-search"
                  search={{ tab: "indicators" }}
                >
                  Поиск компаний
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            }
          />
          <ActionSummaryCard
            icon={AlertTriangle}
            title="Сигналы к обработке"
            description="Открыть договоры с повышенной оценкой риска"
            meta="Фильтр можно уточнить по региону, БИН и способу закупки"
            action={
              <Button asChild size="sm" variant="outline">
                <Link
                  to="/suspicious-contracts"
                  search={{
                    minScore: "60",
                    sortBy: "score",
                    sortOrder: "desc",
                  }}
                >
                  Риск 60+
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            }
          />
        </div>
      </section>

      <section className="space-y-4">
        <SectionTitle icon={Users} title="Конкуренция в тендерах" />
        <ChartCard
          title="Среднее количество участников по годам"
          description="Сравнение всех тендеров и тендеров без прямых закупок"
          option={buildCompetitionTrendChart(
            competitionAll?.years ?? [],
            competitionCompetitive?.years ?? [],
            showCurrentYear,
            currentYear,
          )}
          height="420px"
          loading={competitionAllLoading || competitionCompetitiveLoading}
        />
        <div className="grid gap-6 lg:grid-cols-2">
          <ChartCard
            title="Распределение по числу участников"
            description="Все тендеры"
            option={buildTenderDistributionPieChart(
              tenderDistAll?.buckets ?? [],
            )}
            height="420px"
            loading={tenderDistAllLoading}
          />
          <ChartCard
            title="Распределение (без прямых закупок)"
            description="Тендеры с конкурентными процедурами"
            option={buildTenderDistributionBarChart(
              tenderDistCompetitive?.buckets ?? [],
            )}
            height="420px"
            loading={tenderDistCompetitiveLoading}
          />
        </div>
      </section>

      <section className="space-y-4">
        <SectionTitle icon={AlertTriangle} title="Тренды индикаторов" />
        <Card>
          <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <CardTitle>Количество индикаторов по годам</CardTitle>
              <CardDescription>
                Динамика выявленных индикаторов риска
              </CardDescription>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <IndicatorTabs
                value={selectedIndicatorType}
                onChange={setSelectedIndicatorType}
              />
              <LabeledSwitch
                id="normalized-indicators"
                checked={showNormalizedIndicators}
                onCheckedChange={setShowNormalizedIndicators}
                label="Нормализованные значения"
              />
              <LabeledSwitch
                id="log-scale-indicators"
                checked={showLogScaleIndicators}
                onCheckedChange={setShowLogScaleIndicators}
                label="Лог. шкала"
              />
            </div>
          </CardHeader>
          <CardContent>
            {yearLoading ? (
              <Skeleton className="h-[450px] w-full" />
            ) : (
              <LegendAwareChart
                option={indicatorYearOption}
                className="h-[450px] w-full"
                defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
              />
            )}
          </CardContent>
        </Card>
        <div className="grid gap-3 lg:grid-cols-2">
          <IndicatorActionCard
            stat={topYearIndicator}
            title="Самый заметный годовой индикатор"
            fallback="Нет данных по выбранному набору индикаторов"
          />
          <ActionSummaryCard
            icon={FileSearch}
            title="Подозрительные договоры"
            description="Сопоставить динамику индикаторов со списком договоров"
            meta="Список открывается с наиболее рискованных записей"
            action={
              <Button asChild size="sm" variant="outline">
                <Link
                  to="/suspicious-contracts"
                  search={{ sortBy: "score", sortOrder: "desc" }}
                >
                  Открыть
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            }
          />
        </div>
      </section>

      <section className="space-y-4">
        <SectionTitle icon={MapPin} title="Региональный анализ" />
        <Card>
          <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <CardTitle>Индикаторы по регионам</CardTitle>
              <CardDescription>
                {showNormalizedRegions
                  ? "Нормализованное распределение для сравнения регионов"
                  : "Общее количество индикаторов в каждом регионе"}
              </CardDescription>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <IndicatorTabs
                value={selectedRegionIndicatorType}
                onChange={setSelectedRegionIndicatorType}
              />
              <LabeledSwitch
                id="normalized-regions"
                checked={showNormalizedRegions}
                onCheckedChange={setShowNormalizedRegions}
                label="Нормализованные значения"
              />
              <LabeledSwitch
                id="log-scale-regions"
                checked={showLogScaleRegions}
                onCheckedChange={setShowLogScaleRegions}
                label="Лог. шкала"
              />
            </div>
          </CardHeader>
          <CardContent>
            {regionLoading ? (
              <Skeleton className="h-[450px] w-full" />
            ) : (
              <LegendAwareChart
                option={regionStackedOption}
                className="h-[450px] w-full"
                defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
              />
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <CardTitle>Тренды по региону</CardTitle>
              <CardDescription>
                {showNormalizedRegionTrends
                  ? "Нормализованная динамика индикаторов"
                  : "Динамика индикаторов в выбранном регионе"}
              </CardDescription>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <IndicatorTabs
                value={selectedTrendsIndicatorType}
                onChange={setSelectedTrendsIndicatorType}
              />
              <LabeledSwitch
                id="normalized-region-trends"
                checked={showNormalizedRegionTrends}
                onCheckedChange={setShowNormalizedRegionTrends}
                label="Нормализованные значения"
              />
              <LabeledSwitch
                id="log-scale-region-trends"
                checked={showLogScaleRegionTrends}
                onCheckedChange={setShowLogScaleRegionTrends}
                label="Лог. шкала"
              />
              <Select
                value={selectedRegionId ?? ""}
                onValueChange={setSelectedRegionId}
              >
                <SelectTrigger className="h-10 w-[260px]">
                  <SelectValue placeholder="Выбрать регион" />
                </SelectTrigger>
                <SelectContent>
                  {regionOptions.map((region) => (
                    <SelectItem
                      key={region.regionId}
                      value={String(region.regionId)}
                    >
                      {region.regionName ||
                        (region.regionId === 0
                          ? "Не отсортированные"
                          : `Регион ${region.regionId}`)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </CardHeader>
          <CardContent>
            {!selectedRegionId ? (
              <div className="flex h-[450px] items-center justify-center rounded-lg bg-slate-950/70 text-lg text-muted-foreground">
                Выберите регион для отображения трендов
              </div>
            ) : regionalTrendsLoading ? (
              <Skeleton className="h-[450px] w-full" />
            ) : (
              <LegendAwareChart
                option={regionalTrendsOption}
                className="h-[450px] w-full"
                defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
              />
            )}
          </CardContent>
        </Card>

        <div className="grid gap-3 lg:grid-cols-2">
          <ActionSummaryCard
            icon={MapPin}
            title="Регион с максимумом сигналов"
            description={
              topRegion
                ? `${topRegion.name}: ${formatNumber(topRegion.total)} индикаторов`
                : "Нет данных по выбранному набору региональных индикаторов"
            }
            meta="Открыть договоры с фильтром по региону"
            action={
              topRegion ? (
                <Button asChild size="sm" variant="outline">
                  <Link
                    to="/suspicious-contracts"
                    search={{
                      regionId: topRegion.regionId,
                      sortBy: "score",
                      sortOrder: "desc",
                    }}
                  >
                    Договоры региона
                    <ArrowRight className="h-4 w-4" />
                  </Link>
                </Button>
              ) : null
            }
          />
          <IndicatorActionCard
            stat={topRegionalTrend}
            title={
              selectedRegionName
                ? `Активный индикатор: ${selectedRegionName}`
                : "Активный индикатор региона"
            }
            fallback="Выберите регион, чтобы увидеть действие по тренду"
          />
        </div>
      </section>

      <section className="space-y-4">
        <div className="flex items-center justify-between gap-3">
          <SectionTitle icon={FileText} title="Способы закупки" />
          <Popover>
            <PopoverTrigger asChild>
              <Button variant="outline" size="sm" className="h-10">
                Способы закупки
                <Badge
                  variant={
                    selectedMethodsCount === allTradeMethods.length
                      ? "default"
                      : "secondary"
                  }
                  className="ml-2"
                >
                  {methodBadgeText}
                </Badge>
              </Button>
            </PopoverTrigger>
            <PopoverContent className="w-80 p-0" align="end">
              <div className="flex items-center justify-between border-b p-3">
                <span className="text-sm font-medium">Выберите способы</span>
                <div className="flex gap-1">
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-7 px-2 text-xs"
                    onClick={() =>
                      setSelectedMethods(
                        Object.fromEntries(
                          allTradeMethods.map((method) => [method, true]),
                        ),
                      )
                    }
                  >
                    Все
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-7 px-2 text-xs"
                    onClick={() =>
                      setSelectedMethods(
                        Object.fromEntries(
                          allTradeMethods.map((method) => [method, false]),
                        ),
                      )
                    }
                  >
                    Очистить
                  </Button>
                </div>
              </div>
              <div className="max-h-[300px] overflow-y-auto p-2">
                {allTradeMethods.map((method) => (
                  <label
                    key={method}
                    className="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 hover:bg-muted"
                  >
                    <Checkbox
                      checked={Boolean(selectedMethods[method])}
                      onCheckedChange={() =>
                        setSelectedMethods((prev) => ({
                          ...prev,
                          [method]: !prev[method],
                        }))
                      }
                    />
                    <span
                      className="h-3 w-3 shrink-0 rounded-sm"
                      style={{
                        backgroundColor:
                          methodColorMap.get(method) ?? CHART_COLORS.gray,
                      }}
                    />
                    <span className="truncate text-sm">{method}</span>
                  </label>
                ))}
              </div>
            </PopoverContent>
          </Popover>
        </div>

        <div className="grid gap-6 lg:grid-cols-2">
          <ChartCard
            title="Партнерства по способам закупки"
            description="Распределение партнерств по годам и способам"
            option={buildTradeMethodStackedBarChart(
              filteredTradeMethods,
              methodColorMap,
              showCurrentYear,
              currentYear,
            )}
            height="400px"
            loading={tradeLoading}
          />
          <ChartCard
            title="Доля способов закупки"
            description="Процентное соотношение по годам"
            option={buildTradeMethodAreaChart(
              filteredTradeMethods,
              methodColorMap,
              showCurrentYear,
              currentYear,
            )}
            height="400px"
            loading={tradeLoading}
          />
        </div>

        <div className="grid gap-3 lg:grid-cols-2">
          <ActionSummaryCard
            icon={FileText}
            title="Способ закупки с максимумом"
            description={
              topTradeMethod
                ? `${topTradeMethod.tradeMethod}: ${formatNumber(topTradeMethod.count)} сигналов`
                : "Выберите хотя бы один способ закупки"
            }
            meta={
              topTradeMethod
                ? `Пик: ${topTradeMethod.year} год`
                : "Фильтр выше управляет этим действием"
            }
            action={
              topTradeMethod ? (
                <Button asChild size="sm" variant="outline">
                  <Link
                    to="/suspicious-contracts"
                    search={{
                      faktTradeMethod: topTradeMethod.tradeMethod,
                      sortBy: "score",
                      sortOrder: "desc",
                    }}
                  >
                    Договоры
                    <ArrowRight className="h-4 w-4" />
                  </Link>
                </Button>
              ) : null
            }
          />
          <ActionSummaryCard
            icon={Users}
            title="Совместные участники"
            description="Перейти к списку пар и групп с частыми совместными участиями"
            meta="Используйте годовой фильтр в индикаторе для сверки с графиком"
            action={
              <Button asChild size="sm" variant="outline">
                <Link
                  to="/indicators/joint-bidders"
                  search={
                    cobiddersActionYear ? { year: cobiddersActionYear } : {}
                  }
                >
                  Открыть
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            }
          />
        </div>
      </section>

      <section className="space-y-4">
        <h3 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Статусы индикаторов
        </h3>
        <ChartCard
          title="Распределение по статусам"
          description="Текущее состояние обработки индикаторов"
          option={buildStatusDistChart(statusDist?.byIndicators ?? [])}
          height="360px"
          loading={statusLoading}
        />
        <ActionSummaryCard
          icon={AlertTriangle}
          title="Очередь обработки"
          description={
            statusAction
              ? `${statusAction.label}: ${formatNumber(statusAction.pending)} на рассмотрении или в работе`
              : "Нет активных индикаторов в очереди"
          }
          meta="Открыть соответствующий список с фильтром статуса"
          action={
            statusAction ? (
              <Button asChild size="sm" variant="outline">
                <Link
                  to={statusAction.route}
                  search={{ status: statusAction.status }}
                >
                  К списку
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            ) : null
          }
        />
      </section>

      <section className="space-y-4">
        <h3 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Совместные участники высокого риска
        </h3>
        <ChartCard
          title="Группы по годам"
          description="Число групп совместных участников"
          option={buildCobiddersChart(
            cobidders?.years ?? [],
            showCurrentYear,
            currentYear,
          )}
          height="320px"
          loading={cobiddersLoading}
        />
        <ActionSummaryCard
          icon={Users}
          title="Детализация групп"
          description="Перейти от годового графика к строкам индикатора совместных участников"
          meta={
            cobiddersActionYear
              ? `Год: ${cobiddersActionYear}`
              : "Год будет выбран в списке вручную"
          }
          action={
            <Button asChild size="sm" variant="outline">
              <Link
                to="/indicators/joint-bidders"
                search={
                  cobiddersActionYear ? { year: cobiddersActionYear } : {}
                }
              >
                Открыть группы
                <ArrowRight className="h-4 w-4" />
              </Link>
            </Button>
          }
        />
      </section>

      <CompanyGraphSection />
    </div>
  );
}

function SectionTitle({
  icon: Icon,
  title,
}: {
  icon: typeof TrendingUp;
  title: string;
}) {
  return (
    <div className="flex items-center gap-2">
      <Icon className="h-5 w-5 text-primary" />
      <h2 className="text-lg font-semibold">{title}</h2>
    </div>
  );
}

function ActionSummaryCard({
  icon: Icon,
  title,
  description,
  meta,
  action,
}: {
  icon: typeof TrendingUp;
  title: string;
  description: string;
  meta: string;
  action?: ReactNode;
}) {
  return (
    <Card size="sm" className="rounded-lg">
      <CardHeader className="gap-2">
        <div className="flex min-w-0 items-start gap-3">
          <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-secondary text-foreground">
            <Icon className="size-4" />
          </div>
          <div className="min-w-0 space-y-1">
            <CardTitle className="text-sm">{title}</CardTitle>
            <CardDescription className="line-clamp-2">
              {description}
            </CardDescription>
          </div>
        </div>
        {action ? <CardAction>{action}</CardAction> : null}
      </CardHeader>
      <CardContent className="pt-0">
        <p className="text-xs text-muted-foreground">{meta}</p>
      </CardContent>
    </Card>
  );
}

function IndicatorActionCard({
  stat,
  title,
  fallback,
}: {
  stat: TopIndicatorYearStat | undefined;
  title: string;
  fallback: string;
}) {
  return (
    <ActionSummaryCard
      icon={AlertTriangle}
      title={title}
      description={
        stat
          ? `${stat.label}: ${formatNumber(stat.count)} сигналов за ${stat.year} год`
          : fallback
      }
      meta={
        stat
          ? "Открыть список индикатора с фильтром по году"
          : "Данные появятся после загрузки графика"
      }
      action={
        stat ? (
          <Button asChild size="sm" variant="outline">
            <Link to={stat.route} search={{ year: stat.year }}>
              К индикатору
              <ArrowRight className="h-4 w-4" />
            </Link>
          </Button>
        ) : null
      }
    />
  );
}

function IndicatorTabs({
  value,
  onChange,
}: {
  value: IndicatorType;
  onChange: (value: IndicatorType) => void;
}) {
  return (
    <Tabs
      value={value}
      onValueChange={(next) => onChange(next as IndicatorType)}
    >
      <TabsList className="h-9">
        <TabsTrigger value="all" className="px-3 text-xs">
          Все
        </TabsTrigger>
        <TabsTrigger value="main" className="px-3 text-xs">
          Количественные
        </TabsTrigger>
        <TabsTrigger value="partnership" className="px-3 text-xs">
          Партнерские
        </TabsTrigger>
      </TabsList>
    </Tabs>
  );
}

function LabeledSwitch({
  id,
  checked,
  onCheckedChange,
  label,
}: {
  id: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  label: string;
}) {
  return (
    <div className="flex items-center gap-2">
      <Switch id={id} checked={checked} onCheckedChange={onCheckedChange} />
      <Label htmlFor={id} className="cursor-pointer text-sm">
        {label}
      </Label>
    </div>
  );
}

function ChartCard({
  title,
  description,
  option,
  height,
  loading,
  defaultHiddenNames,
}: {
  title: string;
  description: string;
  option: echarts.EChartsOption;
  height: string;
  loading?: boolean;
  defaultHiddenNames?: readonly string[];
}) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle>{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent>
        {loading ? (
          <Skeleton className="w-full rounded-lg" style={{ height }} />
        ) : (
          <LegendAwareChart
            option={option}
            className="w-full"
            style={{ height }}
            defaultHiddenNames={defaultHiddenNames}
          />
        )}
      </CardContent>
    </Card>
  );
}

function LegendAwareChart({
  option,
  className,
  style,
  defaultHiddenNames = EMPTY_DEFAULT_HIDDEN_NAMES,
}: {
  option: echarts.EChartsOption;
  className?: string;
  style?: CSSProperties;
  defaultHiddenNames?: readonly string[];
}) {
  const legendItems = getLegendItems(option, (index) =>
    generateDistinctColor(index, 12),
  );
  const [hiddenNames, setHiddenNames] = useState<Set<string>>(new Set());
  const appliedDefaultHiddenNames = useRef<Set<string>>(new Set());

  useEffect(() => {
    const names = new Set(legendItems.map((item) => item.name));
    const defaultsToHide = legendItems
      .map((item) => item.name)
      .filter(
        (name) =>
          isDefaultHiddenLegendName(name, defaultHiddenNames) &&
          !appliedDefaultHiddenNames.current.has(name),
      );
    defaultsToHide.forEach((name) =>
      appliedDefaultHiddenNames.current.add(name),
    );

    setHiddenNames((prev) => {
      const next = new Set(Array.from(prev).filter((name) => names.has(name)));
      defaultsToHide.forEach((name) => next.add(name));
      if (
        next.size === prev.size &&
        Array.from(next).every((name) => prev.has(name))
      ) {
        return prev;
      }
      return next;
    });
  }, [defaultHiddenNames, legendItems]);

  return (
    <>
      {legendItems.length > 0 ? (
        <WrappedChartLegend
          items={legendItems}
          hiddenNames={hiddenNames}
          onToggle={(name) => {
            setHiddenNames((prev) => {
              const next = new Set(prev);
              if (next.has(name)) {
                next.delete(name);
              } else {
                next.add(name);
              }
              return next;
            });
          }}
        />
      ) : null}
      <EChart
        option={applyLegendSelection(option, hiddenNames)}
        className={className}
        style={style}
      />
    </>
  );
}

function isDefaultHiddenLegendName(
  name: string,
  defaultHiddenNames: readonly string[],
) {
  const normalizedName = normalizeLegendName(name);
  return defaultHiddenNames.some(
    (defaultName) => normalizeLegendName(defaultName) === normalizedName,
  );
}

function normalizeLegendName(name: string) {
  return name.trim().toLowerCase();
}

function EChart({
  option,
  className,
  style,
}: {
  option: echarts.EChartsOption;
  className?: string;
  style?: CSSProperties;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const chartRef = useRef<echarts.ECharts | null>(null);

  useEffect(() => {
    if (!ref.current) return;
    if (!chartRef.current) {
      chartRef.current = echarts.init(ref.current, undefined, {
        renderer: "canvas",
      });
    }
    chartRef.current.setOption(option, true);
  }, [option]);

  useEffect(() => {
    const observer = new ResizeObserver(() => chartRef.current?.resize());
    if (ref.current) observer.observe(ref.current);
    return () => {
      observer.disconnect();
      chartRef.current?.dispose();
      chartRef.current = null;
    };
  }, []);

  return <div ref={ref} className={className} style={style} />;
}

function getChartBaseOption(): echarts.EChartsOption {
  return {
    backgroundColor: "transparent",
    animationDuration: 300,
    textStyle: {
      color: AXIS_COLOR,
      fontFamily: "inherit",
    },
    tooltip: {
      backgroundColor: TOOLTIP_BG,
      borderColor: TOOLTIP_BORDER,
      textStyle: { color: "#f8fafc" },
    },
    legend: {
      textStyle: { color: AXIS_COLOR, fontSize: 12 },
      icon: "roundRect",
      itemGap: 16,
      pageTextStyle: { color: AXIS_COLOR },
    },
    grid: {
      left: "3%",
      right: "4%",
      bottom: "15%",
      containLabel: true,
    },
  };
}

function categoryAxis(
  data: Array<number | string>,
  extra: Record<string, unknown> = {},
) {
  return {
    type: "category",
    data,
    axisLine: { lineStyle: { color: AXIS_COLOR } },
    axisLabel: { color: AXIS_COLOR, fontSize: 11 },
    axisTick: { show: false },
    splitLine: { show: false },
    ...extra,
  } as echarts.XAXisComponentOption;
}

function valueAxis(extra: Record<string, unknown> = {}) {
  return {
    type: "value",
    axisLine: { show: false },
    axisLabel: { color: AXIS_COLOR, fontSize: 11 },
    axisTick: { show: false },
    splitLine: { lineStyle: { color: SPLIT_LINE_COLOR } },
    ...extra,
  } as echarts.YAXisComponentOption;
}

function buildMarketGrowthChart(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const sorted = filterYearSeries(years, showCurrentYear, currentYear).sort(
    (a, b) => a.year - b.year,
  );

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    legend: {
      ...getChartBaseOption().legend,
      data: ["Договоры", "Поставщики", "Заказчики"],
      bottom: 0,
    },
    xAxis: categoryAxis(sorted.map((item) => item.year)),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: [
      {
        name: "Договоры",
        type: "bar",
        barMaxWidth: 54,
        itemStyle: { color: SEMANTIC_COLORS.contracts },
        data: sorted.map((item) => Number(item.contractCount)),
      },
      {
        name: "Поставщики",
        type: "bar",
        barMaxWidth: 18,
        itemStyle: { color: SEMANTIC_COLORS.suppliers },
        data: sorted.map((item) => Number(item.uniqueSuppliers)),
      },
      {
        name: "Заказчики",
        type: "bar",
        barMaxWidth: 18,
        itemStyle: { color: SEMANTIC_COLORS.customers },
        data: sorted.map((item) => Number(item.uniqueCustomers)),
      },
    ],
  };
}

function buildCumulativeMarketChart(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const sorted = filterYearSeries(years, showCurrentYear, currentYear).sort(
    (a, b) => a.year - b.year,
  );
  let contracts = 0;
  let suppliers = 0;
  let customers = 0;

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
    },
    legend: {
      ...getChartBaseOption().legend,
      data: [
        {
          name: "Договоры (накопл.)",
          itemStyle: { color: SEMANTIC_COLORS.contracts },
        },
        {
          name: "Поставщики (накопл.)",
          itemStyle: { color: SEMANTIC_COLORS.suppliers },
        },
        {
          name: "Заказчики (накопл.)",
          itemStyle: { color: SEMANTIC_COLORS.customers },
        },
      ],
      bottom: 0,
      type: "scroll",
    },
    xAxis: categoryAxis(
      sorted.map((item) => item.year),
      {
        boundaryGap: false,
      },
    ),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: [
      {
        name: "Договоры (накопл.)",
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 8,
        lineStyle: { width: 3, color: SEMANTIC_COLORS.contracts },
        itemStyle: {
          color: "#f8fafc",
          borderColor: SEMANTIC_COLORS.contracts,
          borderWidth: 3,
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: "rgba(59,130,246,0.22)" },
            { offset: 1, color: "rgba(59,130,246,0.03)" },
          ]),
        },
        data: sorted.map((item) => {
          contracts += Number(item.contractCount);
          return contracts;
        }),
      },
      {
        name: "Поставщики (накопл.)",
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 8,
        lineStyle: { width: 3, color: SEMANTIC_COLORS.suppliers },
        itemStyle: {
          color: "#f8fafc",
          borderColor: SEMANTIC_COLORS.suppliers,
          borderWidth: 3,
        },
        data: sorted.map((item) => {
          suppliers += Number(item.uniqueSuppliers);
          return suppliers;
        }),
      },
      {
        name: "Заказчики (накопл.)",
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 8,
        lineStyle: { width: 3, color: SEMANTIC_COLORS.customers },
        itemStyle: {
          color: "#f8fafc",
          borderColor: SEMANTIC_COLORS.customers,
          borderWidth: 3,
        },
        data: sorted.map((item) => {
          customers += Number(item.uniqueCustomers);
          return customers;
        }),
      },
    ],
  };
}

function buildCompetitionTrendChart(
  allYears: { year: number; avgParticipants: number }[],
  competitiveYears: { year: number; avgParticipants: number }[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const allSeries = filterYearSeries(allYears, showCurrentYear, currentYear);
  const competitiveSeries = filterYearSeries(
    competitiveYears,
    showCurrentYear,
    currentYear,
  );

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
    },
    legend: {
      ...getChartBaseOption().legend,
      data: ["Все тендеры", "Без прямых закупок"],
      bottom: 0,
    },
    grid: { ...getChartBaseOption().grid, top: 24, bottom: "14%" },
    xAxis: categoryAxis(
      allSeries.map((item) => item.year),
      {
        boundaryGap: false,
      },
    ),
    yAxis: valueAxis(),
    series: [
      {
        name: "Все тендеры",
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 9,
        lineStyle: { width: 3, color: SEMANTIC_COLORS.allTenders },
        itemStyle: { color: SEMANTIC_COLORS.allTenders },
        data: allSeries.map((item) => Number(item.avgParticipants.toFixed(2))),
      },
      {
        name: "Без прямых закупок",
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 9,
        lineStyle: { width: 3, color: SEMANTIC_COLORS.competitiveTenders },
        itemStyle: { color: SEMANTIC_COLORS.competitiveTenders },
        data: competitiveSeries.map((item) =>
          Number(item.avgParticipants.toFixed(2)),
        ),
      },
    ],
  };
}

function buildTenderDistributionPieChart(
  buckets: ParticipantCountBucket[],
): echarts.EChartsOption {
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "item",
      formatter: "{b}: {c} ({d}%)",
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
    },
    series: [
      {
        name: "Распределение",
        type: "pie",
        radius: ["40%", "68%"],
        center: ["50%", "45%"],
        avoidLabelOverlap: false,
        label: { show: false },
        labelLine: { show: false },
        itemStyle: {
          borderRadius: 4,
          borderColor: "#fff",
          borderWidth: 2,
        },
        data: buckets.map((bucket, index) => ({
          name: `${bucket.label || bucket.participantCount} участн.`,
          value: Number(bucket.tenderCount),
          itemStyle: {
            color: CATEGORICAL_COLORS[index % CATEGORICAL_COLORS.length],
          },
        })),
      },
    ],
  };
}

function buildTenderDistributionBarChart(
  buckets: ParticipantCountBucket[],
): echarts.EChartsOption {
  const labels = buckets.map(
    (bucket) => `${bucket.label || bucket.participantCount} участн.`,
  );
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    grid: { ...getChartBaseOption().grid, bottom: "8%" },
    xAxis: categoryAxis(labels, {
      axisLabel: { color: AXIS_COLOR, interval: 1 },
    }),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: [
      {
        type: "bar",
        barMaxWidth: 56,
        data: buckets.map((bucket, index) => ({
          value: Number(bucket.tenderCount),
          itemStyle: {
            color: CATEGORICAL_COLORS[index % CATEGORICAL_COLORS.length],
          },
        })),
      },
    ],
  };
}

function buildIndicatorYearChart(
  indicators: IndicatorYearData[],
  marketYears: MarketYearStats[],
  indicatorType: IndicatorType,
  showNormalized: boolean,
  showLogScale: boolean,
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const allowedIndicators = getAllowedIndicators(indicatorType);
  const filteredIndicators = indicators
    .filter((item) => allowedIndicators.includes(item.indicator))
    .sort(
      (left, right) =>
        allowedIndicators.indexOf(left.indicator) -
        allowedIndicators.indexOf(right.indicator),
    );
  const bases = getNormalizationBasesFromMarketYears(marketYears);
  const years = getAllYears(filteredIndicators).filter(
    (year) => showCurrentYear || year !== currentYear,
  );

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
      data: filteredIndicators.map((item) => item.label || item.indicator),
    },
    xAxis: categoryAxis(years, { boundaryGap: false }),
    yAxis: valueAxis({
      type: showLogScale ? "log" : "value",
      name: showNormalized ? "Нормализовано" : undefined,
      nameLocation: "middle",
      nameGap: 50,
      min: showLogScale && !showNormalized ? 1 : undefined,
      axisLabel: {
        color: AXIS_COLOR,
        formatter: (value: number) =>
          showNormalized ? String(value) : formatCompactAxis(value),
      },
    }),
    series: filteredIndicators.map((indicator) => ({
      name: indicator.label || indicator.indicator,
      type: "line",
      smooth: true,
      symbol: "circle",
      symbolSize: 7,
      lineStyle: {
        width: 3,
        color: getIndicatorColor(indicator.indicator),
      },
      itemStyle: {
        color: getIndicatorColor(indicator.indicator),
      },
      data: years.map((year) =>
        getIndicatorValue(indicator, year, bases, showNormalized, showLogScale),
      ),
    })),
  };
}

function buildRegionStackedChart(
  regions: RegionIndicatorData[],
  indicatorType: IndicatorType,
  showNormalized: boolean,
  showLogScale: boolean,
): echarts.EChartsOption {
  const allowedIndicators = getAllowedIndicators(indicatorType);
  const indicators = Array.from(
    new Set(
      regions.flatMap((region) =>
        region.indicators
          .filter((indicator) =>
            allowedIndicators.includes(indicator.indicator),
          )
          .map((indicator) => indicator.indicator),
      ),
    ),
  );

  const sortedRegions = [...regions].sort((left, right) => {
    const leftTotal = sumRegionIndicatorValues(
      left,
      indicators,
      showNormalized,
    );
    const rightTotal = sumRegionIndicatorValues(
      right,
      indicators,
      showNormalized,
    );
    return rightTotal - leftTotal;
  });

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
      data: indicators.map((indicator) =>
        getIndicatorLabelFromRegions(indicator, regions),
      ),
    },
    xAxis: categoryAxis(
      sortedRegions.map(
        (region) =>
          region.regionName ||
          (region.regionId === 0 ? "Не отсортированные" : `${region.regionId}`),
      ),
      {
        axisLabel: {
          color: AXIS_COLOR,
          rotate: 45,
          interval: 0,
        },
      },
    ),
    yAxis: valueAxis({
      type: showLogScale ? "log" : "value",
      name: showNormalized ? "Нормализовано" : undefined,
      nameLocation: "middle",
      nameGap: 55,
      min: showLogScale && !showNormalized ? 1 : undefined,
      axisLabel: {
        color: AXIS_COLOR,
        formatter: (value: number) =>
          showNormalized ? String(value) : formatCompactAxis(value),
      },
    }),
    series: indicators.map((indicator) => ({
      name: getIndicatorLabelFromRegions(indicator, regions),
      type: "bar",
      stack: "total",
      emphasis: { focus: "series" },
      itemStyle: { color: getIndicatorColor(indicator) },
      data: sortedRegions.map((region) => {
        const entry = region.indicators.find(
          (item) => item.indicator === indicator,
        );
        const count = Number(entry?.count ?? 0);
        if (!showNormalized) return showLogScale && count === 0 ? null : count;
        const base = getNormalizationBaseForRegion(
          region,
          getNormalizationBaseForIndicator(indicator),
        );
        if (!base) return null;
        const normalized = Number(((count / base) * 1000).toFixed(2));
        return showLogScale && normalized === 0 ? null : normalized;
      }),
    })),
  };
}

function buildRegionalTrendsChart(
  indicators: IndicatorYearData[],
  contracts10mByYears: YearCount[],
  directContractsByYears: YearCount[],
  items100kByYears: YearCount[],
  uniquePairsByYears: YearCount[],
  indicatorType: IndicatorType,
  showNormalized: boolean,
  showLogScale: boolean,
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const allowedIndicators = getAllowedIndicators(indicatorType);
  const filteredIndicators = indicators
    .filter((indicator) => allowedIndicators.includes(indicator.indicator))
    .sort(
      (left, right) =>
        allowedIndicators.indexOf(left.indicator) -
        allowedIndicators.indexOf(right.indicator),
    );
  const bases = {
    contracts10m: toYearMap(contracts10mByYears),
    direct: toYearMap(directContractsByYears),
    items100k: toYearMap(items100kByYears),
    uniquePairs: toYearMap(uniquePairsByYears),
  };
  const years = getAllYears(filteredIndicators).filter(
    (year) => showCurrentYear || year !== currentYear,
  );

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
      data: filteredIndicators.map(
        (indicator) => indicator.label || indicator.indicator,
      ),
    },
    xAxis: categoryAxis(years, { boundaryGap: false }),
    yAxis: valueAxis({
      type: showLogScale ? "log" : "value",
      name: showNormalized ? "Нормализовано" : undefined,
      nameLocation: "middle",
      nameGap: 50,
      min: showLogScale && !showNormalized ? 1 : undefined,
    }),
    series: filteredIndicators.map((indicator) => ({
      name: indicator.label || indicator.indicator,
      type: "line",
      smooth: true,
      symbol: "circle",
      symbolSize: 7,
      lineStyle: {
        width: 3,
        color: getIndicatorColor(indicator.indicator),
      },
      itemStyle: {
        color: getIndicatorColor(indicator.indicator),
      },
      data: years.map((year) =>
        getIndicatorValue(indicator, year, bases, showNormalized, showLogScale),
      ),
    })),
  };
}

function buildTradeMethodStackedBarChart(
  methods: TradeMethodData[],
  colorMap: Map<string, string>,
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const years = getTradeMethodYears(methods, showCurrentYear, currentYear);
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
      confine: true,
      appendToBody: true,
      formatter: (params: unknown) => formatTradeMethodTooltip(params, false),
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
      data: methods.map((method) => method.tradeMethod),
    },
    xAxis: categoryAxis(years),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: methods.map((method, index) => ({
      name: method.tradeMethod || `Способ ${index + 1}`,
      type: "bar",
      stack: "total",
      emphasis: { focus: "series" },
      itemStyle: {
        color:
          colorMap.get(method.tradeMethod || "") ??
          generateDistinctColor(index, methods.length),
      },
      data: years.map((year) => {
        const value = method.years.find((item) => item.year === year)?.count;
        return Number(value ?? 0);
      }),
    })),
  };
}

function buildTradeMethodAreaChart(
  methods: TradeMethodData[],
  colorMap: Map<string, string>,
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const years = getTradeMethodYears(methods, showCurrentYear, currentYear);
  const totals = new Map<number, number>();
  years.forEach((year) => {
    totals.set(
      year,
      methods.reduce((sum, method) => {
        const value = method.years.find((item) => item.year === year)?.count;
        return sum + Number(value ?? 0);
      }, 0),
    );
  });

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "cross" },
      confine: true,
      appendToBody: true,
      formatter: (params: unknown) => formatTradeMethodTooltip(params, true),
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
      data: methods.map((method) => method.tradeMethod),
    },
    xAxis: categoryAxis(years, { boundaryGap: false }),
    yAxis: valueAxis({
      max: 100,
      axisLabel: { color: AXIS_COLOR, formatter: "{value}%" },
    }),
    series: methods.map((method, index) => ({
      name: method.tradeMethod || `Способ ${index + 1}`,
      type: "line",
      stack: "Total",
      areaStyle: {},
      emphasis: { focus: "series" },
      lineStyle: {
        width: 2,
        color:
          colorMap.get(method.tradeMethod || "") ??
          generateDistinctColor(index, methods.length),
      },
      itemStyle: {
        color:
          colorMap.get(method.tradeMethod || "") ??
          generateDistinctColor(index, methods.length),
      },
      data: years.map((year) => {
        const count = Number(
          method.years.find((item) => item.year === year)?.count ?? 0,
        );
        const total = totals.get(year) || 1;
        return Number(((count / total) * 100).toFixed(2));
      }),
    })),
  };
}

function buildStatusDistChart(
  indicators: IndicatorStatusCounts[],
): echarts.EChartsOption {
  const statusTotals = indicators.reduce(
    (acc, indicator) => {
      acc[0].value += Number(indicator.pending ?? 0);
      acc[1].value += Number(indicator.inProgress ?? 0);
      acc[2].value += Number(indicator.resolved ?? 0);
      acc[3].value += Number(indicator.rejected ?? 0);
      return acc;
    },
    [
      {
        name: "На рассмотрении",
        value: 0,
        itemStyle: { color: CHART_COLORS.amber },
      },
      { name: "В работе", value: 0, itemStyle: { color: CHART_COLORS.blue } },
      { name: "Решено", value: 0, itemStyle: { color: CHART_COLORS.green } },
      { name: "Отклонено", value: 0, itemStyle: { color: CHART_COLORS.red } },
    ],
  );

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "item",
      formatter: "{b}: {c} ({d}%)",
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
    },
    series: [
      {
        type: "pie",
        radius: ["35%", "65%"],
        center: ["50%", "42%"],
        label: { show: false },
        data: statusTotals,
      },
    ],
  };
}

function buildCobiddersChart(
  years: HighRiskYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const filtered = filterYearSeries(years, showCurrentYear, currentYear).sort(
    (a, b) => a.year - b.year,
  );
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    xAxis: categoryAxis(filtered.map((item) => item.year)),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: [
      {
        type: "bar",
        barMaxWidth: 56,
        itemStyle: { color: CHART_COLORS.gray },
        data: filtered.map((item) => Number(item.pairCount)),
      },
    ],
  };
}

type TopIndicatorYearStat = {
  indicator: string;
  label: string;
  route: IndicatorRoute;
  year: number;
  count: number;
};

function getLatestMarketYear(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return filterYearSeries(years, showCurrentYear, currentYear).sort(
    (left, right) => right.year - left.year,
  )[0];
}

function getMarketGrowth(years: MarketYearStats[], year: number) {
  const sorted = [...years].sort((left, right) => left.year - right.year);
  const current = sorted.find((item) => item.year === year);
  const previous = sorted
    .filter((item) => item.year < year)
    .sort((left, right) => right.year - left.year)[0];
  if (!current || !previous) return undefined;
  const previousCount = Number(previous.contractCount);
  if (!previousCount) return undefined;
  return (
    ((Number(current.contractCount) - previousCount) / previousCount) * 100
  );
}

function getTopIndicatorYearStat(
  indicators: IndicatorYearData[],
  indicatorType: IndicatorType,
  showCurrentYear: boolean,
  currentYear: number,
): TopIndicatorYearStat | undefined {
  const allowedIndicators = getAllowedIndicators(indicatorType);
  const filtered = indicators.filter(
    (indicator) =>
      allowedIndicators.includes(indicator.indicator) &&
      INDICATOR_ROUTES[indicator.indicator],
  );
  const years = getAllYears(filtered).filter(
    (year) => showCurrentYear || year !== currentYear,
  );
  const latestYear = years.at(-1);
  if (!latestYear) return undefined;

  return filtered
    .map((indicator) => ({
      indicator: indicator.indicator,
      label: getIndicatorLabel(indicator.indicator, indicator.label),
      route: INDICATOR_ROUTES[indicator.indicator],
      year: latestYear,
      count: Number(
        indicator.years.find((item) => item.year === latestYear)?.count ?? 0,
      ),
    }))
    .sort((left, right) => right.count - left.count)[0];
}

function getTopRegion(
  regions: RegionIndicatorData[],
  indicatorType: IndicatorType,
) {
  const allowedIndicators = getAllowedIndicators(indicatorType);
  return regions
    .map((region) => ({
      regionId: region.regionId,
      name: getRegionDisplayName(region),
      total: region.indicators
        .filter((indicator) => allowedIndicators.includes(indicator.indicator))
        .reduce((sum, indicator) => sum + Number(indicator.count ?? 0), 0),
    }))
    .filter((region) => region.total > 0)
    .sort((left, right) => right.total - left.total)[0];
}

function getTopTradeMethod(
  methods: TradeMethodData[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return methods
    .flatMap((method) =>
      filterYearSeries(method.years, showCurrentYear, currentYear).map(
        (year) => ({
          tradeMethod: method.tradeMethod,
          year: year.year,
          count: Number(year.count ?? 0),
        }),
      ),
    )
    .filter((item) => item.tradeMethod && item.count > 0)
    .sort((left, right) => right.count - left.count)[0];
}

function getStatusAction(indicators: IndicatorStatusCounts[]) {
  return indicators
    .map((indicator) => {
      const inProgress = Number(indicator.inProgress ?? 0);
      const pending = Number(indicator.pending ?? 0);
      return {
        label: getIndicatorLabel(indicator.indicator, indicator.label),
        route: INDICATOR_ROUTES[indicator.indicator],
        pending: pending + inProgress,
        status:
          inProgress >= pending
            ? IndicatorStatus.IN_PROGRESS
            : IndicatorStatus.IN_REVIEW,
      };
    })
    .filter((indicator) => indicator.route && indicator.pending > 0)
    .sort((left, right) => right.pending - left.pending)[0];
}

function getLatestCobiddersYear(
  years: HighRiskYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return filterYearSeries(years, showCurrentYear, currentYear)
    .filter((year) => Number(year.pairCount ?? 0) > 0)
    .sort((left, right) => right.year - left.year)[0]?.year;
}

function getRegionName(regions: RegionIndicatorData[], regionId: number) {
  const region = regions.find((item) => item.regionId === regionId);
  return region ? getRegionDisplayName(region) : undefined;
}

function getRegionDisplayName(region: RegionIndicatorData) {
  return (
    region.regionName ||
    (region.regionId === 0 ? "Не отсортированные" : `Регион ${region.regionId}`)
  );
}

function getIndicatorLabel(indicator: string, label?: string) {
  return label || INDICATOR_FALLBACK_LABELS[indicator] || indicator;
}

function formatSignedPercent(value: number) {
  const formatted = `${Math.abs(value).toFixed(1)}%`;
  if (value > 0) return `+${formatted}`;
  if (value < 0) return `-${formatted}`;
  return "0%";
}

function sumYearCounts(
  years: YearCount[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return filterYearSeries(years, showCurrentYear, currentYear).reduce(
    (sum, item) => sum + Number(item.count ?? 0),
    0,
  );
}

function getTradeMethodYears(
  methods: TradeMethodData[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return Array.from(
    new Set(methods.flatMap((method) => method.years.map((year) => year.year))),
  )
    .sort((left, right) => left - right)
    .filter((year) => showCurrentYear || year !== currentYear);
}

function filterYearSeries<T extends { year: number }>(
  items: T[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return showCurrentYear
    ? items
    : items.filter((item) => item.year !== currentYear);
}

function getAllYears(indicators: IndicatorYearData[]) {
  return Array.from(
    new Set(
      indicators.flatMap((indicator) =>
        indicator.years.map((year) => year.year),
      ),
    ),
  ).sort((left, right) => left - right);
}

function getAllowedIndicators(indicatorType: IndicatorType) {
  if (indicatorType === "all") {
    return [...MAIN_INDICATORS, ...PARTNERSHIP_INDICATORS];
  }
  return indicatorType === "main" ? MAIN_INDICATORS : PARTNERSHIP_INDICATORS;
}

function getIndicatorColor(indicator: string) {
  return INDICATOR_COLORS[indicator] ?? CHART_COLORS.blue;
}

function getNormalizationBaseForIndicator(
  indicator: string,
): "contracts10m" | "direct" | "items100k" | "uniquePairs" {
  switch (indicator) {
    case "CONTRACT_FRAGMENTATION":
      return "direct";
    case "ANOMALOUS_PRICES":
      return "items100k";
    case "PARTNERSHIP_INTENSITY":
    case "JOINT_BIDDERS":
      return "uniquePairs";
    default:
      return "contracts10m";
  }
}

function getNormalizationBasesFromMarketYears(marketYears: MarketYearStats[]) {
  return {
    contracts10m: new Map(
      marketYears.map((year) => [
        year.year,
        Number(year.contracts10mCount ?? 0),
      ]),
    ),
    direct: new Map(
      marketYears.map((year) => [
        year.year,
        Number(year.directContractsCount ?? 0),
      ]),
    ),
    items100k: new Map(
      marketYears.map((year) => [year.year, Number(year.items100kCount ?? 0)]),
    ),
    uniquePairs: new Map(
      marketYears.map((year) => [
        year.year,
        Number(year.uniquePairsCount ?? 0),
      ]),
    ),
  };
}

function toYearMap(years: YearCount[]) {
  return new Map(years.map((year) => [year.year, Number(year.count ?? 0)]));
}

function getIndicatorValue(
  indicator: IndicatorYearData,
  year: number,
  bases: {
    contracts10m: Map<number, number>;
    direct: Map<number, number>;
    items100k: Map<number, number>;
    uniquePairs: Map<number, number>;
  },
  showNormalized: boolean,
  showLogScale: boolean,
) {
  const count = Number(
    indicator.years.find((item) => item.year === year)?.count ?? 0,
  );
  if (!showNormalized) {
    return showLogScale && count === 0 ? null : count;
  }
  const base =
    bases[getNormalizationBaseForIndicator(indicator.indicator)].get(year);
  if (!base) return null;
  const normalized = Number(((count / base) * 1000).toFixed(2));
  return showLogScale && normalized === 0 ? null : normalized;
}

function getNormalizationBaseForRegion(
  region: RegionIndicatorData,
  baseType: "contracts10m" | "direct" | "items100k" | "uniquePairs",
) {
  switch (baseType) {
    case "contracts10m":
      return Number(region.contracts10mCount ?? 0);
    case "direct":
      return Number(region.directContractsCount ?? 0);
    case "items100k":
      return Number(region.items100kCount ?? 0);
    case "uniquePairs":
      return Number(region.uniquePairsCount ?? 0);
  }
}

function sumRegionIndicatorValues(
  region: RegionIndicatorData,
  indicators: string[],
  showNormalized: boolean,
) {
  return indicators.reduce((sum, indicator) => {
    const entry = region.indicators.find(
      (item) => item.indicator === indicator,
    );
    const count = Number(entry?.count ?? 0);
    if (!showNormalized) return sum + count;
    const base = getNormalizationBaseForRegion(
      region,
      getNormalizationBaseForIndicator(indicator),
    );
    if (!base) return sum;
    return sum + (count / base) * 1000;
  }, 0);
}

function getIndicatorLabelFromRegions(
  indicator: string,
  regions: RegionIndicatorData[],
) {
  return (
    regions
      .flatMap((region) => region.indicators)
      .find((item) => item.indicator === indicator)?.label ?? indicator
  );
}

function generateDistinctColor(index: number, total: number) {
  if (index < CATEGORICAL_COLORS.length) {
    return CATEGORICAL_COLORS[index];
  }
  const hue = (index * 137.508) % 360;
  const saturation = 70;
  const lightness = total > 12 ? 58 : 52;
  return `hsl(${hue}, ${saturation}%, ${lightness}%)`;
}

function formatCompactAxis(value: number) {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`;
  if (value >= 1_000) return `${(value / 1_000).toFixed(0)}K`;
  return String(value);
}

function formatTradeMethodTooltip(params: unknown, isPercent: boolean) {
  if (!Array.isArray(params)) return "";

  const items = params as Array<{
    axisValue?: string | number;
    marker?: string;
    seriesName?: string;
    value?: number | string | null;
  }>;

  const visibleItems = items
    .map((item) => ({
      axisValue: item.axisValue,
      marker: item.marker ?? "",
      seriesName: item.seriesName ?? "",
      value: Number(item.value ?? 0),
    }))
    .filter((item) => item.value > 0)
    .sort((left, right) => right.value - left.value)
    .slice(0, 8);

  const year = String(items[0]?.axisValue ?? "");
  let html = `<strong>${year}</strong><br/>`;

  visibleItems.forEach((item) => {
    const formattedValue = isPercent
      ? `${item.value.toFixed(2)}%`
      : formatNumber(item.value);
    html += `${item.marker} ${item.seriesName}: ${formattedValue}<br/>`;
  });

  if (items.length > visibleItems.length) {
    html += `<span style="color:${AXIS_COLOR}">Еще ${items.length - visibleItems.length}</span>`;
  }

  return html;
}

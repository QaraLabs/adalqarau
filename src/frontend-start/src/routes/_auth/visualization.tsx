import { createFileRoute } from "@tanstack/react-router";
import * as echarts from "echarts";
import { useEffect, useState, useRef } from "react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Label } from "@/components/ui/label";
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
import { ALL_REGIONS, REGION_LABELS } from "@/lib/bindings";
import { formatNumber } from "@/lib/formatters";
import {
  useMarketStats,
  useTenderCompetition,
  useTenderDistribution,
  useIndicatorsByRegion,
  useIndicatorsByYear,
  useProcurementByTradeMethod,
  useRegionalTrends,
  useIndicatorStatusDistribution,
  useHighRiskCobidders,
} from "@/shared/api/visualization";
import type {
  HighRiskYearStats,
  IndicatorStatusCounts,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
  TradeMethodData,
  YearCount,
} from "@/shared/api/visualization";

export const Route = createFileRoute("/_auth/visualization")({
  component: VisualizationPage,
});

function VisualizationPage() {
  const [selectedRegion, setSelectedRegion] = useState<number | undefined>();
  const currentYear = new Date().getFullYear();
  const [showCurrentYear, setShowCurrentYear] = useState(false);
  const [selectedIndicatorType, setSelectedIndicatorType] =
    useState<IndicatorType>("main");
  const [showNormalizedIndicators, setShowNormalizedIndicators] =
    useState(false);
  const [showLogScaleIndicators, setShowLogScaleIndicators] = useState(false);

  const { data: marketStats, isLoading: marketLoading } = useMarketStats();
  const { data: competition, isLoading: competitionLoading } =
    useTenderCompetition();
  const { data: tenderDist, isLoading: tenderDistLoading } =
    useTenderDistribution();
  const { data: byRegion, isLoading: regionLoading } = useIndicatorsByRegion();
  const { data: byYear, isLoading: yearLoading } = useIndicatorsByYear();
  const { data: tradeMethod, isLoading: tradeLoading } =
    useProcurementByTradeMethod();
  const { data: regionalTrends, isLoading: regionalTrendsLoading } =
    useRegionalTrends(selectedRegion);
  const { data: statusDist, isLoading: statusLoading } =
    useIndicatorStatusDistribution();
  const { data: cobidders, isLoading: cobiddersLoading } =
    useHighRiskCobidders();

  const summaryStats = marketStats
    ? [
        {
          label: "Всего контрактов",
          value: Number(marketStats.totalContracts),
        },
        { label: "Заказчики", value: Number(marketStats.totalCustomers) },
        { label: "Поставщики", value: Number(marketStats.totalSuppliers) },
      ]
    : [];

  return (
    <div className="space-y-8 p-6">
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

      {/* ── Market Summary ── */}
      <section className="space-y-4">
        <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Рынок госзакупок
        </h3>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3">
          {marketLoading
            ? Array.from({ length: 3 }).map((_, i) => (
                <Skeleton key={i} className="h-24 rounded-lg" />
              ))
            : summaryStats.map((stat, i) => (
                <Card key={i}>
                  <CardContent className="pt-4 pb-3">
                    <p className="text-xs text-muted-foreground">
                      {stat.label}
                    </p>
                    <p className="mt-1 truncate text-xl font-bold">
                      {formatNumber(stat.value)}
                    </p>
                  </CardContent>
                </Card>
              ))}
        </div>

        {/* Market stats by year (from marketStats.years) */}
        {marketStats?.years.length ? (
          <div className="grid gap-6 lg:grid-cols-2">
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-base">
                  Динамика рынка по годам
                </CardTitle>
                <CardDescription>
                  Общее число контрактов, заказчиков и поставщиков
                </CardDescription>
              </CardHeader>
              <CardContent>
                <EChart
                  option={buildMarketGrowthChart(
                    marketStats.years,
                    showCurrentYear,
                    currentYear,
                  )}
                  className="h-64 w-full"
                />
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-base">
                  Накопительный рост рынка
                </CardTitle>
                <CardDescription>Суммарная динамика по годам</CardDescription>
              </CardHeader>
              <CardContent>
                <EChart
                  option={buildCumulativeMarketChart(
                    marketStats.years,
                    showCurrentYear,
                    currentYear,
                  )}
                  className="h-64 w-full"
                />
              </CardContent>
            </Card>
          </div>
        ) : null}
      </section>

      {/* ── Tender Competition ── */}
      <section className="space-y-4">
        <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Конкурентность тендеров
        </h3>
        <div className="grid gap-6 lg:grid-cols-2">
          <Card>
            <CardHeader className="pb-2">
              <CardTitle className="text-base">
                Среднее число участников
              </CardTitle>
              <CardDescription>По годам</CardDescription>
            </CardHeader>
            <CardContent>
              {competitionLoading ? (
                <Skeleton className="h-56 w-full" />
              ) : (
                <EChart
                  option={buildCompetitionChart(
                    competition?.years ?? [],
                    showCurrentYear,
                    currentYear,
                  )}
                  className="h-56 w-full"
                />
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2">
              <CardTitle className="text-base">
                Распределение тендеров
              </CardTitle>
              <CardDescription>По числу участников</CardDescription>
            </CardHeader>
            <CardContent>
              {tenderDistLoading ? (
                <Skeleton className="h-56 w-full" />
              ) : (
                <EChart
                  option={buildTenderDistChart(tenderDist?.buckets ?? [])}
                  className="h-56 w-full"
                />
              )}
            </CardContent>
          </Card>
        </div>
      </section>

      {/* ── Indicator Trends ── */}
      <section className="space-y-4">
        <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Динамика индикаторов
        </h3>
        <Card>
          <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <CardTitle className="text-base">Индикаторы по годам</CardTitle>
              <CardDescription>Количество выявленных случаев</CardDescription>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <Tabs
                value={selectedIndicatorType}
                onValueChange={(value) =>
                  setSelectedIndicatorType(value as IndicatorType)
                }
              >
                <TabsList className="h-8">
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
              {(showNormalizedIndicators || showLogScaleIndicators) && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    setShowNormalizedIndicators(false);
                    setShowLogScaleIndicators(false);
                  }}
                >
                  Сбросить
                </Button>
              )}
              <div className="flex items-center gap-2">
                <Switch
                  id="normalized-indicators"
                  checked={showNormalizedIndicators}
                  onCheckedChange={setShowNormalizedIndicators}
                />
                <Label
                  htmlFor="normalized-indicators"
                  className="cursor-pointer text-sm"
                >
                  Нормализованные значения
                </Label>
              </div>
              <div className="flex items-center gap-2">
                <Switch
                  id="log-scale-indicators"
                  checked={showLogScaleIndicators}
                  onCheckedChange={setShowLogScaleIndicators}
                />
                <Label
                  htmlFor="log-scale-indicators"
                  className="cursor-pointer text-sm"
                >
                  Лог. шкала
                </Label>
              </div>
            </div>
          </CardHeader>
          <CardContent>
            {yearLoading ? (
              <Skeleton className="h-64 w-full" />
            ) : (
              <EChart
                option={buildYearChart(
                  byYear?.indicators ?? [],
                  marketStats?.years ?? [],
                  selectedIndicatorType,
                  showNormalizedIndicators,
                  showLogScaleIndicators,
                  showCurrentYear,
                  currentYear,
                )}
                className="h-64 w-full"
              />
            )}
          </CardContent>
        </Card>
      </section>

      {/* ── Regional Analysis ── */}
      <section className="space-y-4">
        <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Региональный анализ
        </h3>
        <div className="grid gap-6 lg:grid-cols-2">
          <Card>
            <CardHeader className="pb-2">
              <CardTitle className="text-base">По регионам</CardTitle>
              <CardDescription>Распределение индикаторов</CardDescription>
            </CardHeader>
            <CardContent>
              {regionLoading ? (
                <Skeleton className="h-56 w-full" />
              ) : (
                <EChart
                  option={buildRegionChart(byRegion?.regions ?? [])}
                  className="h-56 w-full"
                />
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2">
              <div className="flex items-center justify-between">
                <div>
                  <CardTitle className="text-base">Тренды по региону</CardTitle>
                  <CardDescription>Динамика индикаторов</CardDescription>
                </div>
                <Select
                  value={selectedRegion ? String(selectedRegion) : "none"}
                  onValueChange={(v) =>
                    setSelectedRegion(v === "none" ? undefined : Number(v))
                  }
                >
                  <SelectTrigger className="h-8 w-44 text-xs">
                    <SelectValue placeholder="Выбрать регион" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">Выбрать регион</SelectItem>
                    {ALL_REGIONS.map((r) => (
                      <SelectItem key={r} value={String(r)}>
                        {REGION_LABELS[r]}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </CardHeader>
            <CardContent>
              {!selectedRegion ? (
                <div className="flex h-56 items-center justify-center text-sm text-muted-foreground">
                  Выберите регион для отображения трендов
                </div>
              ) : regionalTrendsLoading ? (
                <Skeleton className="h-56 w-full" />
              ) : (
                <EChart
                  option={buildRegionalTrendsChart(
                    regionalTrends?.indicators ?? [],
                    showCurrentYear,
                    currentYear,
                  )}
                  className="h-56 w-full"
                />
              )}
            </CardContent>
          </Card>
        </div>
      </section>

      {/* ── Procurement Methods ── */}
      <section className="space-y-4">
        <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Методы закупок
        </h3>
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-base">Доля по методам закупок</CardTitle>
            <CardDescription>
              Распределение по объёму контрактов
            </CardDescription>
          </CardHeader>
          <CardContent>
            {tradeLoading ? (
              <Skeleton className="h-64 w-full" />
            ) : (
              <EChart
                option={buildPieChart(
                  tradeMethod?.tradeMethods ?? [],
                  showCurrentYear,
                  currentYear,
                )}
                className="h-64 w-full"
              />
            )}
          </CardContent>
        </Card>
      </section>

      {/* ── Indicator Status Distribution ── */}
      <section className="space-y-4">
        <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          Статусы индикаторов
        </h3>
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-base">
              Распределение по статусам
            </CardTitle>
            <CardDescription>
              Текущее состояние обработки индикаторов
            </CardDescription>
          </CardHeader>
          <CardContent>
            {statusLoading ? (
              <Skeleton className="h-56 w-full" />
            ) : (
              <EChart
                option={buildStatusDistChart(statusDist?.byIndicators ?? [])}
                className="h-56 w-full"
              />
            )}
          </CardContent>
        </Card>
      </section>

      {/* ── High Risk Cobidders ── */}
      {cobiddersLoading ? (
        <section className="space-y-4">
          <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
            Совместные участники высокого риска
          </h3>
          <Card>
            <CardHeader className="pb-2">
              <CardTitle className="text-base">Группы по годам</CardTitle>
              <CardDescription>
                Число групп совместных участников
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Skeleton className="h-48 w-full" />
            </CardContent>
          </Card>
        </section>
      ) : cobidders?.years.length ? (
        <section className="space-y-4">
          <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
            Совместные участники высокого риска
          </h3>
          <Card>
            <CardHeader className="pb-2">
              <CardTitle className="text-base">Группы по годам</CardTitle>
              <CardDescription>
                Число групп совместных участников
              </CardDescription>
            </CardHeader>
            <CardContent>
              <EChart
                option={buildCobiddersChart(
                  cobidders.years,
                  showCurrentYear,
                  currentYear,
                )}
                className="h-48 w-full"
              />
            </CardContent>
          </Card>
        </section>
      ) : null}

      {/* ── Company Graph ── */}
      <CompanyGraphSection />
    </div>
  );
}

// ── Chart component ──

type IndicatorType = "main" | "partnership" | "all";

const MAIN_INDICATORS: string[] = [
  "CONTRACT_SUM_INCREASE",
  "CONTRACT_FRAGMENTATION",
  "SUPER_DUMPING",
  "MINIMAL_DUMPING",
  "ACCELERATED_PAYMENTS",
  "ANOMALOUS_PRICES",
];

const PARTNERSHIP_INDICATORS: string[] = [
  "PARTNERSHIP_INTENSITY",
  "JOINT_BIDDERS",
];

const INDICATOR_COLORS: Record<string, string> = {
  CONTRACT_SUM_INCREASE: "#3b82f6",
  CONTRACT_FRAGMENTATION: "#f59e0b",
  SUPER_DUMPING: "#ef4444",
  MINIMAL_DUMPING: "#22c55e",
  ACCELERATED_PAYMENTS: "#8b5cf6",
  ANOMALOUS_PRICES: "#06b6d4",
  PARTNERSHIP_INTENSITY: "#84cc16",
  JOINT_BIDDERS: "#f97316",
};

function getIndicatorColor(indicator: string): string {
  return INDICATOR_COLORS[indicator] ?? "var(--color-chart-1)";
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

function EChart({
  option,
  className,
}: {
  option: echarts.EChartsOption;
  className?: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const chartRef = useRef<echarts.ECharts | null>(null);

  useEffect(() => {
    if (!ref.current) return;
    if (!chartRef.current) {
      chartRef.current = echarts.init(ref.current, null, {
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

  return <div ref={ref} className={className} />;
}

// ── Chart builders ──

function buildMarketGrowthChart(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const sorted = filterYearSeries(years, showCurrentYear, currentYear).sort(
    (a, b) => (a.year ?? 0) - (b.year ?? 0),
  );
  return {
    tooltip: { trigger: "axis" },
    legend: { bottom: 0, textStyle: { fontSize: 11 } },
    grid: { top: 16, left: 60, right: 16, bottom: 40 },
    xAxis: {
      type: "category",
      data: sorted.map((d) => d.year),
      axisLabel: { fontSize: 11 },
    },
    yAxis: { type: "value", axisLabel: { fontSize: 11 } },
    series: [
      {
        name: "Контракты",
        type: "bar",
        data: sorted.map((d) => Number(d.contractCount ?? 0)),
      },
      {
        name: "Заказчики",
        type: "line",
        smooth: true,
        data: sorted.map((d) => Number(d.uniqueCustomers ?? 0)),
      },
      {
        name: "Поставщики",
        type: "line",
        smooth: true,
        data: sorted.map((d) => Number(d.uniqueSuppliers ?? 0)),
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
    (a, b) => (a.year ?? 0) - (b.year ?? 0),
  );

  let contractTotal = 0;
  let customerTotal = 0;
  let supplierTotal = 0;

  return {
    tooltip: { trigger: "axis" },
    legend: {
      data: [
        "Договоры (накопл.)",
        "Заказчики (накопл.)",
        "Поставщики (накопл.)",
      ],
      bottom: 0,
      type: "scroll",
    },
    grid: { left: "3%", right: "4%", bottom: "15%", containLabel: true },
    xAxis: {
      type: "category",
      data: sorted.map((d) => d.year),
      boundaryGap: false,
    },
    yAxis: {
      type: "value",
      axisLabel: {
        formatter: (value: number) => {
          if (value >= 1000000) return `${(value / 1000000).toFixed(1)}M`;
          if (value >= 1000) return `${(value / 1000).toFixed(0)}K`;
          return String(value);
        },
      },
    },
    series: [
      {
        name: "Договоры (накопл.)",
        type: "line",
        smooth: true,
        areaStyle: { opacity: 0.1 },
        data: sorted.map((item) => {
          contractTotal += Number(item.contractCount ?? 0);
          return contractTotal;
        }),
      },
      {
        name: "Заказчики (накопл.)",
        type: "line",
        smooth: true,
        areaStyle: { opacity: 0.1 },
        data: sorted.map((item) => {
          customerTotal += Number(item.uniqueCustomers ?? 0);
          return customerTotal;
        }),
      },
      {
        name: "Поставщики (накопл.)",
        type: "line",
        smooth: true,
        areaStyle: { opacity: 0.1 },
        data: sorted.map((item) => {
          supplierTotal += Number(item.uniqueSuppliers ?? 0);
          return supplierTotal;
        }),
      },
    ],
  };
}

function getAllYears(data: IndicatorYearData[]): number[] {
  return [...new Set(data.flatMap((d) => d.years.map((y) => y.year)))].sort(
    (a, b) => a - b,
  );
}

function filterYearSeries<T extends { year: number }>(
  data: T[],
  showCurrentYear: boolean,
  currentYear: number,
): T[] {
  if (showCurrentYear) return data;
  return data.filter((item) => item.year !== currentYear);
}

function buildYearChart(
  data: IndicatorYearData[],
  marketYears: MarketYearStats[],
  indicatorType: IndicatorType,
  showNormalized: boolean,
  showLogScale: boolean,
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const allowedIndicators =
    indicatorType === "all"
      ? [...MAIN_INDICATORS, ...PARTNERSHIP_INDICATORS]
      : indicatorType === "main"
        ? MAIN_INDICATORS
        : PARTNERSHIP_INDICATORS;

  const filteredIndicators = data
    .filter((indicator) => allowedIndicators.includes(indicator.indicator))
    .sort(
      (a, b) =>
        allowedIndicators.indexOf(a.indicator) -
        allowedIndicators.indexOf(b.indicator),
    );

  const contracts10m = new Map<number, number>();
  const direct = new Map<number, number>();
  const items100k = new Map<number, number>();
  const uniquePairs = new Map<number, number>();

  marketYears.forEach((year) => {
    contracts10m.set(year.year, Number(year.contracts10mCount ?? 0));
    direct.set(year.year, Number(year.directContractsCount ?? 0));
    items100k.set(year.year, Number(year.items100kCount ?? 0));
    uniquePairs.set(year.year, Number(year.uniquePairsCount ?? 0));
  });

  const bases = { contracts10m, direct, items100k, uniquePairs };

  const allYears = getAllYears(filteredIndicators).filter(
    (year) => showCurrentYear || year !== currentYear,
  );
  return {
    tooltip: { trigger: "axis" },
    legend: { bottom: 0, type: "scroll", textStyle: { fontSize: 11 } },
    grid: { top: 16, left: 48, right: 16, bottom: 48 },
    xAxis: { type: "category", data: allYears, axisLabel: { fontSize: 11 } },
    yAxis: {
      type: showLogScale ? "log" : "value",
      name: showNormalized ? "Нормализовано" : undefined,
      nameLocation: "middle",
      nameGap: 50,
      min: showLogScale && !showNormalized ? 1 : undefined,
      axisLabel: {
        fontSize: 11,
        formatter: (value: number) => {
          if (!showNormalized && value >= 1000) {
            return `${(value / 1000).toFixed(0)}K`;
          }
          return String(value);
        },
      },
    },
    series: filteredIndicators.map((ind) => ({
      name: ind.label || ind.indicator,
      type: "line",
      smooth: true,
      itemStyle: { color: getIndicatorColor(ind.indicator) },
      symbol: "circle",
      symbolSize: 6,
      data: allYears.map((y) => {
        const yc = ind.years.find((yy) => yy.year === y);
        const count = yc ? Number(yc.count) : 0;

        if (showNormalized) {
          const baseType = getNormalizationBaseForIndicator(ind.indicator);
          const base = bases[baseType].get(y);
          if (!base || base === 0) return null;
          const normalized = Number(((count / base) * 1000).toFixed(2));
          if (showLogScale && normalized === 0) return null;
          return normalized;
        }

        if (showLogScale && count === 0) return null;
        return count;
      }),
    })),
  };
}

function buildRegionChart(data: RegionIndicatorData[]): echarts.EChartsOption {
  const sorted = [...data]
    .sort(
      (a, b) => Number(b.totalContracts ?? 0) - Number(a.totalContracts ?? 0),
    )
    .slice(0, 15);
  return {
    tooltip: { trigger: "axis", axisPointer: { type: "shadow" } },
    grid: { top: 8, left: 140, right: 16, bottom: 24 },
    xAxis: { type: "value", axisLabel: { fontSize: 11 } },
    yAxis: {
      type: "category",
      data: sorted.map((d) => d.regionName ?? String(d.regionId)),
      axisLabel: { fontSize: 10 },
    },
    series: [
      {
        type: "bar",
        data: sorted.map((d) => Number(d.totalContracts ?? 0)),
        color: "var(--color-chart-2)",
      },
    ],
  };
}

function buildRegionalTrendsChart(
  indicators: IndicatorYearData[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const allYears = getAllYears(indicators).filter(
    (year) => showCurrentYear || year !== currentYear,
  );
  return {
    tooltip: { trigger: "axis" },
    legend: { bottom: 0, type: "scroll", textStyle: { fontSize: 10 } },
    grid: { top: 16, left: 48, right: 16, bottom: 48 },
    xAxis: { type: "category", data: allYears, axisLabel: { fontSize: 11 } },
    yAxis: { type: "value", axisLabel: { fontSize: 11 } },
    series: indicators.map((ind) => ({
      name: ind.label || ind.indicator,
      type: "line",
      smooth: true,
      data: allYears.map((y) => {
        const yc = ind.years.find((yy) => yy.year === y);
        return yc ? Number(yc.count) : 0;
      }),
    })),
  };
}

function buildCompetitionChart(
  data: TenderCompetitionYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const filteredData = filterYearSeries(data, showCurrentYear, currentYear);
  return {
    tooltip: { trigger: "axis" },
    grid: { top: 8, left: 48, right: 16, bottom: 24 },
    xAxis: {
      type: "category",
      data: filteredData.map((d) => d.year),
      axisLabel: { fontSize: 11 },
    },
    yAxis: { type: "value", axisLabel: { fontSize: 11 } },
    series: [
      {
        type: "bar",
        data: filteredData.map((d) => d.avgParticipants ?? 0),
        color: "var(--color-chart-1)",
      },
    ],
  };
}

function buildTenderDistChart(
  buckets: ParticipantCountBucket[],
): echarts.EChartsOption {
  return {
    tooltip: { trigger: "axis", axisPointer: { type: "shadow" } },
    grid: { top: 8, left: 64, right: 16, bottom: 24 },
    xAxis: { type: "value", axisLabel: { fontSize: 11 } },
    yAxis: {
      type: "category",
      data: buckets.map((b) => b.label ?? `${b.participantCount} уч.`),
      axisLabel: { fontSize: 10 },
    },
    series: [
      {
        type: "bar",
        data: buckets.map((b) => Number(b.tenderCount ?? 0)),
        color: "var(--color-chart-4)",
      },
    ],
  };
}

function sumYearCounts(
  years: YearCount[],
  showCurrentYear: boolean,
  currentYear: number,
): number {
  return filterYearSeries(years, showCurrentYear, currentYear).reduce(
    (sum, y) => sum + Number(y.count ?? 0),
    0,
  );
}

function buildPieChart(
  data: TradeMethodData[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const topData = [...data]
    .map((d) => ({
      name: d.tradeMethod,
      value: sumYearCounts(d.years, showCurrentYear, currentYear),
    }))
    .filter((item) => item.value > 0)
    .sort((a, b) => b.value - a.value)
    .slice(0, 10);

  return {
    tooltip: { trigger: "item", formatter: "{b}: {d}%" },
    legend: { bottom: 0, type: "scroll", textStyle: { fontSize: 10 } },
    series: [
      {
        type: "pie",
        radius: ["35%", "65%"],
        center: ["50%", "42%"],
        data: topData,
        label: { show: false },
      },
    ],
  };
}

function buildStatusDistChart(
  indicators: IndicatorStatusCounts[],
): echarts.EChartsOption {
  const STATUS_LABELS: Record<number, string> = {
    1: "На рассмотрении",
    2: "В работе",
    3: "Решено",
    4: "Отклонено",
  };
  const STATUS_COLORS: Record<number, string> = {
    1: "#f59e0b",
    2: "#3b82f6",
    3: "#22c55e",
    4: "#ef4444",
  };

  const totals = indicators.reduce(
    (acc, indicator) => {
      acc[1] += Number(indicator.pending ?? 0);
      acc[2] += Number(indicator.inProgress ?? 0);
      acc[3] += Number(indicator.resolved ?? 0);
      acc[4] += Number(indicator.rejected ?? 0);
      return acc;
    },
    { 1: 0, 2: 0, 3: 0, 4: 0 } as Record<number, number>,
  );

  const data = Object.entries(totals).map(([status, count]) => ({
    name: STATUS_LABELS[Number(status)] ?? String(status),
    value: count,
    itemStyle: { color: STATUS_COLORS[Number(status)] },
  }));

  return {
    tooltip: { trigger: "item", formatter: "{b}: {c} ({d}%)" },
    legend: { bottom: 0, textStyle: { fontSize: 11 } },
    series: [
      {
        type: "pie",
        radius: ["35%", "65%"],
        center: ["50%", "42%"],
        data,
        label: { show: false },
      },
    ],
  };
}

function buildCobiddersChart(
  years: HighRiskYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const sorted = filterYearSeries(years, showCurrentYear, currentYear).sort(
    (a, b) => (a.year ?? 0) - (b.year ?? 0),
  );
  return {
    tooltip: { trigger: "axis" },
    grid: { top: 8, left: 48, right: 16, bottom: 24 },
    xAxis: {
      type: "category",
      data: sorted.map((g) => g.year),
      axisLabel: { fontSize: 11 },
    },
    yAxis: { type: "value", axisLabel: { fontSize: 11 } },
    series: [
      {
        type: "bar",
        data: sorted.map((g) => Number(g.pairCount ?? 0)),
        color: "var(--color-chart-5)",
      },
    ],
  };
}

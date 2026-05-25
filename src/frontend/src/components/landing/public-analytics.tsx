import type { CSSProperties, ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import * as echarts from "echarts";
import { ArrowRight, Globe2, LockKeyhole, MapPin } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  applyLegendSelection,
  getLegendItems,
  WrappedChartLegend,
} from "@/components/charts/wrapped-chart-legend";
import { PublicIndicatorSections } from "@/components/landing/public-indicator-sections";
import { Badge } from "@/components/ui/badge";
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
import {
  PUBLIC_VISUALIZATION_RANGE,
  usePublicIndicatorsByRegion,
  usePublicIndicatorsByYear,
  usePublicMarketStats,
  usePublicProcurementByTradeMethod,
  usePublicRegionalTrends,
  usePublicTenderCompetition,
} from "@/shared/api/visualization";

const YEARS = [2016, 2017, 2018, 2019] as const;

const COLORS = {
  blue: "#2563eb",
  cyan: "#0891b2",
  green: "#059669",
  amber: "#d97706",
  red: "#dc2626",
  violet: "#7c3aed",
  slate: "#475569",
};

const INDICATOR_COLORS: Record<string, string> = {
  CONTRACT_SUM_INCREASE: COLORS.blue,
  CONTRACT_FRAGMENTATION: COLORS.green,
  SUPER_DUMPING: COLORS.red,
  MINIMAL_DUMPING: COLORS.amber,
  ACCELERATED_PAYMENTS: COLORS.violet,
  ANOMALOUS_PRICES: COLORS.cyan,
  PARTNERSHIP_INTENSITY: "#0f766e",
  JOINT_BIDDERS: "#1d4ed8",
};

const DEFAULT_HIDDEN_YEAR_INDICATORS = ["Аномальные цены", "ANOMALOUS_PRICES"];
const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

type ChartScaleMode = "raw" | "normalized" | "log";

export function PublicAnalyticsSection() {
  const currentYear = new Date().getFullYear();
  const [selectedYear, setSelectedYear] = useState<number>(
    PUBLIC_VISUALIZATION_RANGE.toYear,
  );
  const [isNormalized, setIsNormalized] = useState(false);
  const [isLogarithmic, setIsLogarithmic] = useState(false);

  const { data: marketStats, isLoading: marketLoading } =
    usePublicMarketStats();
  const { data: indicatorsByYear, isLoading: byYearLoading } =
    usePublicIndicatorsByYear();
  const { data: indicatorsByRegion, isLoading: byRegionLoading } =
    usePublicIndicatorsByRegion(selectedYear);
  const { data: tenderCompetition, isLoading: competitionLoading } =
    usePublicTenderCompetition(true);
  const { data: procurementByTradeMethod, isLoading: tradeLoading } =
    usePublicProcurementByTradeMethod();

  const regionOptions = useMemo(
    () => indicatorsByRegion?.regions ?? [],
    [indicatorsByRegion?.regions],
  );
  const [selectedRegionId, setSelectedRegionId] = useState<string>("");

  useEffect(() => {
    if (regionOptions.length > 0 && !selectedRegionId) {
      setSelectedRegionId(String(regionOptions[0]?.regionId ?? ""));
    }
  }, [regionOptions, selectedRegionId]);

  useEffect(() => {
    if (
      selectedRegionId &&
      !regionOptions.some(
        (region) => String(region.regionId) === selectedRegionId,
      )
    ) {
      setSelectedRegionId(String(regionOptions[0]?.regionId ?? ""));
    }
  }, [regionOptions, selectedRegionId]);

  const numericRegionId = selectedRegionId
    ? Number(selectedRegionId)
    : undefined;
  const { data: regionalTrends, isLoading: regionalTrendsLoading } =
    usePublicRegionalTrends(numericRegionId);

  const summaryCards = useMemo(() => {
    if (!marketStats) return [];
    return [
      { label: "Контрактов", value: Number(marketStats.totalContracts) },
      { label: "Заказчиков", value: Number(marketStats.totalCustomers) },
      { label: "Поставщиков", value: Number(marketStats.totalSuppliers) },
    ];
  }, [marketStats]);

  const chartScaleMode: ChartScaleMode = isNormalized
    ? "normalized"
    : isLogarithmic
      ? "log"
      : "raw";
  const regionalTrendOption = buildRegionalTrendOption(
    regionalTrends,
    chartScaleMode,
  );

  return (
    <section id="open-data" className="space-y-8">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div className="max-w-3xl space-y-3">
          <Badge variant="secondary" className="gap-2 rounded-full px-3 py-1">
            <Globe2 className="h-3.5 w-3.5" />
            Открытые исторические данные 2016-2019
          </Badge>
          <div className="space-y-2">
            <h2 className="text-2xl font-semibold tracking-tight sm:text-3xl">
              Публичная аналитика по закупкам без регистрации
            </h2>
            <p className="text-sm leading-7 text-muted-foreground sm:text-base">
              На главной странице доступны ключевые индикаторы, региональные
              срезы, исторические тренды и сами таблицы индикаторов за 2016-2019
              годы. Данные за 2020+ и рабочие инструменты расследования доступны
              после входа.
            </p>
            <p className="text-sm leading-7 text-muted-foreground sm:text-base">
              Это исследовательский проект: здесь открыт исторический срез для
              свободного просмотра без авторизации и без выгрузок.
            </p>
          </div>
        </div>

        <Card className="max-w-md border-primary/20 bg-background/85">
          <CardContent className="flex items-start gap-3 p-4">
            <div className="rounded-xl bg-primary/10 p-2 text-primary">
              <LockKeyhole className="h-4 w-4" />
            </div>
            <div className="space-y-3">
              <div>
                <p className="font-medium">
                  Полный доступ к данным 2016-{currentYear}
                </p>
                <p className="text-sm leading-6 text-muted-foreground">
                  Внутри системы доступны дополнительные годы, граф связей,
                  поиск компаний и рабочие разделы аналитика.
                </p>
              </div>
              <Button asChild size="sm" className="rounded-full px-4">
                <Link to="/login">
                  Войти в систему
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        {marketLoading
          ? Array.from({ length: 3 }).map((_, index) => (
              <Skeleton key={index} className="h-24 rounded-2xl" />
            ))
          : summaryCards.map((card) => (
              <Card
                key={card.label}
                className="rounded-[1.5rem] border bg-card/85"
              >
                <CardContent className="pt-5 pb-4">
                  <p className="text-xs tracking-[0.16em] text-muted-foreground uppercase">
                    {card.label}
                  </p>
                  <p className="mt-2 text-2xl font-semibold">
                    {formatCompact(card.value)}
                  </p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    За период 2016-2019
                  </p>
                </CardContent>
              </Card>
            ))}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 rounded-[1.25rem] border bg-card/70 px-4 py-3">
        <div>
          <p className="text-sm font-medium">Режим графиков</p>
          <p className="text-xs text-muted-foreground">
            Нормализация и логарифмизация переключаются отдельно. Если включены
            обе, приоритет у нормализации.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            size="sm"
            variant={isNormalized ? "default" : "outline"}
            onClick={() => setIsNormalized((value) => !value)}
          >
            Нормализация
          </Button>
          <Button
            size="sm"
            variant={isLogarithmic ? "default" : "outline"}
            onClick={() => setIsLogarithmic((value) => !value)}
          >
            Логарифмизация
          </Button>
        </div>
      </div>

      <div className="grid gap-6 xl:grid-cols-2">
        <ChartCard
          title="Динамика рынка"
          description="Контракты, заказчики и поставщики по годам"
          loading={marketLoading}
          option={buildMarketOption(marketStats?.years ?? [], chartScaleMode)}
          height="420px"
        />
        <ChartCard
          title="Конкуренция в тендерах"
          description="Среднее число участников без прямых закупок"
          loading={competitionLoading}
          option={buildCompetitionOption(
            tenderCompetition?.years ?? [],
            chartScaleMode,
          )}
          height="420px"
        />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1.2fr)_minmax(340px,0.95fr)]">
        <ChartCard
          title="Индикаторы риска по годам"
          description="Все основные и партнерские индикаторы за 2016-2019 годы"
          loading={byYearLoading}
          option={buildIndicatorYearOption(
            indicatorsByYear?.indicators ?? [],
            chartScaleMode,
          )}
          height="520px"
          defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
        />

        <Card className="rounded-[1.5rem] border bg-card/85">
          <CardHeader className="space-y-3">
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              <MapPin className="h-4 w-4" />
              Детальная динамика по региону
            </div>
            <div className="space-y-2">
              <CardTitle>Тренды по региону</CardTitle>
              <CardDescription>
                Индикаторы и количество контрактов за 2016-2019 годы
              </CardDescription>
            </div>
            <div className="space-y-2">
              <Label htmlFor="public-year">
                Год для таблиц и регионального среза
              </Label>
              <Select
                value={String(selectedYear)}
                onValueChange={(value) => setSelectedYear(Number(value))}
              >
                <SelectTrigger id="public-year" className="h-10 w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {YEARS.map((year) => (
                    <SelectItem key={year} value={String(year)}>
                      {year}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <Select
              value={selectedRegionId}
              onValueChange={setSelectedRegionId}
              disabled={regionOptions.length === 0}
            >
              <SelectTrigger className="h-10 w-full">
                <SelectValue placeholder="Выберите регион" />
              </SelectTrigger>
              <SelectContent>
                {regionOptions.map((region) => (
                  <SelectItem
                    key={region.regionId}
                    value={String(region.regionId)}
                  >
                    {region.regionName || `Регион ${region.regionId}`}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </CardHeader>
          <CardContent>
            <ChartFrame loading={regionalTrendsLoading} height="420px">
              <LegendAwareChart
                option={regionalTrendOption}
                className="w-full"
                style={{ height: "420px" }}
                getFallbackColor={colorByIndex}
                defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
              />
            </ChartFrame>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-6 xl:grid-cols-2">
        <ChartCard
          title="Индикаторы по регионам"
          description="Региональный срез за выбранный год открытого периода"
          loading={byRegionLoading}
          option={buildRegionOption(
            indicatorsByRegion?.regions ?? [],
            chartScaleMode,
          )}
          height="520px"
        />
        <ChartCard
          title="Партнерства по способам закупки"
          description="Крупнейшие способы закупки в публичном периоде 2016-2019"
          loading={tradeLoading}
          option={buildTradeMethodOption(
            procurementByTradeMethod?.tradeMethods ?? [],
            chartScaleMode,
          )}
          height="520px"
        />
      </div>

      <PublicIndicatorSections initialYear={selectedYear} />
    </section>
  );
}

function ChartCard({
  title,
  description,
  option,
  height,
  loading,
  defaultHiddenNames = EMPTY_DEFAULT_HIDDEN_NAMES,
}: {
  title: string;
  description: string;
  option: echarts.EChartsOption;
  height: string;
  loading?: boolean;
  defaultHiddenNames?: readonly string[];
}) {
  return (
    <Card className="overflow-hidden rounded-[1.5rem] border bg-card/85">
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent>
        <ChartFrame loading={loading} height={height}>
          <LegendAwareChart
            option={option}
            className="w-full"
            style={{ height }}
            getFallbackColor={colorByIndex}
            defaultHiddenNames={defaultHiddenNames}
          />
        </ChartFrame>
      </CardContent>
    </Card>
  );
}

function LegendAwareChart({
  option,
  className,
  style,
  getFallbackColor,
  defaultHiddenNames = EMPTY_DEFAULT_HIDDEN_NAMES,
}: {
  option: echarts.EChartsOption;
  className?: string;
  style?: CSSProperties;
  getFallbackColor: (index: number) => string;
  defaultHiddenNames?: readonly string[];
}) {
  const legendItems = getLegendItems(option, getFallbackColor);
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

function ChartFrame({
  children,
  loading,
  height,
}: {
  children: ReactNode;
  loading?: boolean;
  height: string;
}) {
  if (loading) {
    return <Skeleton className="w-full rounded-2xl" style={{ height }} />;
  }

  return children;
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

function buildBaseOption(): echarts.EChartsOption {
  return {
    animationDuration: 300,
    backgroundColor: "transparent",
    textStyle: { color: "#64748b", fontFamily: "inherit" },
    tooltip: {
      backgroundColor: "rgba(15,23,42,0.96)",
      borderColor: "rgba(255,255,255,0.08)",
      textStyle: { color: "#f8fafc" },
    },
    legend: {
      type: "scroll",
      top: 8,
      icon: "roundRect",
      itemGap: 12,
      textStyle: { color: "#64748b", fontSize: 12 },
    },
    grid: {
      top: 86,
      left: "3%",
      right: "4%",
      bottom: 52,
      containLabel: true,
    },
  };
}

function categoryAxis(values: Array<number | string>) {
  return {
    type: "category",
    data: values,
    axisLine: { lineStyle: { color: "#cbd5e1" } },
    axisLabel: { color: "#64748b", fontSize: 11 },
    axisTick: { show: false },
  } as echarts.XAXisComponentOption;
}

function valueAxis() {
  return {
    type: "value",
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: { color: "#64748b", fontSize: 11, formatter: formatCompact },
    splitLine: { lineStyle: { color: "rgba(148,163,184,0.22)" } },
  } as echarts.YAXisComponentOption;
}

function normalizedValueAxis() {
  return {
    type: "value",
    min: 0,
    max: 100,
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: { color: "#64748b", fontSize: 11, formatter: "{value}%" },
    splitLine: { lineStyle: { color: "rgba(148,163,184,0.22)" } },
  } as echarts.YAXisComponentOption;
}

function normalizeSeries(values: number[]) {
  const max = Math.max(...values, 0);
  if (max <= 0) {
    return values.map(() => 0);
  }
  return values.map((value) => Number(((value / max) * 100).toFixed(1)));
}

function logarithmizeSeries(values: number[]) {
  return values.map((value) => (value <= 0 ? 0 : value));
}

function scaleSeries(values: number[], mode: ChartScaleMode) {
  if (mode === "normalized") {
    return normalizeSeries(values);
  }
  if (mode === "log") {
    return logarithmizeSeries(values);
  }
  return values;
}

function scaleAxis(mode: ChartScaleMode) {
  if (mode === "normalized") {
    return normalizedValueAxis();
  }
  if (mode === "log") {
    return {
      type: "log",
      min: 1,
      logBase: 10,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: "#64748b", fontSize: 11, formatter: formatCompact },
      splitLine: { lineStyle: { color: "rgba(148,163,184,0.22)" } },
    } as echarts.YAXisComponentOption;
  }
  return valueAxis();
}

function buildNormalizedTooltip(
  labelsBySeries: Record<string, number[]>,
  mode: ChartScaleMode,
  suffix = "",
) {
  const labelForMode =
    mode === "normalized" ? "норм." : mode === "log" ? "лог." : "знач.";
  return {
    ...buildBaseOption().tooltip,
    trigger: "axis",
    confine: true,
    formatter: (params: any) => {
      const items = Array.isArray(params) ? params : [params];
      const axisLabel = items[0]?.axisValueLabel ?? "";
      const rows = items.map((item: any) => {
        const raw = labelsBySeries[item.seriesName]?.[item.dataIndex];
        const rawLabel = raw != null ? formatFull(raw) : "—";
        const valueLabel =
          mode === "normalized"
            ? `${item.value}%`
            : `${formatFull(Number(item.value))}${suffix}`;
        return `${item.marker}${item.seriesName}: ${valueLabel} (${labelForMode}: ${rawLabel}${suffix})`;
      });
      return [axisLabel, ...rows].join("<br/>");
    },
  };
}

function buildMarketOption(
  years: Array<{
    year: number;
    contractCount: bigint;
    uniqueCustomers: bigint;
    uniqueSuppliers: bigint;
  }>,
  mode: ChartScaleMode,
) {
  const sorted = [...years].sort((a, b) => a.year - b.year);
  const contracts = sorted.map((item) => Number(item.contractCount));
  const customers = sorted.map((item) => Number(item.uniqueCustomers));
  const suppliers = sorted.map((item) => Number(item.uniqueSuppliers));

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip(
      {
        Контракты: contracts,
        Заказчики: customers,
        Поставщики: suppliers,
      },
      mode,
    ),
    legend: {
      ...buildBaseOption().legend,
      data: ["Контракты", "Заказчики", "Поставщики"],
    },
    xAxis: categoryAxis(sorted.map((item) => item.year)),
    yAxis: scaleAxis(mode),
    series: [
      {
        name: "Контракты",
        type: "bar",
        barMaxWidth: 44,
        itemStyle: { color: COLORS.blue },
        data: scaleSeries(contracts, mode).map((value) =>
          mode === "log" && value <= 0 ? 1 : value,
        ),
      },
      {
        name: "Заказчики",
        type: "line",
        smooth: true,
        symbolSize: 8,
        itemStyle: { color: COLORS.amber },
        lineStyle: { width: 3, color: COLORS.amber },
        data: scaleSeries(customers, mode).map((value) =>
          mode === "log" && value <= 0 ? 1 : value,
        ),
      },
      {
        name: "Поставщики",
        type: "line",
        smooth: true,
        symbolSize: 8,
        itemStyle: { color: COLORS.green },
        lineStyle: { width: 3, color: COLORS.green },
        data: scaleSeries(suppliers, mode).map((value) =>
          mode === "log" && value <= 0 ? 1 : value,
        ),
      },
    ],
  } as echarts.EChartsOption;
}

function buildCompetitionOption(
  years: Array<{ year: number; avgParticipants: number }>,
  mode: ChartScaleMode,
) {
  const sorted = [...years].sort((a, b) => a.year - b.year);
  const values = sorted.map((item) => Number(item.avgParticipants.toFixed(2)));

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip({ Конкуренция: values }, mode),
    legend: { ...buildBaseOption().legend, show: false },
    xAxis: categoryAxis(sorted.map((item) => item.year)),
    yAxis: scaleAxis(mode),
    series: [
      {
        name: "Конкуренция",
        type: "line",
        smooth: true,
        areaStyle: { color: "rgba(8,145,178,0.14)" },
        lineStyle: { width: 3, color: COLORS.cyan },
        itemStyle: { color: COLORS.cyan },
        data: scaleSeries(values, mode).map((value) =>
          mode === "log" && value <= 0 ? 1 : value,
        ),
      },
    ],
  } as echarts.EChartsOption;
}

function buildIndicatorYearOption(
  indicators: Array<{
    indicator: string;
    label: string;
    years: Array<{ year: number; count: bigint }>;
  }>,
  mode: ChartScaleMode,
) {
  const rawBySeries = Object.fromEntries(
    indicators.map((indicator) => [
      indicator.label,
      YEARS.map((year) => {
        const match = indicator.years.find((item) => item.year === year);
        return Number(match?.count ?? 0);
      }),
    ]),
  );

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip(rawBySeries, mode),
    legend: {
      ...buildBaseOption().legend,
      top: 10,
      data: indicators.map((indicator) => indicator.label),
    },
    grid: {
      ...buildBaseOption().grid,
      top: 116,
      bottom: 64,
    },
    xAxis: categoryAxis([...YEARS]),
    yAxis: scaleAxis(mode),
    series: indicators.map((indicator) => ({
      name: indicator.label,
      type: "line" as const,
      smooth: true,
      symbolSize: 7,
      lineStyle: {
        width: 2.5,
        color: INDICATOR_COLORS[indicator.indicator] ?? COLORS.slate,
      },
      itemStyle: {
        color: INDICATOR_COLORS[indicator.indicator] ?? COLORS.slate,
      },
      data: scaleSeries(rawBySeries[indicator.label] ?? [], mode).map(
        (value) => (mode === "log" && value <= 0 ? 1 : value),
      ),
    })),
  } as echarts.EChartsOption;
}

function buildRegionOption(
  regions: Array<{
    regionName: string;
    regionId: number;
    indicators: Array<{ label: string; count: bigint; indicator: string }>;
  }>,
  mode: ChartScaleMode,
) {
  const visible = [...regions]
    .sort(
      (left, right) => totalIndicatorCount(right) - totalIndicatorCount(left),
    )
    .slice(0, 10);

  const labels = uniqueIndicatorLabels(visible);
  const rawBySeries = Object.fromEntries(
    labels.map((label) => [
      label,
      visible.map((region) => {
        const match = region.indicators.find(
          (indicator) => indicator.label === label,
        );
        return Number(match?.count ?? 0);
      }),
    ]),
  );

  return {
    ...buildBaseOption(),
    tooltip: {
      ...buildNormalizedTooltip(rawBySeries, mode),
      axisPointer: { type: "shadow" },
    },
    legend: { ...buildBaseOption().legend, data: labels },
    grid: {
      ...buildBaseOption().grid,
      top: 116,
      bottom: 64,
      left: "4%",
    },
    xAxis: scaleAxis(mode) as unknown as echarts.XAXisComponentOption,
    yAxis: {
      type: "category",
      data: visible.map(
        (region) => region.regionName || `Регион ${region.regionId}`,
      ),
      axisLine: { lineStyle: { color: "#cbd5e1" } },
      axisTick: { show: false },
      axisLabel: { color: "#64748b", fontSize: 11 },
    },
    series: labels.map((label) => ({
      name: label,
      type: "bar",
      stack: "indicators",
      itemStyle: { color: indicatorColorByLabel(visible, label) },
      data: scaleSeries(rawBySeries[label] ?? [], mode).map((value) =>
        mode === "log" && value <= 0 ? 1 : value,
      ),
    })),
  } as echarts.EChartsOption;
}

function buildRegionalTrendOption(
  regionalTrends:
    | {
        indicators: Array<{
          label: string;
          indicator: string;
          years: Array<{ year: number; count: bigint }>;
        }>;
        contractsByYears: Array<{ year: number; count: bigint }>;
      }
    | undefined,
  mode: ChartScaleMode,
) {
  const rawContracts = YEARS.map((year) => {
    const match = regionalTrends?.contractsByYears.find(
      (item) => item.year === year,
    );
    return Number(match?.count ?? 0);
  });
  const shownIndicators = (regionalTrends?.indicators ?? []).slice(0, 5);
  const rawBySeries = Object.fromEntries([
    ["Контракты", rawContracts],
    ...shownIndicators.map((indicator) => [
      indicator.label,
      YEARS.map((year) => {
        const match = indicator.years.find((item) => item.year === year);
        return Number(match?.count ?? 0);
      }),
    ]),
  ]);

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip(rawBySeries, mode),
    legend: {
      ...buildBaseOption().legend,
      data: [
        "Контракты",
        ...shownIndicators.map((indicator) => indicator.label),
      ],
    },
    xAxis: categoryAxis([...YEARS]),
    yAxis: [scaleAxis(mode), scaleAxis(mode)],
    series: [
      {
        name: "Контракты",
        type: "bar" as const,
        yAxisIndex: 1,
        barMaxWidth: 34,
        itemStyle: {
          color: "rgba(37,99,235,0.2)",
          borderColor: COLORS.blue,
          borderWidth: 1,
        },
        data: scaleSeries(rawContracts, mode).map((value) =>
          mode === "log" && value <= 0 ? 1 : value,
        ),
      },
      ...(shownIndicators.map((indicator) => ({
        name: indicator.label,
        type: "line" as const,
        smooth: true,
        symbolSize: 6,
        lineStyle: {
          width: 2.5,
          color: INDICATOR_COLORS[indicator.indicator] ?? COLORS.slate,
        },
        itemStyle: {
          color: INDICATOR_COLORS[indicator.indicator] ?? COLORS.slate,
        },
        data: scaleSeries(
          (rawBySeries[indicator.label] as number[]) ?? [],
          mode,
        ).map((value) => (mode === "log" && value <= 0 ? 1 : value)),
      })) ?? []),
    ],
  } as echarts.EChartsOption;
}

function buildTradeMethodOption(
  methods: Array<{
    tradeMethod: string;
    years: Array<{ year: number; count: bigint }>;
  }>,
  mode: ChartScaleMode,
) {
  const visible = [...methods]
    .sort(
      (left, right) => totalYearCount(right.years) - totalYearCount(left.years),
    )
    .slice(0, 6);
  const rawBySeries = Object.fromEntries(
    visible.map((method) => [
      method.tradeMethod,
      YEARS.map((year) => {
        const match = method.years.find((item) => item.year === year);
        return Number(match?.count ?? 0);
      }),
    ]),
  );

  return {
    ...buildBaseOption(),
    tooltip: {
      ...buildNormalizedTooltip(rawBySeries, mode),
      axisPointer: { type: "shadow" },
    },
    legend: {
      ...buildBaseOption().legend,
      data: visible.map((method) => method.tradeMethod),
    },
    xAxis: categoryAxis([...YEARS]),
    yAxis: scaleAxis(mode),
    series: visible.map((method, index) => ({
      name: method.tradeMethod,
      type: "bar",
      stack: "trade-methods",
      itemStyle: { color: colorByIndex(index) },
      data: scaleSeries(rawBySeries[method.tradeMethod] ?? [], mode).map(
        (value) => (mode === "log" && value <= 0 ? 1 : value),
      ),
    })),
  } as echarts.EChartsOption;
}

function totalIndicatorCount(region: { indicators: Array<{ count: bigint }> }) {
  return region.indicators.reduce(
    (sum, indicator) => sum + Number(indicator.count),
    0,
  );
}

function uniqueIndicatorLabels(
  regions: Array<{ indicators: Array<{ label: string }> }>,
) {
  return [
    ...new Set(
      regions.flatMap((region) =>
        region.indicators.map((indicator) => indicator.label),
      ),
    ),
  ];
}

function indicatorColorByLabel(
  regions: Array<{ indicators: Array<{ label: string; indicator: string }> }>,
  label: string,
) {
  const match = regions
    .flatMap((region) => region.indicators)
    .find((indicator) => indicator.label === label);
  return INDICATOR_COLORS[match?.indicator ?? ""] ?? COLORS.slate;
}

function totalYearCount(years: Array<{ count: bigint }>) {
  return years.reduce((sum, item) => sum + Number(item.count), 0);
}

function colorByIndex(index: number) {
  const palette = [
    COLORS.blue,
    COLORS.green,
    COLORS.amber,
    COLORS.violet,
    COLORS.cyan,
    COLORS.red,
  ];
  return palette[index % palette.length];
}

function formatCompact(value: number) {
  return new Intl.NumberFormat("ru-RU", {
    notation: value >= 10000 ? "compact" : "standard",
    maximumFractionDigits: value >= 10000 ? 1 : 0,
  }).format(value);
}

function formatFull(value: number) {
  return new Intl.NumberFormat("ru-RU").format(value);
}

import type * as echarts from "echarts";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";

const FIRST_PUBLIC_YEAR = 2016;
const CURRENT_YEAR = new Date().getFullYear();
const YEARS = Array.from(
  { length: CURRENT_YEAR - FIRST_PUBLIC_YEAR + 1 },
  (_, index) => FIRST_PUBLIC_YEAR + index,
);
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
const PUBLIC_REGION_EXCLUDED_INDICATORS = new Set(["JOINT_BIDDERS"]);
export type ChartScaleMode = "raw" | "normalized" | "log";
type CountValue = bigint | number | string;
export type PublicAnalyticsCopy = {
  contracts: string;
  customers: string;
  suppliers: string;
  tooltipNormalized: string;
  regionIndicatorsTitle: string;
  regionFallback: (id: number) => string;
};

type ChartFormatterItem = {
  axisValueLabel?: string;
  seriesName?: string;
  dataIndex?: number;
  value?: string | number;
  marker?: string;
  data?: unknown;
};

function asFormatterItem(value: unknown): ChartFormatterItem | null {
  return value != null && typeof value === "object" ? value : null;
}

function asHeatmapData(value: unknown) {
  if (value == null || typeof value !== "object") return null;
  const data = value as Record<string, unknown>;
  return {
    raw: typeof data.raw === "number" ? data.raw : 0,
    indicator: typeof data.indicator === "string" ? data.indicator : "",
    region: typeof data.region === "string" ? data.region : "",
  };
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

function valueAxis(locale: Locale) {
  return {
    type: "value",
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: {
      color: "#64748b",
      fontSize: 11,
      formatter: (value: number) => formatCompact(value, locale),
    },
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

function scaleAxis(mode: ChartScaleMode, locale: Locale) {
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
      axisLabel: {
        color: "#64748b",
        fontSize: 11,
        formatter: (value: number) => formatCompact(value, locale),
      },
      splitLine: { lineStyle: { color: "rgba(148,163,184,0.22)" } },
    } as echarts.YAXisComponentOption;
  }
  return valueAxis(locale);
}

function buildNormalizedTooltip(
  labelsBySeries: Record<string, number[]>,
  mode: ChartScaleMode,
  locale: Locale,
  copy: PublicAnalyticsCopy,
  suffix = "",
) {
  const labelForMode = mode === "normalized" ? copy.tooltipNormalized : "";
  return {
    ...buildBaseOption().tooltip,
    trigger: "axis",
    confine: true,
    formatter: (params: unknown) => {
      const items = (Array.isArray(params) ? params : [params])
        .map(asFormatterItem)
        .filter((item): item is ChartFormatterItem => item != null);
      const axisLabel = items[0]?.axisValueLabel ?? "";
      const rows = items.map((item) => {
        const seriesName = item.seriesName ?? "";
        const raw = labelsBySeries[seriesName]?.[item.dataIndex ?? -1];
        const rawLabel = raw != null ? formatFull(raw, locale) : "—";
        const valueLabel =
          mode === "normalized"
            ? `${item.value ?? 0}%`
            : `${rawLabel}${suffix}`;
        if (mode === "normalized") {
          return `${item.marker ?? ""}${seriesName}: ${valueLabel} (${labelForMode}: ${rawLabel}${suffix})`;
        }
        return `${item.marker ?? ""}${seriesName}: ${valueLabel}`;
      });
      return [axisLabel, ...rows].join("<br/>");
    },
  };
}

export function buildMarketOption(
  years: Array<{
    year: number;
    contractCount: bigint | number | string;
    uniqueCustomers: bigint | number | string;
    uniqueSuppliers: bigint | number | string;
  }>,
  mode: ChartScaleMode,
  copy: PublicAnalyticsCopy,
  locale: Locale,
) {
  const sorted = [...years].sort((a, b) => a.year - b.year);
  const contracts = sorted.map((item) => Number(item.contractCount));
  const customers = sorted.map((item) => Number(item.uniqueCustomers));
  const suppliers = sorted.map((item) => Number(item.uniqueSuppliers));

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip(
      {
        [copy.contracts]: contracts,
        [copy.customers]: customers,
        [copy.suppliers]: suppliers,
      },
      mode,
      locale,
      copy,
    ),
    legend: {
      ...buildBaseOption().legend,
      data: [copy.contracts, copy.customers, copy.suppliers],
    },
    xAxis: categoryAxis(sorted.map((item) => item.year)),
    yAxis: scaleAxis(mode, locale),
    series: [
      {
        name: copy.contracts,
        type: "bar",
        barMaxWidth: 44,
        itemStyle: { color: COLORS.blue },
        data: scaleSeries(contracts, mode).map((value) =>
          mode === "log" && value <= 0 ? 1 : value,
        ),
      },
      {
        name: copy.customers,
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
        name: copy.suppliers,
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

export function buildIndicatorYearOption(
  indicators: Array<{
    indicator: string;
    label: string;
    years: Array<{ year: number; count: CountValue }>;
  }>,
  mode: ChartScaleMode,
  locale: Locale,
  copy: PublicAnalyticsCopy,
) {
  const localizedIndicators = indicators.map((indicator) => ({
    ...indicator,
    label: localizeIndicatorLabel(indicator.label),
  }));
  const rawBySeries = Object.fromEntries(
    localizedIndicators.map((indicator) => [
      indicator.label,
      YEARS.map((year) => {
        const match = indicator.years.find((item) => item.year === year);
        return Number(match?.count ?? 0);
      }),
    ]),
  );

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip(rawBySeries, mode, locale, copy),
    legend: {
      ...buildBaseOption().legend,
      top: 10,
      data: localizedIndicators.map((indicator) => indicator.label),
    },
    grid: {
      ...buildBaseOption().grid,
      top: 116,
      bottom: 64,
    },
    xAxis: categoryAxis([...YEARS]),
    yAxis: scaleAxis(mode, locale),
    series: localizedIndicators.map((indicator) => ({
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
      data: scaleSeries(rawBySeries[indicator.label] ?? [], mode).map((value) =>
        mode === "log" && value <= 0 ? 1 : value,
      ),
    })),
  } as echarts.EChartsOption;
}

export function buildRegionOption(
  regions: Array<{
    regionName: string;
    regionId: number;
    indicators: Array<{ label: string; count: CountValue; indicator: string }>;
  }>,
  locale: Locale,
  copy: PublicAnalyticsCopy,
) {
  const publicRegions = regions.map((region) => ({
    ...region,
    indicators: region.indicators.filter(
      (indicator) =>
        !PUBLIC_REGION_EXCLUDED_INDICATORS.has(indicator.indicator),
    ),
  }));
  const visible = publicRegions
    .sort(
      (left, right) => totalIndicatorCount(right) - totalIndicatorCount(left),
    )
    .slice(0, 10);

  const labels = uniqueIndicatorLabels(visible).map((label) =>
    localizeIndicatorLabel(label),
  );
  const regionNames = visible.map(
    (region) =>
      localizeRegionName(region.regionName, region.regionId) ||
      copy.regionFallback(region.regionId),
  );
  const values = visible.flatMap((region, regionIndex) =>
    labels.map((label, indicatorIndex) => {
      const match = region.indicators.find(
        (indicator) => localizeIndicatorLabel(indicator.label) === label,
      );
      const raw = Number(match?.count ?? 0);
      return {
        value: [
          indicatorIndex,
          regionIndex,
          raw <= 0 ? 0 : Math.log10(raw + 1),
        ],
        raw,
        indicator: label,
        region: regionNames[regionIndex],
      };
    }),
  );
  const maxValue = Math.max(
    ...values.map((item) => Number(item.value[2] ?? 0)),
    1,
  );

  return {
    ...buildBaseOption(),
    tooltip: {
      ...buildBaseOption().tooltip,
      trigger: "item",
      confine: true,
      formatter: (params: unknown) => {
        const item = asFormatterItem(params);
        const data = asHeatmapData(item?.data);
        if (!data) return "";
        return [
          data.region,
          `${item?.marker ?? ""}${data.indicator}: ${formatFull(data.raw, locale)}`,
        ].join("<br/>");
      },
    },
    legend: { show: false },
    grid: {
      ...buildBaseOption().grid,
      top: 96,
      right: 48,
      bottom: 112,
      left: 156,
    },
    xAxis: {
      type: "category",
      data: labels,
      axisLine: { lineStyle: { color: "#cbd5e1" } },
      axisTick: { show: false },
      axisLabel: {
        color: "#64748b",
        fontSize: 11,
        interval: 0,
        rotate: 28,
        width: 120,
        overflow: "truncate",
      },
    },
    yAxis: {
      type: "category",
      data: regionNames,
      axisLine: { lineStyle: { color: "#cbd5e1" } },
      axisTick: { show: false },
      axisLabel: { color: "#64748b", fontSize: 11 },
    },
    visualMap: {
      min: 0,
      max: maxValue,
      show: false,
      inRange: {
        color: ["#0f172a", "#164e63", "#0891b2", "#f59e0b", "#dc2626"],
      },
    },
    series: [
      {
        name: copy.regionIndicatorsTitle,
        type: "heatmap",
        data: values,
        label: {
          show: true,
          color: "#f8fafc",
          fontSize: 10,
          formatter: (params: unknown) => {
            const raw = asHeatmapData(asFormatterItem(params)?.data)?.raw ?? 0;
            return raw > 0 ? formatCompact(raw, locale) : "";
          },
        },
        emphasis: {
          itemStyle: {
            borderColor: "#f8fafc",
            borderWidth: 1,
          },
        },
      },
    ],
  } as echarts.EChartsOption;
}

export function buildRegionalTrendOption(
  regionalTrends:
    | {
        indicators: Array<{
          label: string;
          indicator: string;
          years: Array<{ year: number; count: CountValue }>;
        }>;
        contractsByYears: Array<{ year: number; count: CountValue }>;
      }
    | undefined,
  mode: ChartScaleMode,
  locale: Locale,
  copy: PublicAnalyticsCopy,
) {
  const rawContracts = YEARS.map((year) => {
    const match = regionalTrends?.contractsByYears.find(
      (item) => item.year === year,
    );
    return Number(match?.count ?? 0);
  });
  const shownIndicators = (regionalTrends?.indicators ?? []).slice(0, 5);
  const rawBySeries = Object.fromEntries([
    [copy.contracts, rawContracts],
    ...shownIndicators.map((indicator) => [
      localizeIndicatorLabel(indicator.label),
      YEARS.map((year) => {
        const match = indicator.years.find((item) => item.year === year);
        return Number(match?.count ?? 0);
      }),
    ]),
  ]);

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip(rawBySeries, mode, locale, copy),
    legend: {
      ...buildBaseOption().legend,
      data: [
        copy.contracts,
        ...shownIndicators.map((indicator) =>
          localizeIndicatorLabel(indicator.label),
        ),
      ],
    },
    xAxis: categoryAxis([...YEARS]),
    yAxis: [scaleAxis(mode, locale), scaleAxis(mode, locale)],
    series: [
      {
        name: copy.contracts,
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
        name: localizeIndicatorLabel(indicator.label),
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
          (rawBySeries[localizeIndicatorLabel(indicator.label)] as
            | number[]
            | undefined) ?? [],
          mode,
        ).map((value) => (mode === "log" && value <= 0 ? 1 : value)),
      })) ?? []),
    ],
  } as echarts.EChartsOption;
}

export function buildTradeMethodOption(
  methods: Array<{
    tradeMethod: string;
    tradeMethodKk?: string;
    years: Array<{ year: number; count: CountValue }>;
  }>,
  mode: ChartScaleMode,
  locale: Locale,
  copy: PublicAnalyticsCopy,
) {
  const visible = [...methods]
    .sort(
      (left, right) => totalYearCount(right.years) - totalYearCount(left.years),
    )
    .slice(0, 6);
  const rawBySeries = Object.fromEntries(
    visible.map((method) => {
      const label = localizeTradeMethod(method);
      return [
        label,
        YEARS.map((year) => {
          const match = method.years.find((item) => item.year === year);
          return Number(match?.count ?? 0);
        }),
      ];
    }),
  );
  const labels = visible.map((method) => localizeTradeMethod(method));

  return {
    ...buildBaseOption(),
    tooltip: {
      ...buildNormalizedTooltip(rawBySeries, mode, locale, copy),
      axisPointer: { type: "shadow" },
    },
    legend: {
      ...buildBaseOption().legend,
      data: labels,
    },
    xAxis: categoryAxis([...YEARS]),
    yAxis: scaleAxis(mode, locale),
    series: visible.map((_, index) => ({
      name: labels[index],
      type: "bar",
      stack: "trade-methods",
      itemStyle: { color: colorByIndex(index) },
      data: scaleSeries(rawBySeries[labels[index] ?? ""] ?? [], mode).map(
        (value) => (mode === "log" && value <= 0 ? 1 : value),
      ),
    })),
  } as echarts.EChartsOption;
}

function localizeTradeMethod(method: {
  tradeMethod: string;
  tradeMethodKk?: string;
}) {
  switch (method.tradeMethod.trim()) {
    case "Из одного источника путем прямого заключения договора":
      return m.trade_method_single_source_direct();
    case "Запрос ценовых предложений":
      return m.trade_method_price_request();
    case "Из одного источника по несостоявшимся закупкам":
      return m.trade_method_single_source_failed();
    case "Открытый конкурс":
      return m.trade_method_open_tender();
    case "Аукцион (до 2022)":
      return m.trade_method_auction_before_2022();
    case "Через товарные биржи":
      return m.trade_method_commodity_exchange();
    default:
      return method.tradeMethodKk || method.tradeMethod;
  }
}

function totalIndicatorCount(region: {
  indicators: Array<{ count: CountValue }>;
}) {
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

function totalYearCount(years: Array<{ count: CountValue }>) {
  return years.reduce((sum, item) => sum + Number(item.count), 0);
}

export function colorByIndex(index: number) {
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

function formatCompact(value: number, locale: Locale = "ru") {
  return new Intl.NumberFormat(intlLocale(locale), {
    notation: value >= 10000 ? "compact" : "standard",
    maximumFractionDigits: value >= 10000 ? 1 : 0,
  }).format(value);
}

function formatFull(value: number, locale: Locale = "ru") {
  return new Intl.NumberFormat(intlLocale(locale)).format(value);
}

function intlLocale(locale: Locale) {
  if (locale === "kk") return "kk-KZ";
  if (locale === "en") return "en-US";
  return "ru-RU";
}

function localizeIndicatorLabel(label: string) {
  switch (label.trim()) {
    case "Изменение суммы контракта":
    case "Увеличение суммы договора":
      return m.indicator_contract_sum_increase();
    case "Дробление контракта":
    case "Фрагментация договора":
      return m.indicator_contract_fragmentation();
    case "Супер-демпинг":
    case "Сверх демпинговые договора":
      return m.indicator_super_dumping();
    case "Минимальный демпинг":
    case "Минимальные демпинговые договора":
      return m.indicator_minimal_dumping();
    case "Ускоренные платежи":
    case "Ускоренное согласование оплаты":
      return m.indicator_accelerated_payments();
    case "Аномальные цены":
      return m.indicator_anomalous_prices();
    case "Интенсивность партнёрства":
    case "Анализ интенсивности партнерства":
      return m.indicator_partnership_intensity();
    case "Совместные участники":
    case "Частые совместные участники":
      return m.indicator_joint_bidders();
    default:
      return label.trim();
  }
}

export function localizeRegionName(name: string, id: number) {
  switch (id) {
    case 1:
      return m.region_astana();
    case 2:
      return m.region_almaty();
    case 3:
      return m.region_shymkent();
    case 4:
      return m.region_akmola();
    case 5:
      return m.region_aktobe();
    case 6:
      return m.region_almaty_region();
    case 7:
      return m.region_atyrau();
    case 8:
      return m.region_east_kazakhstan();
    case 9:
      return m.region_zhambyl();
    case 10:
      return m.region_west_kazakhstan();
    case 11:
      return m.region_karaganda();
    case 12:
      return m.region_kostanay();
    case 13:
      return m.region_kyzylorda();
    case 14:
      return m.region_mangystau();
    case 15:
      return m.region_pavlodar();
    case 16:
      return m.region_north_kazakhstan();
    case 17:
      return m.region_turkestan();
    case 18:
      return m.region_abai();
    case 19:
      return m.region_jetisu();
    case 20:
      return m.region_ulytau();
    default:
      return name;
  }
}

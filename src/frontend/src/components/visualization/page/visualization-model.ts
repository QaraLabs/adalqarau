import type {
  EChartsOption,
  XAxisComponentOption,
  YAxisComponentOption,
} from "echarts";
import type {
  IndicatorYearData,
  MarketYearStats,
  RegionIndicatorData,
  TradeMethodData,
  YearCount,
} from "@/lib/api/visualization";
import { formatNumber } from "@/lib/formatters";
import type { BaseCounts } from "@/lib/indicator-rates";
import type { Locale } from "@/lib/locale";
import { localizedTradeMethodName } from "@/lib/localized-domain";
import { parseMessageJson } from "@/lib/message-json";
import type {
  IndicatorAnalyticsKey,
  IndicatorFamily,
} from "@/lib/product-catalog";
import {
  PRODUCT_INDICATORS,
  PRODUCT_INDICATORS_BY_FAMILY,
} from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";
import type { VisualizationPageTab } from "./visualization-route";
import { graphic } from "./echarts-runtime";

export const CHART_COLORS = {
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

function getIndicatorLabels(): Record<string, string> {
  return Object.fromEntries(
    PRODUCT_INDICATORS.map((indicator) => [
      indicator.analyticsKey,
      indicator.message(),
    ]),
  );
}

export function getVisualizationCopy(): VisualizationCopy {
  return {
    title: m.visualization_title(),
    description: m.visualization_description(),
    pageTabs: parseMessageJson<Record<VisualizationPageTab, string>>(
      m.visualization_page_tabs_json(),
    ),
    showCurrentYear: (year: number) =>
      m.visualization_show_current_year({ year }),
    all: m.visualization_all(),
    clear: m.visualization_clear(),
    contracts: m.visualization_contracts(),
    contractsTotal: m.visualization_contracts_total(),
    customers: m.visualization_customers(),
    suppliers: m.visualization_suppliers(),
    risk60: m.visualization_risk60(),
    open: m.visualization_open(),
    openGroups: m.visualization_open_groups(),
    marketByYearTitle: m.visualization_market_by_year_title(),
    marketByYearDescription: m.visualization_market_by_year_description(),
    cumulativeMarketTitle: m.visualization_cumulative_market_title(),
    cumulativeMarketDescription:
      m.visualization_cumulative_market_description(),
    checkContractsTitle: m.visualization_check_contracts_title(),
    checkContractsFallback: m.visualization_check_contracts_fallback(),
    contractsInSample: (year: number, count: string) =>
      m.visualization_contracts_in_sample({ year, count }),
    highRisksFirst: m.visualization_high_risks_first(),
    yearToYear: (value: string) => m.visualization_year_to_year({ value }),
    inspectCompanyTitle: m.visualization_inspect_company_title(),
    inspectCompanyDescription: m.visualization_inspect_company_description(),
    inspectCompanyMeta: m.visualization_inspect_company_meta(),
    companySearch: m.visualization_company_search(),
    signalsTitle: m.visualization_signals_title(),
    signalsDescription: m.visualization_signals_description(),
    signalsMeta: m.visualization_signals_meta(),
    indicatorTrendsSection: m.visualization_indicator_trends_section(),
    loadError: m.visualization_load_error(),
    noIndicatorData: m.visualization_no_indicator_data(),
    suspiciousContractsTitle: m.visualization_suspicious_contracts_title(),
    suspiciousContractsDescription:
      m.visualization_suspicious_contracts_description(),
    suspiciousContractsMeta: m.visualization_suspicious_contracts_meta(),
    regionalAnalysisSection: m.visualization_regional_analysis_section(),
    indicatorsByRegionTitle: m.visualization_indicators_by_region_title(),
    regionalTrendsTitle: m.visualization_regional_trends_title(),
    selectRegion: m.visualization_select_region(),
    unspecifiedRegion: m.visualization_unspecified_region(),
    regionFallback: (id: number) => m.visualization_region_fallback({ id }),
    noRegionData: m.visualization_no_region_data(),
    tradeMethodsSection: m.visualization_trade_methods_section(),
    chooseMethods: m.visualization_choose_methods(),
    contractsByMethodTitle: m.visualization_contracts_by_method_title(),
    contractsByMethodDescription:
      m.visualization_contracts_by_method_description(),
    methodShareTitle: m.visualization_method_share_title(),
    methodShareDescription: m.visualization_method_share_description(),
    topTradeMethodTitle: m.visualization_top_trade_method_title(),
    noTradeMethodSelected: m.visualization_no_trade_method_selected(),
    tradeMethodPeak: (year: number) =>
      m.visualization_trade_method_peak({ year }),
    tradeMethodFilterMeta: m.visualization_trade_method_filter_meta(),
    tradeMethodFallback: (index: number) =>
      m.visualization_trade_method_fallback({ index: index + 1 }),
    jointBiddersTitle: m.visualization_joint_bidders_title(),
    jointBiddersDescription: m.visualization_joint_bidders_description(),
    jointBiddersMeta: m.visualization_joint_bidders_meta(),
    groupDetailsTitle: m.visualization_group_details_title(),
    groupDetailsDescription: m.visualization_group_details_description(),
    yearManualMeta: m.visualization_year_manual_meta(),
    contractCount: (count: string) => m.visualization_contract_count({ count }),
    moreItems: (count: number) => m.visualization_more_items({ count }),
    tabs: {
      costPrices: m.indicator_group_cost_prices(),
      planningFragmentation: m.indicator_group_planning_fragmentation(),
      relationshipsConcentration:
        m.indicator_group_relationships_concentration(),
      paymentsExecution: m.indicator_group_payments_execution(),
    },
    indicators: getIndicatorLabels(),
  };
}

type IndicatorKey = string;
type RegionLabels = Record<number, string>;
export type VisualizationCopy = {
  title: string;
  description: string;
  pageTabs: Record<VisualizationPageTab, string>;
  showCurrentYear: (year: number) => string;
  all: string;
  clear: string;
  contracts: string;
  contractsTotal: string;
  customers: string;
  suppliers: string;
  risk60: string;
  open: string;
  openGroups: string;
  marketByYearTitle: string;
  marketByYearDescription: string;
  cumulativeMarketTitle: string;
  cumulativeMarketDescription: string;
  checkContractsTitle: string;
  checkContractsFallback: string;
  contractsInSample: (year: number, count: string) => string;
  highRisksFirst: string;
  yearToYear: (value: string) => string;
  inspectCompanyTitle: string;
  inspectCompanyDescription: string;
  inspectCompanyMeta: string;
  companySearch: string;
  signalsTitle: string;
  signalsDescription: string;
  signalsMeta: string;
  indicatorTrendsSection: string;
  loadError: string;
  noIndicatorData: string;
  suspiciousContractsTitle: string;
  suspiciousContractsDescription: string;
  suspiciousContractsMeta: string;
  regionalAnalysisSection: string;
  indicatorsByRegionTitle: string;
  regionalTrendsTitle: string;
  selectRegion: string;
  unspecifiedRegion: string;
  regionFallback: (id: number) => string;
  noRegionData: string;
  tradeMethodsSection: string;
  chooseMethods: string;
  contractsByMethodTitle: string;
  contractsByMethodDescription: string;
  methodShareTitle: string;
  methodShareDescription: string;
  topTradeMethodTitle: string;
  noTradeMethodSelected: string;
  tradeMethodPeak: (year: number) => string;
  tradeMethodFilterMeta: string;
  tradeMethodFallback: (index: number) => string;
  jointBiddersTitle: string;
  jointBiddersDescription: string;
  jointBiddersMeta: string;
  groupDetailsTitle: string;
  groupDetailsDescription: string;
  yearManualMeta: string;
  contractCount: (count: string) => string;
  moreItems: (count: number) => string;
  tabs: Record<IndicatorFamily, string>;
  indicators: Record<IndicatorKey, string>;
};

const AXIS_COLOR = "#9ca3af";
const SPLIT_LINE_COLOR = "rgba(255,255,255,0.12)";
const TOOLTIP_BG = "rgba(17,24,39,0.96)";
const TOOLTIP_BORDER = "rgba(255,255,255,0.08)";

function getChartBaseOption(): EChartsOption {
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
  } as XAxisComponentOption;
}

function valueAxis(extra: Record<string, unknown> = {}) {
  return {
    type: "value",
    axisLine: { show: false },
    axisLabel: { color: AXIS_COLOR, fontSize: 11 },
    axisTick: { show: false },
    splitLine: { lineStyle: { color: SPLIT_LINE_COLOR } },
    ...extra,
  } as YAxisComponentOption;
}

export function buildMarketGrowthChart(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
  copy: VisualizationCopy,
): EChartsOption {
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
      data: [copy.contracts, copy.suppliers, copy.customers],
      bottom: 0,
    },
    xAxis: categoryAxis(sorted.map((item) => item.year)),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: [
      {
        name: copy.contracts,
        type: "bar",
        barMaxWidth: 54,
        itemStyle: { color: SEMANTIC_COLORS.contracts },
        data: sorted.map((item) => Number(item.contractCount)),
      },
      {
        name: copy.suppliers,
        type: "bar",
        barMaxWidth: 18,
        itemStyle: { color: SEMANTIC_COLORS.suppliers },
        data: sorted.map((item) => Number(item.uniqueSuppliers)),
      },
      {
        name: copy.customers,
        type: "bar",
        barMaxWidth: 18,
        itemStyle: { color: SEMANTIC_COLORS.customers },
        data: sorted.map((item) => Number(item.uniqueCustomers)),
      },
    ],
  };
}

export function buildCumulativeMarketChart(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
  copy: VisualizationCopy,
): EChartsOption {
  const sorted = filterYearSeries(years, showCurrentYear, currentYear).sort(
    (a, b) => a.year - b.year,
  );
  let contracts = 0;

  // Only contracts are accumulated. Yearly unique supplier and customer counts
  // overlap across years, so their running sum would overstate the total.
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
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
        name: copy.contracts,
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
          color: new graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: "rgba(59,130,246,0.22)" },
            { offset: 1, color: "rgba(59,130,246,0.03)" },
          ]),
        },
        data: sorted.map((item) => {
          contracts += Number(item.contractCount);
          return contracts;
        }),
      },
    ],
  };
}

export function buildTradeMethodStackedBarChart(
  methods: TradeMethodData[],
  colorMap: Map<string, string>,
  showCurrentYear: boolean,
  currentYear: number,
  locale: Locale,
  copy: VisualizationCopy,
): EChartsOption {
  const years = getTradeMethodYears(methods, showCurrentYear, currentYear);
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
      confine: true,
      appendToBody: true,
      formatter: (params: unknown) =>
        formatTradeMethodTooltip(params, false, copy),
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
      data: methods.map((method) => getTradeMethodDisplayName(method, locale)),
    },
    xAxis: categoryAxis(years),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: methods.map((method, index) => ({
      name:
        getTradeMethodDisplayName(method, locale) ||
        copy.tradeMethodFallback(index),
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

export function buildTradeMethodAreaChart(
  methods: TradeMethodData[],
  colorMap: Map<string, string>,
  showCurrentYear: boolean,
  currentYear: number,
  locale: Locale,
  copy: VisualizationCopy,
): EChartsOption {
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
      formatter: (params: unknown) =>
        formatTradeMethodTooltip(params, true, copy),
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
      data: methods.map((method) => getTradeMethodDisplayName(method, locale)),
    },
    xAxis: categoryAxis(years, { boundaryGap: false }),
    yAxis: valueAxis({
      max: 100,
      axisLabel: { color: AXIS_COLOR, formatter: "{value}%" },
    }),
    series: methods.map((method, index) => ({
      name:
        getTradeMethodDisplayName(method, locale) ||
        copy.tradeMethodFallback(index),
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

export function getLatestMarketYear(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return filterYearSeries(years, showCurrentYear, currentYear).sort(
    (left, right) => right.year - left.year,
  )[0];
}

export function getMarketGrowth(years: MarketYearStats[], year: number) {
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

export function getTopTradeMethod(
  methods: TradeMethodData[],
  showCurrentYear: boolean,
  currentYear: number,
  locale: Locale,
) {
  return methods
    .flatMap((method) =>
      filterYearSeries(method.years, showCurrentYear, currentYear).map(
        (year) => ({
          tradeMethod: method.tradeMethod,
          tradeMethodKk: method.tradeMethodKk,
          displayName: getTradeMethodDisplayName(method, locale),
          year: year.year,
          count: Number(year.count ?? 0),
        }),
      ),
    )
    .filter((item) => item.tradeMethod && item.count > 0)
    .sort((left, right) => right.count - left.count)[0];
}

export function getRegionName(
  regions: RegionIndicatorData[],
  regionId: number,
  copy: VisualizationCopy,
  regionLabels: RegionLabels,
) {
  const region = regions.find((item) => item.regionId === regionId);
  return region ? getRegionDisplayName(region, copy, regionLabels) : undefined;
}

export function getRegionDisplayName(
  region: RegionIndicatorData,
  copy: VisualizationCopy,
  regionLabels: RegionLabels,
) {
  return (
    regionLabels[region.regionId] ||
    region.regionName ||
    (region.regionId === 0
      ? copy.unspecifiedRegion
      : copy.regionFallback(region.regionId))
  );
}

/** The localized indicator label, falling back to the API label. */
export function getIndicatorLabel(
  indicator: string,
  label: string | undefined,
  copy: VisualizationCopy,
) {
  return copy.indicators[indicator] || label || indicator;
}

const INDICATOR_KEYS: ReadonlySet<string> = new Set(
  PRODUCT_INDICATORS.map((indicator) => indicator.analyticsKey),
);

export function isIndicatorKey(value: string): value is IndicatorAnalyticsKey {
  return INDICATOR_KEYS.has(value);
}

export function getFamilyIndicators(
  family: IndicatorFamily,
): readonly IndicatorAnalyticsKey[] {
  return PRODUCT_INDICATORS_BY_FAMILY[family].map(
    (indicator) => indicator.analyticsKey,
  );
}

/** Years to plot, ascending, without the partial current year when hidden. */
export function getVisibleYears(
  years: Iterable<number>,
  showCurrentYear: boolean,
  currentYear: number,
) {
  return Array.from(new Set(years))
    .filter((year) => showCurrentYear || year !== currentYear)
    .sort((left, right) => left - right);
}

/** Findings per year for one indicator; absent years stay absent. */
export function getIndicatorCountsByYear(
  indicator: IndicatorYearData | undefined,
): Map<number, number> {
  return new Map(
    (indicator?.years ?? []).map((item) => [item.year, Number(item.count)]),
  );
}

type BaseCountFields = {
  contracts10mCount: bigint;
  items100kCount: bigint;
  uniquePairsCount: bigint;
};

/** Rate bases carried on a market-year or region row. */
export function getBaseCounts(row: BaseCountFields): BaseCounts {
  return {
    contracts10m: Number(row.contracts10mCount),
    items100k: Number(row.items100kCount),
    uniquePairs: Number(row.uniquePairsCount),
  };
}

export function getMarketBasesByYear(
  years: readonly MarketYearStats[],
): Map<number, BaseCounts> {
  return new Map(years.map((year) => [year.year, getBaseCounts(year)]));
}

/** Rate bases per year from the regional-trends base series. */
export function getRegionalBasesByYear(trends: {
  contracts10mByYears: readonly YearCount[];
  items100kByYears: readonly YearCount[];
  uniquePairsByYears: readonly YearCount[];
}): Map<number, BaseCounts> {
  const bases = new Map<number, BaseCounts>();
  const add = (series: readonly YearCount[], key: keyof BaseCounts) => {
    for (const item of series) {
      bases.set(item.year, {
        ...bases.get(item.year),
        [key]: Number(item.count),
      });
    }
  };
  add(trends.contracts10mByYears, "contracts10m");
  add(trends.items100kByYears, "items100k");
  add(trends.uniquePairsByYears, "uniquePairs");
  return bases;
}

export function getTradeMethodDisplayName(
  method: { tradeMethod?: string | null; tradeMethodKk?: string | null },
  locale: Locale,
) {
  return localizedTradeMethodName(
    method.tradeMethod,
    method.tradeMethodKk,
    locale,
  );
}

export function formatSignedPercent(value: number) {
  const formatted = `${Math.abs(value).toFixed(1)}%`;
  if (value > 0) return `+${formatted}`;
  if (value < 0) return `-${formatted}`;
  return "0%";
}

export function sumYearCounts(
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

export function generateDistinctColor(index: number, total: number) {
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

function formatTradeMethodTooltip(
  params: unknown,
  isPercent: boolean,
  copy: VisualizationCopy,
) {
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
    html += `<span style="color:${AXIS_COLOR}">${copy.moreItems(items.length - visibleItems.length)}</span>`;
  }

  return html;
}

import * as echarts from "echarts";
import type {
  IndicatorYearData,
  MarketYearStats,
  RegionIndicatorData,
  TradeMethodData,
  YearCount,
} from "@/lib/api/visualization";
import { formatNumber } from "@/lib/formatters";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";

export type IndicatorType =
  | "all"
  | "costPrices"
  | "planningFragmentation"
  | "relationshipsConcentration"
  | "paymentsExecution";
export const VISUALIZATION_PAGE_TABS = [
  "overview",
  "risk",
  "regions",
  "methods",
  "networks",
] as const;
export type VisualizationPageTab = (typeof VISUALIZATION_PAGE_TABS)[number];
export type VisualizationSearch = {
  tab?: VisualizationPageTab;
};

type IndicatorRoute =
  | "/indicators/contract-sum-increase"
  | "/indicators/contract-fragmentation"
  | "/indicators/super-dumping"
  | "/indicators/minimal-dumping"
  | "/indicators/accelerated-payments"
  | "/indicators/anomalous-prices"
  | "/indicators/partnership-intensity"
  | "/indicators/joint-bidders"
  | "/indicators/seasonal-year-end-spike"
  | "/indicators/duplicate-plan-costs"
  | "/indicators/unit-quantity-anomalies"
  | "/indicators/roadmap-signals"
  | "/suspicious-contracts";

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

const COST_PRICE_INDICATORS = [
  "CONTRACT_SUM_INCREASE",
  "SUPER_DUMPING",
  "MINIMAL_DUMPING",
  "ANOMALOUS_PRICES",
  "UNIT_QUANTITY_ANOMALIES",
];

const PLANNING_FRAGMENTATION_INDICATORS = [
  "CONTRACT_FRAGMENTATION",
  "DUPLICATE_PLAN_COSTS",
  "REPEATED_NEED",
  "MULTI_SUPPLIER_FRAGMENTATION",
];

const RELATIONSHIPS_CONCENTRATION_INDICATORS = [
  "PARTNERSHIP_INTENSITY",
  "JOINT_BIDDERS",
  "DIRECT_AWARD_CONCENTRATION",
  "SHARED_SUPPLIER_CONTACTS",
];

const PAYMENTS_EXECUTION_INDICATORS = [
  "ACCELERATED_PAYMENTS",
  "SEASONAL_YEAR_END_SPIKE",
  "PAYMENT_WITHOUT_ACT",
  "ANOMALOUS_PREPAYMENT",
];

const INDICATORS_BY_TYPE: Record<Exclude<IndicatorType, "all">, string[]> = {
  costPrices: COST_PRICE_INDICATORS,
  planningFragmentation: PLANNING_FRAGMENTATION_INDICATORS,
  relationshipsConcentration: RELATIONSHIPS_CONCENTRATION_INDICATORS,
  paymentsExecution: PAYMENTS_EXECUTION_INDICATORS,
};

const INDICATOR_ROUTES: Record<string, IndicatorRoute> = {
  CONTRACT_SUM_INCREASE: "/indicators/contract-sum-increase",
  CONTRACT_FRAGMENTATION: "/indicators/contract-fragmentation",
  SUPER_DUMPING: "/indicators/super-dumping",
  MINIMAL_DUMPING: "/indicators/minimal-dumping",
  ACCELERATED_PAYMENTS: "/indicators/accelerated-payments",
  ANOMALOUS_PRICES: "/indicators/anomalous-prices",
  PARTNERSHIP_INTENSITY: "/indicators/partnership-intensity",
  JOINT_BIDDERS: "/indicators/joint-bidders",
  SEASONAL_YEAR_END_SPIKE: "/indicators/seasonal-year-end-spike",
  DUPLICATE_PLAN_COSTS: "/indicators/duplicate-plan-costs",
  UNIT_QUANTITY_ANOMALIES: "/indicators/unit-quantity-anomalies",
  DIRECT_AWARD_CONCENTRATION: "/indicators/roadmap-signals",
  REPEATED_NEED: "/indicators/roadmap-signals",
  MULTI_SUPPLIER_FRAGMENTATION: "/indicators/roadmap-signals",
  PAYMENT_WITHOUT_ACT: "/indicators/roadmap-signals",
  SHARED_SUPPLIER_CONTACTS: "/indicators/roadmap-signals",
  ANOMALOUS_PREPAYMENT: "/indicators/roadmap-signals",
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
  SEASONAL_YEAR_END_SPIKE: CHART_COLORS.indigo,
  DUPLICATE_PLAN_COSTS: CHART_COLORS.gray,
  UNIT_QUANTITY_ANOMALIES: CHART_COLORS.amber,
  DIRECT_AWARD_CONCENTRATION: "#0f766e",
  REPEATED_NEED: "#a21caf",
  MULTI_SUPPLIER_FRAGMENTATION: "#0369a1",
  PAYMENT_WITHOUT_ACT: "#be123c",
  SHARED_SUPPLIER_CONTACTS: "#4d7c0f",
  ANOMALOUS_PREPAYMENT: "#c2410c",
};

export const DEFAULT_HIDDEN_YEAR_INDICATORS = ["ANOMALOUS_PRICES"];

function parseMessageJson<T>(value: string): T {
  const bytes = Uint8Array.from(atob(value), (char) => char.charCodeAt(0));
  return JSON.parse(new TextDecoder().decode(bytes)) as T;
}

function parseIndicatorLabels(value: string): Record<IndicatorKey, string> {
  const decoded = parseMessageJson<unknown>(value);
  if (!decoded || typeof decoded !== "object") {
    throw new Error("Invalid visualization indicator labels");
  }
  const labels: Record<string, unknown> = {
    ...(decoded as Record<string, unknown>),
    DIRECT_AWARD_CONCENTRATION:
      m.suspicious_contracts_factor_direct_award_concentration(),
    REPEATED_NEED: m.suspicious_contracts_factor_repeated_need(),
    MULTI_SUPPLIER_FRAGMENTATION:
      m.suspicious_contracts_factor_multi_supplier_fragmentation(),
    PAYMENT_WITHOUT_ACT: m.suspicious_contracts_factor_payment_without_act(),
    SHARED_SUPPLIER_CONTACTS:
      m.suspicious_contracts_factor_shared_supplier_contacts(),
    ANOMALOUS_PREPAYMENT: m.suspicious_contracts_factor_anomalous_prepayment(),
  };
  return Object.fromEntries(
    Object.keys(INDICATOR_ROUTES).map((indicator) => {
      const label = labels[indicator];
      if (typeof label !== "string") {
        throw new Error(`Missing visualization label for ${indicator}`);
      }
      return [indicator, label];
    }),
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
    openList: m.visualization_open_list(),
    openGroups: m.visualization_open_groups(),
    goToIndicator: m.visualization_go_to_indicator(),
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
    cumulativeSuffix: m.visualization_cumulative_suffix(),
    indicatorTrendsSection: m.visualization_indicator_trends_section(),
    indicatorsByYearTitle: m.visualization_indicators_by_year_title(),
    indicatorsByYearDescription:
      m.visualization_indicators_by_year_description(),
    normalizedValues: m.visualization_normalized_values(),
    logScale: m.visualization_log_scale(),
    normalized: m.visualization_normalized(),
    topYearIndicatorTitle: m.visualization_top_year_indicator_title(),
    noIndicatorData: m.visualization_no_indicator_data(),
    suspiciousContractsTitle: m.visualization_suspicious_contracts_title(),
    suspiciousContractsDescription:
      m.visualization_suspicious_contracts_description(),
    suspiciousContractsMeta: m.visualization_suspicious_contracts_meta(),
    regionalAnalysisSection: m.visualization_regional_analysis_section(),
    indicatorsByRegionTitle: m.visualization_indicators_by_region_title(),
    normalizedRegionDescription:
      m.visualization_normalized_region_description(),
    totalRegionDescription: m.visualization_total_region_description(),
    regionalTrendsTitle: m.visualization_regional_trends_title(),
    normalizedRegionalTrendsDescription:
      m.visualization_normalized_regional_trends_description(),
    regionalTrendsDescription: m.visualization_regional_trends_description(),
    selectRegion: m.visualization_select_region(),
    selectRegionPrompt: m.visualization_select_region_prompt(),
    unspecifiedRegion: m.visualization_unspecified_region(),
    regionFallback: (id: number) => m.visualization_region_fallback({ id }),
    topRegionTitle: m.visualization_top_region_title(),
    noRegionData: m.visualization_no_region_data(),
    openRegionContractsMeta: m.visualization_open_region_contracts_meta(),
    regionContracts: m.visualization_region_contracts(),
    activeIndicator: (region: string) =>
      m.visualization_active_indicator({ region }),
    activeRegionIndicator: m.visualization_active_region_indicator(),
    selectRegionForTrend: m.visualization_select_region_for_trend(),
    tradeMethodsSection: m.visualization_trade_methods_section(),
    chooseMethods: m.visualization_choose_methods(),
    partnershipsByMethodTitle: m.visualization_partnerships_by_method_title(),
    partnershipsByMethodDescription:
      m.visualization_partnerships_by_method_description(),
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
    indicatorStatDescription: (label: string, count: string, year: number) =>
      m.visualization_indicator_stat_description({ label, count, year }),
    indicatorActionMeta: m.visualization_indicator_action_meta(),
    indicatorLoadingMeta: m.visualization_indicator_loading_meta(),
    signalCount: (count: string) => m.visualization_signal_count({ count }),
    indicatorCount: (count: string) =>
      m.visualization_indicator_count({ count }),
    moreItems: (count: number) => m.visualization_more_items({ count }),
    tabs: {
      all: m.visualization_all(),
      costPrices: m.indicator_group_cost_prices(),
      planningFragmentation: m.indicator_group_planning_fragmentation(),
      relationshipsConcentration:
        m.indicator_group_relationships_concentration(),
      paymentsExecution: m.indicator_group_payments_execution(),
    },
    indicators: parseIndicatorLabels(m.visualization_indicators_json()),
  };
}

type IndicatorKey = keyof typeof INDICATOR_ROUTES;
export type RegionLabels = Record<number, string>;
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
  openList: string;
  openGroups: string;
  goToIndicator: string;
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
  cumulativeSuffix: string;
  indicatorTrendsSection: string;
  indicatorsByYearTitle: string;
  indicatorsByYearDescription: string;
  normalizedValues: string;
  logScale: string;
  normalized: string;
  topYearIndicatorTitle: string;
  noIndicatorData: string;
  suspiciousContractsTitle: string;
  suspiciousContractsDescription: string;
  suspiciousContractsMeta: string;
  regionalAnalysisSection: string;
  indicatorsByRegionTitle: string;
  normalizedRegionDescription: string;
  totalRegionDescription: string;
  regionalTrendsTitle: string;
  normalizedRegionalTrendsDescription: string;
  regionalTrendsDescription: string;
  selectRegion: string;
  selectRegionPrompt: string;
  unspecifiedRegion: string;
  regionFallback: (id: number) => string;
  topRegionTitle: string;
  noRegionData: string;
  openRegionContractsMeta: string;
  regionContracts: string;
  activeIndicator: (region: string) => string;
  activeRegionIndicator: string;
  selectRegionForTrend: string;
  tradeMethodsSection: string;
  chooseMethods: string;
  partnershipsByMethodTitle: string;
  partnershipsByMethodDescription: string;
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
  indicatorStatDescription: (
    label: string,
    count: string,
    year: number,
  ) => string;
  indicatorActionMeta: string;
  indicatorLoadingMeta: string;
  signalCount: (count: string) => string;
  indicatorCount: (count: string) => string;
  moreItems: (count: number) => string;
  tabs: Record<IndicatorType, string>;
  indicators: Record<IndicatorKey, string>;
};

const AXIS_COLOR = "#9ca3af";
const SPLIT_LINE_COLOR = "rgba(255,255,255,0.12)";
const TOOLTIP_BG = "rgba(17,24,39,0.96)";
const TOOLTIP_BORDER = "rgba(255,255,255,0.08)";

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

export function buildMarketGrowthChart(
  years: MarketYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
  copy: VisualizationCopy,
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
          name: `${copy.contracts} (${copy.cumulativeSuffix})`,
          itemStyle: { color: SEMANTIC_COLORS.contracts },
        },
        {
          name: `${copy.suppliers} (${copy.cumulativeSuffix})`,
          itemStyle: { color: SEMANTIC_COLORS.suppliers },
        },
        {
          name: `${copy.customers} (${copy.cumulativeSuffix})`,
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
        name: `${copy.contracts} (${copy.cumulativeSuffix})`,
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
        name: `${copy.suppliers} (${copy.cumulativeSuffix})`,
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
        name: `${copy.customers} (${copy.cumulativeSuffix})`,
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

export function buildIndicatorYearChart(
  indicators: IndicatorYearData[],
  marketYears: MarketYearStats[],
  indicatorType: IndicatorType,
  showNormalized: boolean,
  showLogScale: boolean,
  showCurrentYear: boolean,
  currentYear: number,
  copy: VisualizationCopy,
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
      data: filteredIndicators.map((item) =>
        getIndicatorLabel(item.indicator, item.label, copy),
      ),
    },
    xAxis: categoryAxis(years, { boundaryGap: false }),
    yAxis: valueAxis({
      type: showLogScale ? "log" : "value",
      name: showNormalized ? copy.normalized : undefined,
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
      name: getIndicatorLabel(indicator.indicator, indicator.label, copy),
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

export function buildRegionStackedChart(
  regions: RegionIndicatorData[],
  indicatorType: IndicatorType,
  showNormalized: boolean,
  showLogScale: boolean,
  copy: VisualizationCopy,
  regionLabels: RegionLabels,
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
  ).sort(
    (left, right) =>
      allowedIndicators.indexOf(left) - allowedIndicators.indexOf(right),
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
        getIndicatorLabelFromRegions(indicator, regions, copy),
      ),
    },
    xAxis: categoryAxis(
      sortedRegions.map((region) =>
        getRegionDisplayName(region, copy, regionLabels),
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
      name: showNormalized ? copy.normalized : undefined,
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
      name: getIndicatorLabelFromRegions(indicator, regions, copy),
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
        const baseType = getNormalizationBaseForIndicator(indicator);
        if (!baseType) return null;
        const base = getNormalizationBaseForRegion(region, baseType);
        if (!base) return null;
        const normalized = Number(((count / base) * 1000).toFixed(2));
        return showLogScale && normalized === 0 ? null : normalized;
      }),
    })),
  };
}

export function buildRegionalTrendsChart(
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
  copy: VisualizationCopy,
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
      data: filteredIndicators.map((indicator) =>
        getIndicatorLabel(indicator.indicator, indicator.label, copy),
      ),
    },
    xAxis: categoryAxis(years, { boundaryGap: false }),
    yAxis: valueAxis({
      type: showLogScale ? "log" : "value",
      name: showNormalized ? copy.normalized : undefined,
      nameLocation: "middle",
      nameGap: 50,
      min: showLogScale && !showNormalized ? 1 : undefined,
    }),
    series: filteredIndicators.map((indicator) => ({
      name: getIndicatorLabel(indicator.indicator, indicator.label, copy),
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

export function buildTradeMethodStackedBarChart(
  methods: TradeMethodData[],
  colorMap: Map<string, string>,
  showCurrentYear: boolean,
  currentYear: number,
  locale: Locale,
  copy: VisualizationCopy,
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

export type TopIndicatorYearStat = {
  indicator: string;
  label: string;
  route: IndicatorRoute;
  year: number;
  count: number;
};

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

export function getTopIndicatorYearStat(
  indicators: IndicatorYearData[],
  indicatorType: IndicatorType,
  showCurrentYear: boolean,
  currentYear: number,
  copy: VisualizationCopy,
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
      label: getIndicatorLabel(indicator.indicator, indicator.label, copy),
      route: INDICATOR_ROUTES[indicator.indicator],
      year: latestYear,
      count: Number(
        indicator.years.find((item) => item.year === latestYear)?.count ?? 0,
      ),
    }))
    .sort((left, right) => right.count - left.count)[0];
}

export function getTopRegion(
  regions: RegionIndicatorData[],
  indicatorType: IndicatorType,
  copy: VisualizationCopy,
  regionLabels: RegionLabels,
) {
  const allowedIndicators = getAllowedIndicators(indicatorType);
  return regions
    .map((region) => ({
      regionId: region.regionId,
      name: getRegionDisplayName(region, copy, regionLabels),
      total: region.indicators
        .filter((indicator) => allowedIndicators.includes(indicator.indicator))
        .reduce((sum, indicator) => sum + Number(indicator.count ?? 0), 0),
    }))
    .filter((region) => region.total > 0)
    .sort((left, right) => right.total - left.total)[0];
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

function getIndicatorLabel(
  indicator: string,
  label: string | undefined,
  copy: VisualizationCopy,
) {
  return copy.indicators[indicator] || label || indicator;
}

export function getTradeMethodDisplayName(
  method: { tradeMethod?: string | null; tradeMethodKk?: string | null },
  locale: Locale,
) {
  return locale === "kk"
    ? method.tradeMethodKk || method.tradeMethod || ""
    : method.tradeMethod || "";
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

export function filterYearSeries<T extends { year: number }>(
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

export function getAllowedIndicators(indicatorType: IndicatorType) {
  return indicatorType === "all"
    ? Object.values(INDICATORS_BY_TYPE).flat()
    : INDICATORS_BY_TYPE[indicatorType];
}

function getIndicatorColor(indicator: string) {
  return INDICATOR_COLORS[indicator] ?? CHART_COLORS.blue;
}

type NormalizationBase =
  | "contracts10m"
  | "direct"
  | "items100k"
  | "uniquePairs";

function getNormalizationBaseForIndicator(
  indicator: string,
): NormalizationBase | undefined {
  switch (indicator) {
    case "CONTRACT_FRAGMENTATION":
      return "direct";
    case "ANOMALOUS_PRICES":
      return "items100k";
    case "PARTNERSHIP_INTENSITY":
    case "JOINT_BIDDERS":
      return "uniquePairs";
    case "CONTRACT_SUM_INCREASE":
    case "SUPER_DUMPING":
    case "MINIMAL_DUMPING":
    case "ACCELERATED_PAYMENTS":
      return "contracts10m";
    default:
      return undefined;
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
  const baseType = getNormalizationBaseForIndicator(indicator.indicator);
  if (!baseType) return null;
  const base = bases[baseType].get(year);
  if (!base) return null;
  const normalized = Number(((count / base) * 1000).toFixed(2));
  return showLogScale && normalized === 0 ? null : normalized;
}

function getNormalizationBaseForRegion(
  region: RegionIndicatorData,
  baseType: NormalizationBase,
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
    const baseType = getNormalizationBaseForIndicator(indicator);
    if (!baseType) return sum;
    const base = getNormalizationBaseForRegion(region, baseType);
    if (!base) return sum;
    return sum + (count / base) * 1000;
  }, 0);
}

function getIndicatorLabelFromRegions(
  indicator: string,
  regions: RegionIndicatorData[],
  copy: VisualizationCopy,
) {
  const label = regions
    .flatMap((region) => region.indicators)
    .find((item) => item.indicator === indicator)?.label;
  return getIndicatorLabel(indicator, label, copy);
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

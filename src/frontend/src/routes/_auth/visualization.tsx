import type { TrendingUp } from "lucide-react";
import type { CSSProperties, ReactNode } from "react";
import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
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
import { useEffect, useMemo, useRef, useState } from "react";
import { z } from "zod";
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
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { CompanyGraphSection } from "@/components/visualization/company-graph";
import {
  useIndicatorsByRegion,
  useIndicatorsByYear,
  useMarketStats,
  useProcurementByTradeMethod,
  useRegionalTrends,
} from "@/lib/api/visualization";
import type {
  IndicatorYearData,
  MarketYearStats,
  RegionIndicatorData,
  TradeMethodData,
  YearCount,
} from "@/lib/api/visualization";
import { useAuth } from "@/lib/auth-context";
import { useRegionLabels } from "@/lib/bindings";
import { formatNumber } from "@/lib/formatters";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

type IndicatorType = "main" | "partnership" | "all";
const VISUALIZATION_PAGE_TABS = [
  "overview",
  "risk",
  "regions",
  "methods",
  "networks",
] as const;
type VisualizationPageTab = (typeof VISUALIZATION_PAGE_TABS)[number];
type VisualizationSearch = {
  tab?: VisualizationPageTab;
};

export const Route = createFileRoute("/_auth/visualization")({
  validateSearch: z.object({
    tab: z.enum(VISUALIZATION_PAGE_TABS).optional().catch(undefined),
  }),
  component: VisualizationPage,
});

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
  | "/indicators/unit-quantity-anomalies";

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
  "SEASONAL_YEAR_END_SPIKE",
  "DUPLICATE_PLAN_COSTS",
  "UNIT_QUANTITY_ANOMALIES",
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
  SEASONAL_YEAR_END_SPIKE: "/indicators/seasonal-year-end-spike",
  DUPLICATE_PLAN_COSTS: "/indicators/duplicate-plan-costs",
  UNIT_QUANTITY_ANOMALIES: "/indicators/unit-quantity-anomalies",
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
};

const ADMIN_ONLY_INDICATORS = new Set([
  "SEASONAL_YEAR_END_SPIKE",
  "DUPLICATE_PLAN_COSTS",
  "UNIT_QUANTITY_ANOMALIES",
]);

const DEFAULT_HIDDEN_YEAR_INDICATORS = ["ANOMALOUS_PRICES"];
const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

function parseMessageJson<T>(value: string): T {
  const bytes = Uint8Array.from(atob(value), (char) => char.charCodeAt(0));
  return JSON.parse(new TextDecoder().decode(bytes)) as T;
}

function parseIndicatorLabels(value: string): Record<IndicatorKey, string> {
  const decoded = parseMessageJson<unknown>(value);
  if (!decoded || typeof decoded !== "object") {
    throw new Error("Invalid visualization indicator labels");
  }
  const labels = decoded as Record<string, unknown>;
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

function getVisualizationCopy(): VisualizationCopy {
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
    tabs: parseMessageJson<Record<IndicatorType, string>>(
      m.visualization_tabs_json(),
    ),
    indicators: parseIndicatorLabels(m.visualization_indicators_json()),
  };
}

type IndicatorKey = keyof typeof INDICATOR_ROUTES;
type RegionLabels = Record<number, string>;
type VisualizationCopy = {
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

function VisualizationPage() {
  const locale = getLocale();
  const isAdmin = useAuth().isAdmin;
  const regionLabels = useRegionLabels();
  const copy = getVisualizationCopy();
  const currentYear = new Date().getFullYear();
  const { tab } = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });
  const activePageTab = tab ?? "overview";
  const [showCurrentYear, setShowCurrentYear] = useState(false);
  const [selectedIndicatorType, setSelectedIndicatorType] =
    useState<IndicatorType>("main");
  const [showNormalizedIndicators, setShowNormalizedIndicators] =
    useState(false);
  const [showLogScaleIndicators, setShowLogScaleIndicators] = useState(false);
  const [selectedRegionId, setSelectedRegionId] = useState<string>();
  const [selectedRegionIndicatorType, setSelectedRegionIndicatorType] =
    useState<IndicatorType>("main");
  const [selectedRegionYear, setSelectedRegionYear] = useState<
    number | undefined
  >();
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
  const { data: rawByYear, isLoading: yearLoading } = useIndicatorsByYear();
  const byYear = useMemo(
    () =>
      !rawByYear || isAdmin
        ? rawByYear
        : {
            ...rawByYear,
            indicators: rawByYear.indicators.filter(
              (item) => !ADMIN_ONLY_INDICATORS.has(item.indicator),
            ),
          },
    [isAdmin, rawByYear],
  );
  const indicatorYears = useMemo(
    () =>
      getSortedYearsDesc(
        byYear?.indicators.flatMap((indicator) =>
          indicator.years
            .filter((item) => Number(item.count) > 0)
            .map((item) => item.year),
        ),
      ),
    [byYear],
  );
  const visibleIndicatorYears = useMemo(
    () =>
      indicatorYears.filter((item) => showCurrentYear || item !== currentYear),
    [currentYear, indicatorYears, showCurrentYear],
  );
  const latestIndicatorYear = getLatestAvailableYear(visibleIndicatorYears);
  const effectiveRegionYear = selectedRegionYear ?? latestIndicatorYear;
  const { data: rawByRegion, isLoading: regionLoading } =
    useIndicatorsByRegion(effectiveRegionYear);
  const byRegion = useMemo(
    () =>
      !rawByRegion || isAdmin
        ? rawByRegion
        : {
            ...rawByRegion,
            regions: rawByRegion.regions.map((region) => ({
              ...region,
              indicators: region.indicators.filter(
                (item) => !ADMIN_ONLY_INDICATORS.has(item.indicator),
              ),
            })),
          },
    [isAdmin, rawByRegion],
  );
  const { data: tradeMethod, isLoading: tradeLoading } =
    useProcurementByTradeMethod();
  const numericRegionId = selectedRegionId
    ? Number(selectedRegionId)
    : undefined;
  const { data: rawRegionalTrends, isLoading: regionalTrendsLoading } =
    useRegionalTrends(numericRegionId);
  const regionalTrends = useMemo(
    () =>
      !rawRegionalTrends || isAdmin
        ? rawRegionalTrends
        : {
            ...rawRegionalTrends,
            indicators: rawRegionalTrends.indicators.filter(
              (item) => !ADMIN_ONLY_INDICATORS.has(item.indicator),
            ),
          },
    [isAdmin, rawRegionalTrends],
  );

  useEffect(() => {
    if (byRegion?.regions.length && !selectedRegionId) {
      setSelectedRegionId(String(byRegion.regions[0]?.regionId));
    }
  }, [byRegion, selectedRegionId]);

  useEffect(() => {
    const latestYear = getLatestAvailableYear(visibleIndicatorYears);
    if (
      latestYear != null &&
      (selectedRegionYear == null ||
        (!showCurrentYear && selectedRegionYear === currentYear))
    ) {
      setSelectedRegionYear(latestYear);
    }
  }, [currentYear, selectedRegionYear, showCurrentYear, visibleIndicatorYears]);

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
          label: copy.contractsTotal,
          value: Number(marketStats.totalContracts),
        },
        {
          label: copy.customers,
          value: Number(marketStats.totalCustomers),
        },
        {
          label: copy.suppliers,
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
  const tradeMethodLabels = new Map(
    (tradeMethod?.tradeMethods ?? [])
      .filter((item) => item.tradeMethod)
      .map((item) => [
        item.tradeMethod,
        getTradeMethodDisplayName(item, locale),
      ]),
  );
  const selectedMethodsCount =
    Object.values(selectedMethods).filter(Boolean).length;
  const methodBadgeText =
    selectedMethodsCount === 0
      ? "0"
      : selectedMethodsCount === allTradeMethods.length
        ? copy.all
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
    copy,
  );
  const regionStackedOption = buildRegionStackedChart(
    byRegion?.regions ?? [],
    selectedRegionIndicatorType,
    showNormalizedRegions,
    showLogScaleRegions,
    copy,
    regionLabels,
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
    copy,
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
    copy,
  );
  const topRegion = getTopRegion(
    byRegion?.regions ?? [],
    selectedRegionIndicatorType,
    copy,
    regionLabels,
  );
  const topRegionalTrend = getTopIndicatorYearStat(
    regionalTrends?.indicators ?? [],
    selectedTrendsIndicatorType,
    showCurrentYear,
    currentYear,
    copy,
  );
  const selectedRegionName = selectedRegionId
    ? getRegionName(regionOptions, Number(selectedRegionId), copy, regionLabels)
    : undefined;
  const topTradeMethod = getTopTradeMethod(
    filteredTradeMethods,
    showCurrentYear,
    currentYear,
    locale,
  );
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h2 className="text-xl font-semibold">{copy.title}</h2>
          <p className="mt-0.5 text-sm text-muted-foreground">
            {copy.description}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Switch
            id="show-current-year"
            checked={showCurrentYear}
            onCheckedChange={setShowCurrentYear}
          />
          <Label htmlFor="show-current-year" className="cursor-pointer">
            {copy.showCurrentYear(currentYear)}
          </Label>
        </div>
      </div>

      <Tabs
        value={activePageTab}
        onValueChange={(value) =>
          navigate({
            search: (prev: VisualizationSearch) => ({
              ...prev,
              tab: value as VisualizationPageTab,
            }),
          })
        }
      >
        <TabsList>
          {VISUALIZATION_PAGE_TABS.map((tab) => (
            <TabsTrigger key={tab} value={tab}>
              {copy.pageTabs[tab]}
            </TabsTrigger>
          ))}
        </TabsList>

        <TabsContent value="overview" className="mt-4 space-y-4">
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {marketLoading
              ? Array.from({ length: 3 }).map((_, index) => (
                  <MetricCardSkeleton key={index} />
                ))
              : summaryStats.map((stat) => (
                  <Card key={stat.label} size="sm">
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

          {marketLoading ? (
            <div className="grid gap-6 lg:grid-cols-2">
              <ChartCard
                title={copy.marketByYearTitle}
                description={copy.marketByYearDescription}
                option={{}}
                height="380px"
                loading
              />
              <ChartCard
                title={copy.cumulativeMarketTitle}
                description={copy.cumulativeMarketDescription}
                option={{}}
                height="380px"
                loading
              />
            </div>
          ) : marketStats?.years.length ? (
            <div className="grid gap-6 lg:grid-cols-2">
              <ChartCard
                title={copy.marketByYearTitle}
                description={copy.marketByYearDescription}
                option={buildMarketGrowthChart(
                  marketStats.years,
                  showCurrentYear,
                  currentYear,
                  copy,
                )}
                height="380px"
              />
              <ChartCard
                title={copy.cumulativeMarketTitle}
                description={copy.cumulativeMarketDescription}
                option={buildCumulativeMarketChart(
                  marketStats.years,
                  showCurrentYear,
                  currentYear,
                  copy,
                )}
                height="380px"
              />
            </div>
          ) : null}

          <div className="grid gap-3 lg:grid-cols-3">
            <ActionSummaryCard
              icon={FileSearch}
              title={copy.checkContractsTitle}
              description={
                latestMarketYear
                  ? copy.contractsInSample(
                      latestMarketYear.year,
                      formatNumber(Number(latestMarketYear.contractCount)),
                    )
                  : copy.checkContractsFallback
              }
              meta={
                marketGrowth == null
                  ? copy.highRisksFirst
                  : copy.yearToYear(formatSignedPercent(marketGrowth))
              }
              action={
                <Button asChild size="sm" variant="outline">
                  <Link
                    to="/suspicious-contracts"
                    search={{ sortBy: "score", sortOrder: "desc" }}
                  >
                    {copy.contracts}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              }
            />
            <ActionSummaryCard
              icon={Building2}
              title={copy.inspectCompanyTitle}
              description={copy.inspectCompanyDescription}
              meta={copy.inspectCompanyMeta}
              action={
                <Button asChild size="sm" variant="outline">
                  <Link
                    to="/indicators/company-search"
                    search={{ tab: "indicators" }}
                  >
                    {copy.companySearch}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              }
            />
            <ActionSummaryCard
              icon={AlertTriangle}
              title={copy.signalsTitle}
              description={copy.signalsDescription}
              meta={copy.signalsMeta}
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
                    {copy.risk60}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              }
            />
          </div>
        </TabsContent>

        <TabsContent value="risk" className="mt-4 space-y-4">
          <SectionTitle
            icon={AlertTriangle}
            title={copy.indicatorTrendsSection}
          />
          <Card>
            <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <CardTitle>{copy.indicatorsByYearTitle}</CardTitle>
                <CardDescription>
                  {copy.indicatorsByYearDescription}
                </CardDescription>
              </div>
              <div className="flex flex-wrap items-center gap-3">
                <IndicatorTabs
                  value={selectedIndicatorType}
                  onChange={setSelectedIndicatorType}
                  copy={copy}
                />
                <LabeledSwitch
                  id="normalized-indicators"
                  checked={showNormalizedIndicators}
                  onCheckedChange={setShowNormalizedIndicators}
                  label={copy.normalizedValues}
                />
                <LabeledSwitch
                  id="log-scale-indicators"
                  checked={showLogScaleIndicators}
                  onCheckedChange={setShowLogScaleIndicators}
                  label={copy.logScale}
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
                  defaultHiddenNames={[
                    copy.indicators.ANOMALOUS_PRICES,
                    ...DEFAULT_HIDDEN_YEAR_INDICATORS,
                  ]}
                />
              )}
            </CardContent>
          </Card>
          <div className="grid gap-3 lg:grid-cols-2">
            <IndicatorActionCard
              stat={topYearIndicator}
              title={copy.topYearIndicatorTitle}
              fallback={copy.noIndicatorData}
              copy={copy}
            />
            <ActionSummaryCard
              icon={FileSearch}
              title={copy.suspiciousContractsTitle}
              description={copy.suspiciousContractsDescription}
              meta={copy.suspiciousContractsMeta}
              action={
                <Button asChild size="sm" variant="outline">
                  <Link
                    to="/suspicious-contracts"
                    search={{ sortBy: "score", sortOrder: "desc" }}
                  >
                    {copy.open}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              }
            />
          </div>
        </TabsContent>

        <TabsContent value="regions" className="mt-4 space-y-4">
          <SectionTitle icon={MapPin} title={copy.regionalAnalysisSection} />
          <Card>
            <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <CardTitle>{copy.indicatorsByRegionTitle}</CardTitle>
                <CardDescription>
                  {showNormalizedRegions
                    ? copy.normalizedRegionDescription
                    : copy.totalRegionDescription}
                </CardDescription>
              </div>
              <div className="flex flex-wrap items-center gap-3">
                <IndicatorTabs
                  value={selectedRegionIndicatorType}
                  onChange={setSelectedRegionIndicatorType}
                  copy={copy}
                />
                <LabeledSwitch
                  id="normalized-regions"
                  checked={showNormalizedRegions}
                  onCheckedChange={setShowNormalizedRegions}
                  label={copy.normalizedValues}
                />
                <LabeledSwitch
                  id="log-scale-regions"
                  checked={showLogScaleRegions}
                  onCheckedChange={setShowLogScaleRegions}
                  label={copy.logScale}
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
                  defaultHiddenNames={[
                    copy.indicators.ANOMALOUS_PRICES,
                    ...DEFAULT_HIDDEN_YEAR_INDICATORS,
                  ]}
                />
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="flex-col gap-4 space-y-0 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <CardTitle>{copy.regionalTrendsTitle}</CardTitle>
                <CardDescription>
                  {showNormalizedRegionTrends
                    ? copy.normalizedRegionalTrendsDescription
                    : copy.regionalTrendsDescription}
                </CardDescription>
              </div>
              <div className="flex flex-wrap items-center gap-3">
                <IndicatorTabs
                  value={selectedTrendsIndicatorType}
                  onChange={setSelectedTrendsIndicatorType}
                  copy={copy}
                />
                <LabeledSwitch
                  id="normalized-region-trends"
                  checked={showNormalizedRegionTrends}
                  onCheckedChange={setShowNormalizedRegionTrends}
                  label={copy.normalizedValues}
                />
                <LabeledSwitch
                  id="log-scale-region-trends"
                  checked={showLogScaleRegionTrends}
                  onCheckedChange={setShowLogScaleRegionTrends}
                  label={copy.logScale}
                />
                <Select
                  value={selectedRegionId ?? ""}
                  onValueChange={setSelectedRegionId}
                >
                  <SelectTrigger className="w-[260px]">
                    <SelectValue placeholder={copy.selectRegion} />
                  </SelectTrigger>
                  <SelectContent>
                    {regionOptions.map((region) => (
                      <SelectItem
                        key={region.regionId}
                        value={String(region.regionId)}
                      >
                        {getRegionDisplayName(region, copy, regionLabels)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </CardHeader>
            <CardContent>
              {!selectedRegionId ? (
                <div className="flex h-[450px] items-center justify-center bg-muted text-lg text-muted-foreground">
                  {copy.selectRegionPrompt}
                </div>
              ) : regionalTrendsLoading ? (
                <Skeleton className="h-[450px] w-full" />
              ) : (
                <LegendAwareChart
                  option={regionalTrendsOption}
                  className="h-[450px] w-full"
                  defaultHiddenNames={[
                    copy.indicators.ANOMALOUS_PRICES,
                    ...DEFAULT_HIDDEN_YEAR_INDICATORS,
                  ]}
                />
              )}
            </CardContent>
          </Card>

          <div className="grid gap-3 lg:grid-cols-2">
            <ActionSummaryCard
              icon={MapPin}
              title={copy.topRegionTitle}
              description={
                topRegion
                  ? `${topRegion.name}: ${copy.indicatorCount(formatNumber(topRegion.total))}`
                  : copy.noRegionData
              }
              meta={copy.openRegionContractsMeta}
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
                      {copy.regionContracts}
                      <ArrowRight data-icon="inline-end" />
                    </Link>
                  </Button>
                ) : null
              }
            />
            <IndicatorActionCard
              stat={topRegionalTrend}
              title={
                selectedRegionName
                  ? copy.activeIndicator(selectedRegionName)
                  : copy.activeRegionIndicator
              }
              fallback={copy.selectRegionForTrend}
              copy={copy}
            />
          </div>
        </TabsContent>

        <TabsContent value="methods" className="mt-4 space-y-4">
          <div className="flex items-center justify-between gap-3">
            <SectionTitle icon={FileText} title={copy.tradeMethodsSection} />
            <Popover>
              <PopoverTrigger asChild>
                <Button variant="outline">
                  {copy.tradeMethodsSection}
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
                  <span className="text-sm font-medium">
                    {copy.chooseMethods}
                  </span>
                  <div className="flex gap-1">
                    <Button
                      variant="ghost"
                      size="sm"
                      className="px-2"
                      onClick={() =>
                        setSelectedMethods(
                          Object.fromEntries(
                            allTradeMethods.map((method) => [method, true]),
                          ),
                        )
                      }
                    >
                      {copy.all}
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="px-2"
                      onClick={() =>
                        setSelectedMethods(
                          Object.fromEntries(
                            allTradeMethods.map((method) => [method, false]),
                          ),
                        )
                      }
                    >
                      {copy.clear}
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
                      <span className="truncate text-sm">
                        {tradeMethodLabels.get(method) ?? method}
                      </span>
                    </label>
                  ))}
                </div>
              </PopoverContent>
            </Popover>
          </div>

          <div className="grid gap-6 lg:grid-cols-2">
            <ChartCard
              title={copy.partnershipsByMethodTitle}
              description={copy.partnershipsByMethodDescription}
              option={buildTradeMethodStackedBarChart(
                filteredTradeMethods,
                methodColorMap,
                showCurrentYear,
                currentYear,
                locale,
                copy,
              )}
              height="400px"
              loading={tradeLoading}
            />
            <ChartCard
              title={copy.methodShareTitle}
              description={copy.methodShareDescription}
              option={buildTradeMethodAreaChart(
                filteredTradeMethods,
                methodColorMap,
                showCurrentYear,
                currentYear,
                locale,
                copy,
              )}
              height="400px"
              loading={tradeLoading}
            />
          </div>

          <div className="grid gap-3 lg:grid-cols-2">
            <ActionSummaryCard
              icon={FileText}
              title={copy.topTradeMethodTitle}
              description={
                topTradeMethod
                  ? `${topTradeMethod.displayName}: ${copy.signalCount(formatNumber(topTradeMethod.count))}`
                  : copy.noTradeMethodSelected
              }
              meta={
                topTradeMethod
                  ? copy.tradeMethodPeak(topTradeMethod.year)
                  : copy.tradeMethodFilterMeta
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
                      {copy.contracts}
                      <ArrowRight data-icon="inline-end" />
                    </Link>
                  </Button>
                ) : null
              }
            />
            <ActionSummaryCard
              icon={Users}
              title={copy.jointBiddersTitle}
              description={copy.jointBiddersDescription}
              meta={copy.jointBiddersMeta}
              action={
                <Button asChild size="sm" variant="outline">
                  <Link to="/indicators/joint-bidders" search={{}}>
                    {copy.open}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              }
            />
          </div>
        </TabsContent>

        <TabsContent value="networks" className="mt-4 space-y-4">
          <SectionTitle icon={Users} title={copy.pageTabs.networks} />

          <div className="space-y-4">
            <ActionSummaryCard
              icon={Users}
              title={copy.groupDetailsTitle}
              description={copy.groupDetailsDescription}
              meta={copy.yearManualMeta}
              action={
                <Button asChild size="sm" variant="outline">
                  <Link to="/indicators/joint-bidders" search={{}}>
                    {copy.openGroups}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              }
            />
          </div>

          <CompanyGraphSection />
        </TabsContent>
      </Tabs>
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
    <Card size="sm">
      <CardHeader>
        <Item size="sm" className="p-0">
          <ItemMedia variant="icon">
            <Icon />
          </ItemMedia>
          <ItemContent>
            <ItemTitle>{title}</ItemTitle>
            <ItemDescription>{description}</ItemDescription>
          </ItemContent>
          {action ? (
            <ItemActions>
              <CardAction>{action}</CardAction>
            </ItemActions>
          ) : null}
        </Item>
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
  copy,
}: {
  stat: TopIndicatorYearStat | undefined;
  title: string;
  fallback: string;
  copy: VisualizationCopy;
}) {
  return (
    <ActionSummaryCard
      icon={AlertTriangle}
      title={title}
      description={
        stat
          ? copy.indicatorStatDescription(
              stat.label,
              formatNumber(stat.count),
              stat.year,
            )
          : fallback
      }
      meta={stat ? copy.indicatorActionMeta : copy.indicatorLoadingMeta}
      action={
        stat ? (
          <Button asChild size="sm" variant="outline">
            <Link to={stat.route} search={{ year: stat.year }}>
              {copy.goToIndicator}
              <ArrowRight data-icon="inline-end" />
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
  copy,
}: {
  value: IndicatorType;
  onChange: (value: IndicatorType) => void;
  copy: VisualizationCopy;
}) {
  return (
    <Tabs
      value={value}
      onValueChange={(next) => onChange(next as IndicatorType)}
    >
      <TabsList className="h-9">
        <TabsTrigger value="all" className="px-3 text-xs">
          {copy.tabs.all}
        </TabsTrigger>
        <TabsTrigger value="main" className="px-3 text-xs">
          {copy.tabs.main}
        </TabsTrigger>
        <TabsTrigger value="partnership" className="px-3 text-xs">
          {copy.tabs.partnership}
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
          <ChartSkeleton height={height} />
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

function MetricCardSkeleton() {
  return (
    <Card size="sm">
      <CardContent className="space-y-3 py-0">
        <Skeleton className="h-4 w-28 rounded-md" />
        <Skeleton className="h-9 w-44 max-w-full rounded-md" />
      </CardContent>
    </Card>
  );
}

function ChartSkeleton({ height }: { height: string }) {
  return (
    <div
      className="flex w-full flex-col rounded-lg px-1 py-3"
      style={{ height }}
    >
      <div className="flex flex-wrap gap-2 px-1">
        {Array.from({ length: 3 }).map((_, index) => (
          <div
            key={index}
            className="flex h-8 items-center gap-2 rounded-full border bg-background/40 px-3"
          >
            <Skeleton className="size-2.5 rounded-full" />
            <Skeleton className="h-3 w-20 rounded-md" />
          </div>
        ))}
      </div>
      <div className="relative mt-8 min-h-0 flex-1 overflow-hidden">
        <div className="absolute inset-x-10 inset-y-4 flex flex-col justify-between">
          {Array.from({ length: 5 }).map((_, index) => (
            <Skeleton
              key={index}
              className="h-px w-full rounded-none bg-border/70"
            />
          ))}
        </div>
        <div className="absolute inset-x-12 top-10 bottom-7 flex items-end justify-between gap-3">
          {[62, 78, 72, 58, 82, 70, 54, 46, 88].map((heightPercent, index) => (
            <Skeleton
              key={index}
              className="w-full max-w-5 rounded-t-sm rounded-b-none"
              style={{ height: `${heightPercent}%` }}
            />
          ))}
        </div>
        <div className="absolute inset-x-12 bottom-0 flex justify-between gap-3">
          {Array.from({ length: 9 }).map((_, index) => (
            <Skeleton key={index} className="h-3 w-8 rounded-md" />
          ))}
        </div>
      </div>
    </div>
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

function buildCumulativeMarketChart(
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

function buildIndicatorYearChart(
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

function buildRegionStackedChart(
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

function buildTradeMethodStackedBarChart(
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

function buildTradeMethodAreaChart(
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

function getTopRegion(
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

function getTopTradeMethod(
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

function getRegionName(
  regions: RegionIndicatorData[],
  regionId: number,
  copy: VisualizationCopy,
  regionLabels: RegionLabels,
) {
  const region = regions.find((item) => item.regionId === regionId);
  return region ? getRegionDisplayName(region, copy, regionLabels) : undefined;
}

function getRegionDisplayName(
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

function getTradeMethodDisplayName(
  method: { tradeMethod?: string | null; tradeMethodKk?: string | null },
  locale: Locale,
) {
  return locale === "kk"
    ? method.tradeMethodKk || method.tradeMethod || ""
    : method.tradeMethod || "";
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
  copy: VisualizationCopy,
) {
  const label = regions
    .flatMap((region) => region.indicators)
    .find((item) => item.indicator === indicator)?.label;
  return getIndicatorLabel(indicator, label, copy);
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

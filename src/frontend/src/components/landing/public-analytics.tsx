import type { CSSProperties, ReactNode } from "react";
import * as echarts from "echarts";
import {
  Children,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  applyLegendSelection,
  getLegendItems,
  WrappedChartLegend,
} from "@/components/charts/wrapped-chart-legend";
import { PublicIndicatorSections } from "@/components/landing/public-indicator-sections";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  PUBLIC_VISUALIZATION_RANGE,
  usePublicIndicatorsByRegion,
  usePublicIndicatorsByYear,
  usePublicMarketStats,
  usePublicProcurementByTradeMethod,
  usePublicRegionalTrends,
  usePublicTenderCompetition,
} from "@/lib/api/visualization";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

const FIRST_PUBLIC_YEAR = PUBLIC_VISUALIZATION_RANGE.fromYear;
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

const DEFAULT_HIDDEN_YEAR_INDICATORS = ["Аномальные цены", "ANOMALOUS_PRICES"];
const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

type ChartScaleMode = "raw" | "normalized" | "log";
type CountValue = bigint | number | string;

type PublicAnalyticsCopy = {
  openDataBadge: string;
  publicTitle: string;
  publicDescription: string;
  publicResearchNote: string;
  fullAccessTitle: (currentYear: number) => string;
  fullAccessDescription: string;
  contracts: string;
  customers: string;
  suppliers: string;
  period: string;
  chartMode: string;
  chartModeDescription: string;
  normalized: string;
  logarithmic: string;
  marketTitle: string;
  marketDescription: string;
  competitionTitle: string;
  competitionDescription: string;
  riskByYearTitle: string;
  riskByYearDescription: string;
  regionDetail: string;
  regionTrends: string;
  regionTrendsDescription: string;
  yearSelector: string;
  selectRegion: string;
  regionFallback: (id: number) => string;
  regionIndicatorsTitle: string;
  regionIndicatorsDescription: string;
  tradeMethodTitle: string;
  tradeMethodDescription: string;
  competition: string;
  tooltipNormalized: string;
  tooltipLog: string;
  tooltipValue: string;
};

export function PublicAnalyticsSection() {
  const locale = getLocale();
  const copy: PublicAnalyticsCopy = {
    openDataBadge: m.landing_analytics_open_data_badge(),
    publicTitle: m.landing_analytics_public_title(),
    publicDescription: m.landing_analytics_public_description(),
    publicResearchNote: m.landing_analytics_public_research_note(),
    fullAccessTitle: (currentYear) =>
      m.landing_analytics_full_access_title({ currentYear }),
    fullAccessDescription: m.landing_analytics_full_access_description(),
    contracts: m.landing_analytics_contracts(),
    customers: m.landing_analytics_customers(),
    suppliers: m.landing_analytics_suppliers(),
    period: m.landing_analytics_period(),
    chartMode: m.landing_analytics_chart_mode(),
    chartModeDescription: m.landing_analytics_chart_mode_description(),
    normalized: m.landing_analytics_normalized(),
    logarithmic: m.landing_analytics_logarithmic(),
    marketTitle: m.landing_analytics_market_title(),
    marketDescription: m.landing_analytics_market_description(),
    competitionTitle: m.landing_analytics_competition_title(),
    competitionDescription: m.landing_analytics_competition_description(),
    riskByYearTitle: m.landing_analytics_risk_by_year_title(),
    riskByYearDescription: m.landing_analytics_risk_by_year_description(),
    regionDetail: m.landing_analytics_region_detail(),
    regionTrends: m.landing_analytics_region_trends(),
    regionTrendsDescription: m.landing_analytics_region_trends_description(),
    yearSelector: m.landing_analytics_year_selector(),
    selectRegion: m.landing_analytics_select_region(),
    regionFallback: (id) => m.landing_analytics_region_fallback({ id }),
    regionIndicatorsTitle: m.landing_analytics_region_indicators_title(),
    regionIndicatorsDescription:
      m.landing_analytics_region_indicators_description(),
    tradeMethodTitle: m.landing_analytics_trade_method_title(),
    tradeMethodDescription: m.landing_analytics_trade_method_description(),
    competition: m.landing_analytics_competition(),
    tooltipNormalized: m.landing_analytics_tooltip_normalized(),
    tooltipLog: m.landing_analytics_tooltip_log(),
    tooltipValue: m.landing_analytics_tooltip_value(),
  };
  const [selectedYear, setSelectedYear] = useState<number>(CURRENT_YEAR);
  const chartScaleMode: ChartScaleMode = "raw";

  const { data: marketStats, isLoading: marketLoading } =
    usePublicMarketStats();
  const { data: indicatorsByYear, isLoading: byYearLoading } =
    usePublicIndicatorsByYear();
  const publicIndicatorYears = useMemo(
    () =>
      getSortedYearsDesc(
        indicatorsByYear?.indicators.flatMap((indicator) =>
          indicator.years
            .filter((item) => Number(item.count) > 0)
            .map((item) => item.year),
        ),
      ),
    [indicatorsByYear?.indicators],
  );
  const latestPublicIndicatorYear =
    getLatestAvailableYear(publicIndicatorYears);
  const effectiveSelectedYear = publicIndicatorYears.includes(selectedYear)
    ? selectedYear
    : (latestPublicIndicatorYear ?? selectedYear);
  const { data: indicatorsByRegion, isLoading: byRegionLoading } =
    usePublicIndicatorsByRegion(effectiveSelectedYear);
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
    const latestAvailableYear = getLatestAvailableYear(publicIndicatorYears);
    if (
      latestAvailableYear != null &&
      !publicIndicatorYears.includes(selectedYear)
    ) {
      setSelectedYear(latestAvailableYear);
    }
  }, [publicIndicatorYears, selectedYear]);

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

  const regionalTrendOption = buildRegionalTrendOption(
    regionalTrends,
    chartScaleMode,
    locale,
    copy,
  );
  const analyticsPanels = [
    {
      id: "public-market",
      label: copy.marketTitle,
      content: (
        <AnalyticsBlock id="public-market">
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.marketTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.marketDescription}
            </p>
          </AnalyticsCopy>
          <AnalyticsChart loading={marketLoading} height="420px">
            <LegendAwareChart
              option={buildMarketOption(
                marketStats?.years ?? [],
                chartScaleMode,
                copy,
                locale,
              )}
              className="w-full"
              style={{ height: "420px" }}
              getFallbackColor={colorByIndex}
            />
          </AnalyticsChart>
        </AnalyticsBlock>
      ),
    },
    {
      id: "public-competition",
      label: copy.competitionTitle,
      content: (
        <AnalyticsBlock id="public-competition" reverse>
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.competitionTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.competitionDescription}
            </p>
          </AnalyticsCopy>
          <AnalyticsChart loading={competitionLoading} height="420px">
            <LegendAwareChart
              option={buildCompetitionOption(
                tenderCompetition?.years ?? [],
                chartScaleMode,
                copy,
                locale,
              )}
              className="w-full"
              style={{ height: "420px" }}
              getFallbackColor={colorByIndex}
            />
          </AnalyticsChart>
        </AnalyticsBlock>
      ),
    },
    {
      id: "public-risks",
      label: copy.riskByYearTitle,
      content: (
        <AnalyticsBlock id="public-risks">
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.riskByYearTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.riskByYearDescription}
            </p>
          </AnalyticsCopy>
          <AnalyticsChart loading={byYearLoading} height="520px">
            <LegendAwareChart
              option={buildIndicatorYearOption(
                indicatorsByYear?.indicators ?? [],
                chartScaleMode,
                locale,
                copy,
              )}
              className="w-full"
              style={{ height: "520px" }}
              getFallbackColor={colorByIndex}
              defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
            />
          </AnalyticsChart>
        </AnalyticsBlock>
      ),
    },
    {
      id: "public-regions",
      label: copy.regionTrends,
      content: (
        <section
          id="public-regions"
          className="flex min-h-full scroll-mt-24 flex-col justify-center gap-6 py-8"
        >
          <div>
            <div className="max-w-5xl space-y-3">
              <div className="space-y-2">
                <h3 className="text-lg font-semibold tracking-tight">
                  {copy.regionTrends}
                </h3>
                <p className="text-sm leading-6 text-muted-foreground">
                  {copy.regionTrendsDescription}
                </p>
              </div>
              <div className="grid max-w-4xl gap-3 sm:grid-cols-2">
                <div className="space-y-2">
                  <Label htmlFor="public-year">{copy.yearSelector}</Label>
                  <Select
                    value={String(effectiveSelectedYear)}
                    onValueChange={(value) => setSelectedYear(Number(value))}
                  >
                    <SelectTrigger id="public-year" className="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {(publicIndicatorYears.length > 0
                        ? publicIndicatorYears
                        : YEARS
                      ).map((year) => (
                        <SelectItem key={year} value={String(year)}>
                          {year}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-2">
                  <Label>{copy.selectRegion}</Label>
                  <Select
                    value={selectedRegionId}
                    onValueChange={setSelectedRegionId}
                    disabled={regionOptions.length === 0}
                  >
                    <SelectTrigger className="w-full">
                      <SelectValue placeholder={copy.selectRegion} />
                    </SelectTrigger>
                    <SelectContent>
                      {regionOptions.map((region) => (
                        <SelectItem
                          key={region.regionId}
                          value={String(region.regionId)}
                        >
                          {localizeRegionName(
                            region.regionName,
                            region.regionId,
                          ) || copy.regionFallback(region.regionId)}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </div>
            </div>
          </div>
          <div>
            <ChartFrame loading={regionalTrendsLoading} height="420px">
              <LegendAwareChart
                option={regionalTrendOption}
                className="w-full"
                style={{ height: "420px" }}
                getFallbackColor={colorByIndex}
                defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
              />
            </ChartFrame>
          </div>
        </section>
      ),
    },
    {
      id: "public-region-indicators",
      label: copy.regionIndicatorsTitle,
      content: (
        <AnalyticsBlock id="public-region-indicators">
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.regionIndicatorsTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.regionIndicatorsDescription}
            </p>
          </AnalyticsCopy>
          <AnalyticsChart loading={byRegionLoading} height="520px">
            <LegendAwareChart
              option={buildRegionOption(
                indicatorsByRegion?.regions ?? [],
                chartScaleMode,
                locale,
                copy,
              )}
              className="w-full"
              style={{ height: "520px" }}
              getFallbackColor={colorByIndex}
            />
          </AnalyticsChart>
        </AnalyticsBlock>
      ),
    },
    {
      id: "public-trade-methods",
      label: copy.tradeMethodTitle,
      content: (
        <AnalyticsBlock id="public-trade-methods" reverse>
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.tradeMethodTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.tradeMethodDescription}
            </p>
          </AnalyticsCopy>
          <AnalyticsChart loading={tradeLoading} height="520px">
            <LegendAwareChart
              option={buildTradeMethodOption(
                procurementByTradeMethod?.tradeMethods ?? [],
                chartScaleMode,
                locale,
                copy,
              )}
              className="w-full"
              style={{ height: "520px" }}
              getFallbackColor={colorByIndex}
            />
          </AnalyticsChart>
        </AnalyticsBlock>
      ),
    },
  ] as const;

  return (
    <section id="open-data" className="space-y-8">
      <HorizontalAnalyticsPanels panels={analyticsPanels} />

      <div
        id="public-indicators"
        className="container mx-auto scroll-mt-24 px-4 sm:px-6 lg:px-8"
      >
        <PublicIndicatorSections
          key={effectiveSelectedYear}
          initialYear={effectiveSelectedYear}
        />
      </div>
    </section>
  );
}

type AnalyticsPanel = {
  id: string;
  label: string;
  content: ReactNode;
};

function HorizontalAnalyticsPanels({
  panels,
}: {
  panels: readonly AnalyticsPanel[];
}) {
  const trackRef = useRef<HTMLDivElement | null>(null);
  const [activeIndex, setActiveIndex] = useState(0);

  const updateProgress = useCallback(() => {
    const track = trackRef.current;
    if (!track) return;

    const rect = track.getBoundingClientRect();
    const scrollable = Math.max(track.offsetHeight - window.innerHeight, 1);
    const nextProgress = Math.min(Math.max((0 - rect.top) / scrollable, 0), 1);
    const nextIndex = Math.min(
      Math.round(nextProgress * (panels.length - 1)),
      panels.length - 1,
    );

    setActiveIndex(nextIndex);
  }, [panels.length]);

  useEffect(() => {
    updateProgress();
    window.addEventListener("scroll", updateProgress, { passive: true });
    window.addEventListener("resize", updateProgress);

    return () => {
      window.removeEventListener("scroll", updateProgress);
      window.removeEventListener("resize", updateProgress);
    };
  }, [updateProgress]);

  const scrollToPanel = useCallback(
    (index: number) => {
      const track = trackRef.current;
      if (!track) return;

      const rect = track.getBoundingClientRect();
      const trackTop = window.scrollY + rect.top;
      const scrollable = Math.max(track.offsetHeight - window.innerHeight, 1);
      const target =
        trackTop + scrollable * (index / Math.max(panels.length - 1, 1));

      window.scrollTo({ top: target, behavior: "smooth" });
    },
    [panels.length],
  );

  return (
    <div
      ref={trackRef}
      className="relative"
      style={{ height: `${Math.max(panels.length, 1) * 100}vh` }}
    >
      <div className="sticky top-0 overflow-hidden bg-background">
        <div className="mx-auto flex h-dvh max-w-7xl flex-col px-4 pt-4 pb-6 sm:px-6 lg:px-8 lg:pt-6 lg:pb-10">
          <nav
            className="-mx-4 no-scrollbar flex min-w-0 overflow-x-auto px-4 pb-3 lg:hidden"
            aria-label="Open data charts"
          >
            <div className="flex min-w-max items-center gap-1 rounded-full border border-border bg-muted/30 p-1">
              {panels.map((item, index) => (
                <button
                  key={item.id}
                  type="button"
                  aria-current={activeIndex === index ? "true" : undefined}
                  onClick={() => scrollToPanel(index)}
                  className="rounded-full px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-background hover:text-foreground aria-current:bg-primary aria-current:text-primary-foreground"
                >
                  {item.label}
                </button>
              ))}
            </div>
          </nav>

          <div className="mt-6 grid min-h-0 flex-1 gap-8 lg:mt-0 lg:grid-cols-[280px_minmax(0,1fr)] lg:items-start xl:grid-cols-[300px_minmax(0,1fr)]">
            <div className="hidden min-h-0 min-w-0 lg:flex lg:items-start">
              <div className="w-full space-y-4">
                <nav
                  className="flex flex-col gap-3"
                  aria-label="Open data charts"
                >
                  {panels.map((item, index) => (
                    <button
                      key={item.id}
                      type="button"
                      aria-current={activeIndex === index ? "true" : undefined}
                      onClick={() => scrollToPanel(index)}
                      className="min-h-14 rounded-3xl border border-border bg-muted/20 px-5 py-3 text-left text-base leading-6 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground aria-current:border-primary aria-current:bg-primary aria-current:text-primary-foreground xl:min-h-16"
                    >
                      {item.label}
                    </button>
                  ))}
                </nav>
              </div>
            </div>

            <div className="min-h-0 overflow-hidden">
              <div
                className="flex h-full transition-transform duration-500 ease-out"
                style={{
                  width: `${panels.length * 100}%`,
                  transform: `translate3d(-${activeIndex * (100 / panels.length)}%, 0, 0)`,
                }}
              >
                {panels.map((panel) => (
                  <div
                    key={panel.id}
                    className="min-h-0 min-w-0 shrink-0 overflow-hidden"
                    style={{ width: `${100 / panels.length}%` }}
                  >
                    {panel.content}
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

function AnalyticsBlock({
  id,
  children,
}: {
  id: string;
  reverse?: boolean;
  children: ReactNode;
}) {
  const [copy, chart] = Children.toArray(children);

  return (
    <section
      id={id}
      className="flex min-h-full scroll-mt-24 flex-col justify-start gap-5"
    >
      <div>{copy}</div>
      <div>{chart}</div>
    </section>
  );
}

function AnalyticsCopy({ children }: { children: ReactNode }) {
  return <div className="max-w-5xl space-y-4">{children}</div>;
}

function AnalyticsChart({
  loading,
  height,
  children,
}: {
  loading?: boolean;
  height: string;
  children: ReactNode;
}) {
  return (
    <ChartFrame loading={loading} height={height}>
      {children}
    </ChartFrame>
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
    return (
      <div
        className="grid w-full grid-cols-6 items-end gap-3 border-b border-l border-border px-3 pb-3"
        style={{ height }}
      >
        {Array.from({ length: 18 }).map((_, index) => (
          <div
            key={index}
            className="bg-muted"
            style={{
              height: `${24 + ((index * 17) % 58)}%`,
              opacity: 0.35 + (index % 4) * 0.08,
            }}
          />
        ))}
      </div>
    );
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
  const labelForMode =
    mode === "normalized"
      ? copy.tooltipNormalized
      : mode === "log"
        ? copy.tooltipLog
        : copy.tooltipValue;
  return {
    ...buildBaseOption().tooltip,
    trigger: "axis",
    confine: true,
    formatter: (params: any) => {
      const items = Array.isArray(params) ? params : [params];
      const axisLabel = items[0]?.axisValueLabel ?? "";
      const rows = items.map((item: any) => {
        const raw = labelsBySeries[item.seriesName]?.[item.dataIndex];
        const rawLabel = raw != null ? formatFull(raw, locale) : "—";
        const valueLabel =
          mode === "normalized"
            ? `${item.value}%`
            : `${formatFull(Number(item.value), locale)}${suffix}`;
        return `${item.marker}${item.seriesName}: ${valueLabel} (${labelForMode}: ${rawLabel}${suffix})`;
      });
      return [axisLabel, ...rows].join("<br/>");
    },
  };
}

function buildMarketOption(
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

function buildCompetitionOption(
  years: Array<{ year: number; avgParticipants: number }>,
  mode: ChartScaleMode,
  copy: PublicAnalyticsCopy,
  locale: Locale,
) {
  const sorted = [...years].sort((a, b) => a.year - b.year);
  const values = sorted.map((item) => Number(item.avgParticipants.toFixed(2)));

  return {
    ...buildBaseOption(),
    tooltip: buildNormalizedTooltip(
      { [copy.competition]: values },
      mode,
      locale,
      copy,
    ),
    legend: { ...buildBaseOption().legend, show: false },
    xAxis: categoryAxis(sorted.map((item) => item.year)),
    yAxis: scaleAxis(mode, locale),
    series: [
      {
        name: copy.competition,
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

function buildRegionOption(
  regions: Array<{
    regionName: string;
    regionId: number;
    indicators: Array<{ label: string; count: CountValue; indicator: string }>;
  }>,
  mode: ChartScaleMode,
  locale: Locale,
  copy: PublicAnalyticsCopy,
) {
  const visible = [...regions]
    .sort(
      (left, right) => totalIndicatorCount(right) - totalIndicatorCount(left),
    )
    .slice(0, 10);

  const labels = uniqueIndicatorLabels(visible).map((label) =>
    localizeIndicatorLabel(label),
  );
  const rawBySeries = Object.fromEntries(
    labels.map((label) => [
      label,
      visible.map((region) => {
        const match = region.indicators.find(
          (indicator) => localizeIndicatorLabel(indicator.label) === label,
        );
        return Number(match?.count ?? 0);
      }),
    ]),
  );

  return {
    ...buildBaseOption(),
    tooltip: {
      ...buildNormalizedTooltip(rawBySeries, mode, locale, copy),
      axisPointer: { type: "shadow" },
    },
    legend: { ...buildBaseOption().legend, data: labels },
    grid: {
      ...buildBaseOption().grid,
      top: 116,
      bottom: 64,
      left: "4%",
    },
    xAxis: scaleAxis(mode, locale) as unknown as echarts.XAXisComponentOption,
    yAxis: {
      type: "category",
      data: visible.map(
        (region) =>
          localizeRegionName(region.regionName, region.regionId) ||
          copy.regionFallback(region.regionId),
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

function buildTradeMethodOption(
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

function indicatorColorByLabel(
  regions: Array<{ indicators: Array<{ label: string; indicator: string }> }>,
  label: string,
) {
  const match = regions
    .flatMap((region) => region.indicators)
    .find((indicator) => localizeIndicatorLabel(indicator.label) === label);
  return INDICATOR_COLORS[match?.indicator ?? ""] ?? COLORS.slate;
}

function totalYearCount(years: Array<{ count: CountValue }>) {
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

function localizeRegionName(name: string, id: number) {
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

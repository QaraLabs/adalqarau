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
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { sanitizeVisualizationIndicators } from "@/components/visualization/page/visualization-access";
import {
  PUBLIC_VISUALIZATION_RANGE,
  usePublicIndicatorsByRegion,
  usePublicIndicatorsByYear,
  usePublicMarketStats,
  usePublicProcurementByTradeMethod,
  usePublicRegionalTrends,
} from "@/lib/api/visualization";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import type { ChartScaleMode } from "./public-analytics-chart-options";
import {
  buildIndicatorYearOption,
  buildMarketOption,
  buildRegionalTrendOption,
  buildRegionOption,
  buildTradeMethodOption,
  colorByIndex,
  localizeRegionName,
} from "./public-analytics-chart-options";
import {
  usePublicAnalyticsRegionModel,
  usePublicAnalyticsYearModel,
} from "./public-analytics-model";

const FIRST_PUBLIC_YEAR = PUBLIC_VISUALIZATION_RANGE.fromYear;
const CURRENT_YEAR = new Date().getFullYear();
const LATEST_COMPLETED_YEAR = Math.max(FIRST_PUBLIC_YEAR, CURRENT_YEAR - 1);
const YEARS = Array.from(
  { length: CURRENT_YEAR - FIRST_PUBLIC_YEAR + 1 },
  (_, index) => FIRST_PUBLIC_YEAR + index,
);

const DEFAULT_HIDDEN_YEAR_INDICATORS = ["Аномальные цены", "ANOMALOUS_PRICES"];
const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

function getPublicAnalyticsCopy() {
  return {
    openDataBadge: m.landing_analytics_open_data_badge(),
    publicTitle: m.landing_analytics_public_title(),
    publicDescription: m.landing_analytics_public_description(),
    publicResearchNote: m.landing_analytics_public_research_note(),
    fullAccessTitle: (currentYear: number) =>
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
    riskByYearTitle: m.landing_analytics_risk_by_year_title(),
    riskByYearDescription: m.landing_analytics_risk_by_year_description(),
    regionDetail: m.landing_analytics_region_detail(),
    regionTrends: m.landing_analytics_region_trends(),
    regionTrendsDescription: m.landing_analytics_region_trends_description(),
    yearSelector: m.landing_analytics_year_selector(),
    selectRegion: m.landing_analytics_select_region(),
    regionFallback: (id: number) => m.landing_analytics_region_fallback({ id }),
    regionIndicatorsTitle: m.landing_analytics_region_indicators_title(),
    regionIndicatorsDescription:
      m.landing_analytics_region_indicators_description(),
    tradeMethodTitle: m.landing_analytics_trade_method_title(),
    tradeMethodDescription: m.landing_analytics_trade_method_description(),
    tooltipNormalized: m.landing_analytics_tooltip_normalized(),
    tooltipLog: m.landing_analytics_tooltip_log(),
    tooltipValue: m.landing_analytics_tooltip_value(),
  };
}

export function PublicAnalyticsSection() {
  const locale = getLocale();
  const copy = getPublicAnalyticsCopy();
  const chartScaleMode: ChartScaleMode = "raw";

  const { data: marketStats, isLoading: marketLoading } =
    usePublicMarketStats();
  const { data: indicatorsByYear, isLoading: byYearLoading } =
    usePublicIndicatorsByYear();
  const publicIndicatorsByYear = useMemo(
    () =>
      sanitizeVisualizationIndicators(
        indicatorsByYear?.indicators ?? [],
        { isAdmin: false, flags: [], regions: [] },
        { type: "national" },
      ),
    [indicatorsByYear?.indicators],
  );
  const publicIndicatorYears = useMemo(
    () =>
      getSortedYearsDesc(
        publicIndicatorsByYear.flatMap((indicator) =>
          indicator.years
            .filter((item) => Number(item.count) > 0)
            .map((item) => item.year),
        ),
      ),
    [publicIndicatorsByYear],
  );
  const yearModel = usePublicAnalyticsYearModel(
    LATEST_COMPLETED_YEAR,
    publicIndicatorYears,
  );
  const { data: indicatorsByRegion, isLoading: byRegionLoading } =
    usePublicIndicatorsByRegion(yearModel.selectedYear);
  const { data: procurementByTradeMethod, isLoading: tradeLoading } =
    usePublicProcurementByTradeMethod();
  const regionOptions = useMemo(
    () => indicatorsByRegion?.regions ?? [],
    [indicatorsByRegion?.regions],
  );
  const regionIds = useMemo(
    () => regionOptions.map((region) => region.regionId),
    [regionOptions],
  );
  const regionModel = usePublicAnalyticsRegionModel(regionIds);
  const selectedRegionId = regionModel.selectedRegionId;
  const setSelectedRegionId = regionModel.setSelectedRegionId;
  const setSelectedYear = yearModel.setSelectedYear;
  const effectiveSelectedYear = yearModel.selectedYear;
  const numericRegionId = regionModel.numericRegionId;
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
        <PublicMarketPanel
          title={copy.marketTitle}
          description={copy.marketDescription}
          loading={marketLoading}
          height="420px"
          option={buildMarketOption(
            marketStats?.years ?? [],
            chartScaleMode,
            copy,
            locale,
          )}
        />
      ),
    },
    {
      id: "public-risks",
      label: copy.riskByYearTitle,
      content: (
        <PublicRiskPanel
          title={copy.riskByYearTitle}
          description={copy.riskByYearDescription}
          loading={byYearLoading}
          option={buildIndicatorYearOption(
            publicIndicatorsByYear,
            chartScaleMode,
            locale,
            copy,
          )}
        />
      ),
    },
    {
      id: "public-regions",
      label: copy.regionTrends,
      content: (
        <PublicRegionalTrendPanel
          copy={copy}
          years={publicIndicatorYears.length > 0 ? publicIndicatorYears : YEARS}
          selectedYear={effectiveSelectedYear}
          onYearChange={setSelectedYear}
          regions={regionOptions}
          selectedRegionId={selectedRegionId}
          onRegionChange={setSelectedRegionId}
          loading={regionalTrendsLoading}
          option={regionalTrendOption}
        />
      ),
    },
    {
      id: "public-region-indicators",
      label: copy.regionIndicatorsTitle,
      content: (
        <PublicRegionIndicatorsPanel
          title={copy.regionIndicatorsTitle}
          description={copy.regionIndicatorsDescription}
          loading={byRegionLoading}
          option={buildRegionOption(
            indicatorsByRegion?.regions ?? [],
            locale,
            copy,
          )}
        />
      ),
    },
    {
      id: "public-trade-methods",
      label: copy.tradeMethodTitle,
      content: (
        <PublicTradeMethodsPanel
          title={copy.tradeMethodTitle}
          description={copy.tradeMethodDescription}
          loading={tradeLoading}
          option={buildTradeMethodOption(
            procurementByTradeMethod?.tradeMethods ?? [],
            chartScaleMode,
            locale,
            copy,
          )}
        />
      ),
    },
  ] as const;

  return (
    <section id="open-data" className="space-y-8">
      <HorizontalAnalyticsPanels panels={analyticsPanels} />
    </section>
  );
}

type PublicChartPanelProps = {
  title: string;
  description: string;
  loading: boolean;
  option: echarts.EChartsOption;
  height?: string;
};

function PublicChartPanel({
  id,
  title,
  description,
  loading,
  option,
  height = "520px",
  defaultHiddenNames,
}: PublicChartPanelProps & {
  id: string;
  defaultHiddenNames?: readonly string[];
}) {
  return (
    <AnalyticsBlock id={id}>
      <AnalyticsCopy>
        <h3 className="text-xl font-semibold tracking-tight">{title}</h3>
        <p className="text-sm leading-6 text-muted-foreground">{description}</p>
      </AnalyticsCopy>
      <AnalyticsChart loading={loading} height={height}>
        <LegendAwareChart
          option={option}
          className="w-full"
          style={{ height }}
          getFallbackColor={colorByIndex}
          defaultHiddenNames={defaultHiddenNames}
        />
      </AnalyticsChart>
    </AnalyticsBlock>
  );
}

function PublicMarketPanel(props: PublicChartPanelProps) {
  return <PublicChartPanel {...props} id="public-market" />;
}

function PublicRiskPanel(props: PublicChartPanelProps) {
  return (
    <PublicChartPanel
      {...props}
      id="public-risks"
      defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
    />
  );
}

function PublicRegionIndicatorsPanel(props: PublicChartPanelProps) {
  return <PublicChartPanel {...props} id="public-region-indicators" />;
}

function PublicTradeMethodsPanel(props: PublicChartPanelProps) {
  return <PublicChartPanel {...props} id="public-trade-methods" />;
}

function PublicRegionalTrendPanel({
  copy,
  years,
  selectedYear,
  onYearChange,
  regions,
  selectedRegionId,
  onRegionChange,
  loading,
  option,
}: {
  copy: ReturnType<typeof getPublicAnalyticsCopy>;
  years: number[];
  selectedYear: number;
  onYearChange: (year: number) => void;
  regions: Array<{ regionName: string; regionId: number }>;
  selectedRegionId: string;
  onRegionChange: (regionId: string) => void;
  loading: boolean;
  option: echarts.EChartsOption;
}) {
  return (
    <section
      id="public-regions"
      className="flex min-h-full scroll-mt-24 flex-col justify-center gap-6 py-8"
    >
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
              value={String(selectedYear)}
              onValueChange={(value) => onYearChange(Number(value))}
            >
              <SelectTrigger id="public-year" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {years.map((year) => (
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
              onValueChange={onRegionChange}
              disabled={regions.length === 0}
            >
              <SelectTrigger className="w-full">
                <SelectValue placeholder={copy.selectRegion} />
              </SelectTrigger>
              <SelectContent>
                {regions.map((region) => (
                  <SelectItem
                    key={region.regionId}
                    value={String(region.regionId)}
                  >
                    {localizeRegionName(region.regionName, region.regionId) ||
                      copy.regionFallback(region.regionId)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>
      </div>
      <ChartFrame loading={loading} height="420px">
        <LegendAwareChart
          option={option}
          className="w-full"
          style={{ height: "420px" }}
          getFallbackColor={colorByIndex}
          defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
        />
      </ChartFrame>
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

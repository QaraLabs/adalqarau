import type { CSSProperties, ReactNode } from "react";
import * as echarts from "echarts";
import { Globe2, MapPin } from "lucide-react";
import { Children, useEffect, useMemo, useRef, useState } from "react";
import {
  applyLegendSelection,
  getLegendItems,
  WrappedChartLegend,
} from "@/components/charts/wrapped-chart-legend";
import { PublicIndicatorSections } from "@/components/landing/public-indicator-sections";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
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
      { label: copy.contracts, value: Number(marketStats.totalContracts) },
      { label: copy.customers, value: Number(marketStats.totalCustomers) },
      { label: copy.suppliers, value: Number(marketStats.totalSuppliers) },
    ];
  }, [copy.contracts, copy.customers, copy.suppliers, marketStats]);
  const chartInsights = {
    market: [
      m.landing_analytics_market_insight_1(),
      m.landing_analytics_market_insight_2(),
    ],
    competition: [
      m.landing_analytics_competition_insight_1(),
      m.landing_analytics_competition_insight_2(),
    ],
    risk: [
      m.landing_analytics_risk_insight_1(),
      m.landing_analytics_risk_insight_2(),
    ],
    region: [
      m.landing_analytics_region_insight_1(),
      m.landing_analytics_region_insight_2(),
    ],
    regionIndicators: [
      m.landing_analytics_region_indicators_insight_1(),
      m.landing_analytics_region_indicators_insight_2(),
    ],
    tradeMethods: [
      m.landing_analytics_trade_methods_insight_1(),
      m.landing_analytics_trade_methods_insight_2(),
    ],
  };
  const chartFacts = {
    market: [
      {
        label: m.landing_analytics_fact_slice(),
        value: m.landing_analytics_market_fact_slice(),
      },
      {
        label: m.landing_analytics_fact_shows(),
        value: m.landing_analytics_market_fact_shows(),
      },
      {
        label: m.landing_analytics_fact_access(),
        value: m.landing_analytics_market_fact_access(),
      },
    ],
    competition: [
      {
        label: m.landing_analytics_fact_metric(),
        value: m.landing_analytics_competition_fact_metric(),
      },
      {
        label: m.landing_analytics_fact_excluded(),
        value: m.landing_analytics_competition_fact_excluded(),
      },
      {
        label: m.landing_analytics_fact_use(),
        value: m.landing_analytics_competition_fact_use(),
      },
    ],
    risk: [
      {
        label: m.landing_analytics_fact_coverage(),
        value: m.landing_analytics_risk_fact_coverage(),
      },
      {
        label: m.landing_analytics_fact_period(),
        value: m.landing_analytics_risk_fact_period(),
      },
      {
        label: m.landing_analytics_fact_action(),
        value: m.landing_analytics_risk_fact_action(),
      },
    ],
    region: [
      {
        label: m.landing_analytics_fact_control(),
        value: m.landing_analytics_region_fact_control(),
      },
      {
        label: m.landing_analytics_fact_compare(),
        value: m.landing_analytics_region_fact_compare(),
      },
      {
        label: m.landing_analytics_fact_next_step(),
        value: m.landing_analytics_region_fact_next_step(),
      },
    ],
    regionIndicators: [
      {
        label: m.landing_analytics_fact_focus(),
        value: m.landing_analytics_region_indicators_fact_focus(),
      },
      {
        label: m.landing_analytics_fact_breakdown(),
        value: m.landing_analytics_region_indicators_fact_breakdown(),
      },
      {
        label: m.landing_analytics_fact_purpose(),
        value: m.landing_analytics_region_indicators_fact_purpose(),
      },
    ],
    tradeMethods: [
      {
        label: m.landing_analytics_fact_focus(),
        value: m.landing_analytics_trade_methods_fact_focus(),
      },
      {
        label: m.landing_analytics_fact_signal(),
        value: m.landing_analytics_trade_methods_fact_signal(),
      },
      {
        label: m.landing_analytics_fact_why(),
        value: m.landing_analytics_trade_methods_fact_why(),
      },
    ],
  };

  const chartScaleMode: ChartScaleMode = isNormalized
    ? "normalized"
    : isLogarithmic
      ? "log"
      : "raw";
  const regionalTrendOption = buildRegionalTrendOption(
    regionalTrends,
    chartScaleMode,
    locale,
    copy,
  );

  return (
    <section id="open-data" className="space-y-8">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div className="max-w-3xl space-y-3">
          <p className="flex items-center gap-2 text-sm font-medium text-muted-foreground">
            <Globe2 className="h-3.5 w-3.5" />
            {copy.openDataBadge}
          </p>
          <div className="space-y-2">
            <h2 className="text-2xl font-semibold tracking-tight sm:text-3xl">
              {copy.publicTitle}
            </h2>
            <p className="text-sm leading-7 text-muted-foreground sm:text-base">
              {copy.publicDescription}
            </p>
            <p className="text-sm leading-7 text-muted-foreground sm:text-base">
              {copy.publicResearchNote}
            </p>
          </div>
        </div>
      </div>

      <div className="grid sm:grid-cols-3">
        {marketLoading
          ? Array.from({ length: 3 }).map((_, index) => (
              <div
                key={index}
                className="h-28 border-border py-5 sm:border-r sm:px-5 sm:first:pl-0 sm:last:border-r-0"
              >
                <Skeleton className="h-3 w-24" />
                <Skeleton className="mt-4 h-7 w-20" />
                <Skeleton className="mt-3 h-3 w-32" />
              </div>
            ))
          : summaryCards.map((card) => (
              <div
                key={card.label}
                className="border-border py-5 sm:border-r sm:px-5 sm:first:pl-0 sm:last:border-r-0"
              >
                <p className="text-sm font-medium text-muted-foreground">
                  {card.label}
                </p>
                <p className="mt-2 text-2xl font-semibold">
                  {formatCompact(card.value, locale)}
                </p>
                <p className="mt-1 text-sm text-muted-foreground">
                  {copy.period}
                </p>
              </div>
            ))}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="text-sm font-medium">{copy.chartMode}</p>
          <p className="text-xs text-muted-foreground">
            {copy.chartModeDescription}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            size="sm"
            variant={isNormalized ? "default" : "outline"}
            onClick={() => setIsNormalized((value) => !value)}
          >
            {copy.normalized}
          </Button>
          <Button
            size="sm"
            variant={isLogarithmic ? "default" : "outline"}
            onClick={() => setIsLogarithmic((value) => !value)}
          >
            {copy.logarithmic}
          </Button>
        </div>
      </div>

      <div className="space-y-12">
        <AnalyticsBlock>
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.marketTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.marketDescription}
            </p>
            <FactGrid>
              {chartFacts.market.map((item) => (
                <FactBlock key={`${item.label}-${item.value}`}>
                  <dt>{item.label}</dt>
                  <dd>{item.value}</dd>
                </FactBlock>
              ))}
            </FactGrid>
            <InsightList>
              {chartInsights.market.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </InsightList>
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
        <AnalyticsBlock reverse>
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.competitionTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.competitionDescription}
            </p>
            <FactGrid>
              {chartFacts.competition.map((item) => (
                <FactBlock key={`${item.label}-${item.value}`}>
                  <dt>{item.label}</dt>
                  <dd>{item.value}</dd>
                </FactBlock>
              ))}
            </FactGrid>
            <InsightList>
              {chartInsights.competition.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </InsightList>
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
      </div>

      <div className="space-y-12">
        <AnalyticsBlock>
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.riskByYearTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.riskByYearDescription}
            </p>
            <FactGrid>
              {chartFacts.risk.map((item) => (
                <FactBlock key={`${item.label}-${item.value}`}>
                  <dt>{item.label}</dt>
                  <dd>{item.value}</dd>
                </FactBlock>
              ))}
            </FactGrid>
            <InsightList>
              {chartInsights.risk.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </InsightList>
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

        <section className="grid gap-8 border-t border-border pt-6 lg:grid-cols-[minmax(0,1.12fr)_minmax(280px,0.88fr)] lg:items-start">
          <div className="lg:order-2">
            <div className="space-y-3">
              <div className="flex items-center gap-2 text-sm text-muted-foreground">
                <MapPin className="h-4 w-4" />
                {copy.regionDetail}
              </div>
              <div className="space-y-2">
                <h3 className="text-lg font-semibold tracking-tight">
                  {copy.regionTrends}
                </h3>
                <p className="text-sm leading-6 text-muted-foreground">
                  {copy.regionTrendsDescription}
                </p>
              </div>
              <FactGrid>
                {chartFacts.region.map((item) => (
                  <FactBlock key={`${item.label}-${item.value}`}>
                    <dt>{item.label}</dt>
                    <dd>{item.value}</dd>
                  </FactBlock>
                ))}
              </FactGrid>
              <InsightList>
                {chartInsights.region.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </InsightList>
              <div className="space-y-2">
                <Label htmlFor="public-year">{copy.yearSelector}</Label>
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
                        locale,
                      ) || copy.regionFallback(region.regionId)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <div className="lg:order-1">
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
      </div>

      <div className="space-y-12">
        <AnalyticsBlock>
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.regionIndicatorsTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.regionIndicatorsDescription}
            </p>
            <FactGrid>
              {chartFacts.regionIndicators.map((item) => (
                <FactBlock key={`${item.label}-${item.value}`}>
                  <dt>{item.label}</dt>
                  <dd>{item.value}</dd>
                </FactBlock>
              ))}
            </FactGrid>
            <InsightList>
              {chartInsights.regionIndicators.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </InsightList>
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
        <AnalyticsBlock reverse>
          <AnalyticsCopy>
            <h3 className="text-xl font-semibold tracking-tight">
              {copy.tradeMethodTitle}
            </h3>
            <p className="text-sm leading-6 text-muted-foreground">
              {copy.tradeMethodDescription}
            </p>
            <FactGrid>
              {chartFacts.tradeMethods.map((item) => (
                <FactBlock key={`${item.label}-${item.value}`}>
                  <dt>{item.label}</dt>
                  <dd>{item.value}</dd>
                </FactBlock>
              ))}
            </FactGrid>
            <InsightList>
              {chartInsights.tradeMethods.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </InsightList>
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
      </div>

      <PublicIndicatorSections initialYear={selectedYear} />
    </section>
  );
}

function AnalyticsBlock({
  reverse = false,
  children,
}: {
  reverse?: boolean;
  children: ReactNode;
}) {
  const [copy, chart] = Children.toArray(children);

  return (
    <section className="grid gap-8 border-t border-border pt-8 lg:grid-cols-[minmax(320px,0.95fr)_minmax(0,1.05fr)] lg:items-start">
      <div className={reverse ? "lg:order-2" : undefined}>{copy}</div>
      <div className={reverse ? "lg:order-1" : undefined}>{chart}</div>
    </section>
  );
}

function AnalyticsCopy({ children }: { children: ReactNode }) {
  return <div className="max-w-xl space-y-4">{children}</div>;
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

function FactGrid({ children }: { children: ReactNode }) {
  return (
    <dl className="grid gap-2 sm:grid-cols-3 lg:grid-cols-1 xl:grid-cols-3">
      {children}
    </dl>
  );
}

function FactBlock({ children }: { children: ReactNode }) {
  return (
    <div className="rounded-lg border border-border/70 bg-muted/20 px-3 py-3 [&_dd]:mt-2 [&_dd]:text-sm [&_dd]:leading-5 [&_dd]:font-medium [&_dt]:text-xs [&_dt]:font-medium [&_dt]:text-muted-foreground">
      {children}
    </div>
  );
}

function InsightList({ children }: { children: ReactNode }) {
  return (
    <ul className="space-y-3 pt-2 text-sm leading-6 text-muted-foreground [&_li]:relative [&_li]:pl-5 [&_li]:before:absolute [&_li]:before:top-2.5 [&_li]:before:left-0 [&_li]:before:size-1.5 [&_li]:before:bg-foreground">
      {children}
    </ul>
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
    contractCount: bigint;
    uniqueCustomers: bigint;
    uniqueSuppliers: bigint;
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
    years: Array<{ year: number; count: bigint }>;
  }>,
  mode: ChartScaleMode,
  locale: Locale,
  copy: PublicAnalyticsCopy,
) {
  const localizedIndicators = indicators.map((indicator) => ({
    ...indicator,
    label: localizeIndicatorLabel(indicator.label, locale),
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
    indicators: Array<{ label: string; count: bigint; indicator: string }>;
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
    localizeIndicatorLabel(label, locale),
  );
  const rawBySeries = Object.fromEntries(
    labels.map((label) => [
      label,
      visible.map((region) => {
        const match = region.indicators.find(
          (indicator) =>
            localizeIndicatorLabel(indicator.label, locale) === label,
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
          localizeRegionName(region.regionName, region.regionId, locale) ||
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
      itemStyle: { color: indicatorColorByLabel(visible, label, locale) },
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
      localizeIndicatorLabel(indicator.label, locale),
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
          localizeIndicatorLabel(indicator.label, locale),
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
        name: localizeIndicatorLabel(indicator.label, locale),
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
          (rawBySeries[localizeIndicatorLabel(indicator.label, locale)] as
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
    years: Array<{ year: number; count: bigint }>;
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
      const label = localizeTradeMethod(method, locale);
      return [
        label,
        YEARS.map((year) => {
          const match = method.years.find((item) => item.year === year);
          return Number(match?.count ?? 0);
        }),
      ];
    }),
  );
  const labels = visible.map((method) => localizeTradeMethod(method, locale));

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

function localizeTradeMethod(
  method: { tradeMethod: string; tradeMethodKk?: string },
  locale: Locale,
) {
  return locale === "kk"
    ? method.tradeMethodKk || method.tradeMethod
    : method.tradeMethod;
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
  locale: Locale,
) {
  const match = regions
    .flatMap((region) => region.indicators)
    .find(
      (indicator) => localizeIndicatorLabel(indicator.label, locale) === label,
    );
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

function localizeIndicatorLabel(label: string, locale: Locale) {
  const normalized = label.trim();
  const map: Record<string, Record<Locale, string>> = {
    "Изменение суммы контракта": {
      ru: "Изменение суммы контракта",
      en: "Contract sum increase",
      kk: "Шарт сомасының өзгеруі",
    },
    "Увеличение суммы договора": {
      ru: "Увеличение суммы договора",
      en: "Contract sum increase",
      kk: "Шарт сомасының ұлғаюы",
    },
    "Дробление контракта": {
      ru: "Дробление контракта",
      en: "Contract fragmentation",
      kk: "Шартты бөлшектеу",
    },
    "Фрагментация договора": {
      ru: "Фрагментация договора",
      en: "Contract fragmentation",
      kk: "Шартты бөлшектеу",
    },
    "Супер-демпинг": {
      ru: "Супер-демпинг",
      en: "Super-dumping",
      kk: "Супер-демпинг",
    },
    "Минимальный демпинг": {
      ru: "Минимальный демпинг",
      en: "Minimal dumping",
      kk: "Минималды демпинг",
    },
    "Минимальные демпинговые договора": {
      ru: "Минимальные демпинговые договора",
      en: "Minimal dumping contracts",
      kk: "Минималды демпинг шарттары",
    },
    "Сверх демпинговые договора": {
      ru: "Сверх демпинговые договора",
      en: "Super-dumping contracts",
      kk: "Өте демпинг шарттары",
    },
    "Ускоренные платежи": {
      ru: "Ускоренные платежи",
      en: "Accelerated payments",
      kk: "Жеделдетілген төлемдер",
    },
    "Ускоренное согласование оплаты": {
      ru: "Ускоренное согласование оплаты",
      en: "Accelerated payment approval",
      kk: "Төлемді жедел келісу",
    },
    "Аномальные цены": {
      ru: "Аномальные цены",
      en: "Anomalous prices",
      kk: "Аномалды бағалар",
    },
    "Интенсивность партнёрства": {
      ru: "Интенсивность партнёрства",
      en: "Partnership intensity",
      kk: "Серіктестік қарқындылығы",
    },
    "Анализ интенсивности партнерства": {
      ru: "Анализ интенсивности партнерства",
      en: "Partnership intensity",
      kk: "Серіктестік қарқындылығы",
    },
    "Совместные участники": {
      ru: "Совместные участники",
      en: "Joint bidders",
      kk: "Бірлескен қатысушылар",
    },
    "Частые совместные участники": {
      ru: "Частые совместные участники",
      en: "Frequent joint bidders",
      kk: "Жиі бірлескен қатысушылар",
    },
  };
  return map[normalized]?.[locale] ?? normalized;
}

function localizeRegionName(name: string, id: number, locale: Locale) {
  if (locale === "ru" || !name) return name;

  const map: Record<number, Record<Exclude<Locale, "ru">, string>> = {
    1: { en: "Astana", kk: "Астана" },
    2: { en: "Almaty", kk: "Алматы" },
    3: { en: "Shymkent", kk: "Шымкент" },
    4: { en: "Akmola region", kk: "Ақмола облысы" },
    5: { en: "Aktobe region", kk: "Ақтөбе облысы" },
    6: { en: "Almaty region", kk: "Алматы облысы" },
    7: { en: "Atyrau region", kk: "Атырау облысы" },
    8: { en: "East Kazakhstan region", kk: "Шығыс Қазақстан облысы" },
    9: { en: "Zhambyl region", kk: "Жамбыл облысы" },
    10: { en: "West Kazakhstan region", kk: "Батыс Қазақстан облысы" },
    11: { en: "Karaganda region", kk: "Қарағанды облысы" },
    12: { en: "Kostanay region", kk: "Қостанай облысы" },
    13: { en: "Kyzylorda region", kk: "Қызылорда облысы" },
    14: { en: "Mangystau region", kk: "Маңғыстау облысы" },
    15: { en: "Pavlodar region", kk: "Павлодар облысы" },
    16: { en: "North Kazakhstan region", kk: "Солтүстік Қазақстан облысы" },
    17: { en: "Turkestan region", kk: "Түркістан облысы" },
    18: { en: "Abai region", kk: "Абай облысы" },
    19: { en: "Jetisu region", kk: "Жетісу облысы" },
    20: { en: "Ulytau region", kk: "Ұлытау облысы" },
  };
  return map[id]?.[locale] ?? name;
}

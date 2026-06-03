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

const copyByLocale: Record<
  Locale,
  {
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
  }
> = {
  ru: {
    openDataBadge: "Открытые исторические данные 2016-2019",
    publicTitle: "Публичная аналитика по закупкам без регистрации",
    publicDescription:
      "На главной странице доступны ключевые индикаторы, региональные срезы, исторические тренды и таблицы индикаторов за 2016-2019 годы. Данные за 2020+ и рабочие инструменты расследования доступны после входа.",
    publicResearchNote:
      "Это исследовательский проект: здесь открыт исторический срез для свободного просмотра без авторизации и без выгрузок.",
    fullAccessTitle: (currentYear) =>
      `Полный доступ к данным 2016-${currentYear}`,
    fullAccessDescription:
      "Внутри системы доступны дополнительные годы, граф связей, поиск компаний и рабочие разделы аналитика.",
    contracts: "Контрактов",
    customers: "Заказчиков",
    suppliers: "Поставщиков",
    period: "За период 2016-2019",
    chartMode: "Режим графиков",
    chartModeDescription:
      "Нормализация и логарифмизация переключаются отдельно. Если включены обе, приоритет у нормализации.",
    normalized: "Нормализация",
    logarithmic: "Логарифмизация",
    marketTitle: "Динамика рынка",
    marketDescription: "Контракты, заказчики и поставщики по годам",
    competitionTitle: "Конкуренция в тендерах",
    competitionDescription: "Среднее число участников без прямых закупок",
    riskByYearTitle: "Индикаторы риска по годам",
    riskByYearDescription:
      "Все основные и партнерские индикаторы за 2016-2019 годы",
    regionDetail: "Детальная динамика по региону",
    regionTrends: "Тренды по региону",
    regionTrendsDescription:
      "Индикаторы и количество контрактов за 2016-2019 годы",
    yearSelector: "Год для таблиц и регионального среза",
    selectRegion: "Выберите регион",
    regionFallback: (id) => `Регион ${id}`,
    regionIndicatorsTitle: "Индикаторы по регионам",
    regionIndicatorsDescription:
      "Региональный срез за выбранный год открытого периода",
    tradeMethodTitle: "Партнерства по способам закупки",
    tradeMethodDescription:
      "Крупнейшие способы закупки в публичном периоде 2016-2019",
    competition: "Конкуренция",
    tooltipNormalized: "норм.",
    tooltipLog: "лог.",
    tooltipValue: "знач.",
  },
  en: {
    openDataBadge: "Open historical data for 2016-2019",
    publicTitle: "Public procurement analytics without registration",
    publicDescription:
      "The main page includes key indicators, regional breakdowns, historical trends, and indicator tables for 2016-2019. Data for 2020+ and investigation tools are available after sign in.",
    publicResearchNote:
      "This is a research project: the historical slice is open for viewing without authorization and without exports.",
    fullAccessTitle: (currentYear) => `Full access to 2016-${currentYear} data`,
    fullAccessDescription:
      "Inside the system, additional years, the relationship graph, company search, and analyst work sections are available.",
    contracts: "Contracts",
    customers: "Customers",
    suppliers: "Suppliers",
    period: "For 2016-2019",
    chartMode: "Chart mode",
    chartModeDescription:
      "Normalization and logarithmic scale are switched separately. If both are enabled, normalization takes priority.",
    normalized: "Normalization",
    logarithmic: "Log scale",
    marketTitle: "Market dynamics",
    marketDescription: "Contracts, customers, and suppliers by year",
    competitionTitle: "Tender competition",
    competitionDescription: "Average number of bidders excluding direct awards",
    riskByYearTitle: "Risk indicators by year",
    riskByYearDescription: "All main and partnership indicators for 2016-2019",
    regionDetail: "Detailed regional dynamics",
    regionTrends: "Regional trends",
    regionTrendsDescription: "Indicators and contract counts for 2016-2019",
    yearSelector: "Year for tables and regional breakdown",
    selectRegion: "Select region",
    regionFallback: (id) => `Region ${id}`,
    regionIndicatorsTitle: "Indicators by region",
    regionIndicatorsDescription:
      "Regional breakdown for the selected open year",
    tradeMethodTitle: "Partnerships by procurement method",
    tradeMethodDescription:
      "Largest procurement methods in the public 2016-2019 period",
    competition: "Competition",
    tooltipNormalized: "norm.",
    tooltipLog: "log",
    tooltipValue: "value",
  },
  kk: {
    openDataBadge: "2016-2019 жылдардағы ашық тарихи деректер",
    publicTitle: "Тіркелусіз мемлекеттік сатып алу аналитикасы",
    publicDescription:
      "Басты бетте 2016-2019 жылдар бойынша негізгі индикаторлар, өңірлік кесінділер, тарихи трендтер және индикатор кестелері қолжетімді. 2020+ деректері мен тергеу құралдары жүйеге кіргеннен кейін ашылады.",
    publicResearchNote:
      "Бұл зерттеу жобасы: тарихи деректер кесіндісі авторизациясыз және экспортсыз еркін қарауға ашық.",
    fullAccessTitle: (currentYear) =>
      `2016-${currentYear} деректеріне толық қолжетімділік`,
    fullAccessDescription:
      "Жүйенің ішінде қосымша жылдар, байланыстар графы, компанияларды іздеу және талдаушының жұмыс бөлімдері қолжетімді.",
    contracts: "Шарттар",
    customers: "Тапсырыс берушілер",
    suppliers: "Жеткізушілер",
    period: "2016-2019 кезеңі",
    chartMode: "График режимі",
    chartModeDescription:
      "Нормализация мен логарифмдік шкала бөлек қосылады. Екеуі де қосылса, нормализация басым болады.",
    normalized: "Нормализация",
    logarithmic: "Логарифмдік шкала",
    marketTitle: "Нарық динамикасы",
    marketDescription:
      "Жылдар бойынша шарттар, тапсырыс берушілер және жеткізушілер",
    competitionTitle: "Тендердегі бәсеке",
    competitionDescription:
      "Тікелей сатып алуларды қоспағандағы қатысушылардың орташа саны",
    riskByYearTitle: "Жылдар бойынша тәуекел индикаторлары",
    riskByYearDescription:
      "2016-2019 жылдардағы негізгі және серіктестік индикаторлары",
    regionDetail: "Өңір бойынша егжей-тегжейлі динамика",
    regionTrends: "Өңірлік трендтер",
    regionTrendsDescription:
      "2016-2019 жылдардағы индикаторлар және шарттар саны",
    yearSelector: "Кестелер мен өңірлік кесіндіге арналған жыл",
    selectRegion: "Өңірді таңдаңыз",
    regionFallback: (id) => `Өңір ${id}`,
    regionIndicatorsTitle: "Өңірлер бойынша индикаторлар",
    regionIndicatorsDescription: "Таңдалған ашық жыл бойынша өңірлік кесінді",
    tradeMethodTitle: "Сатып алу тәсілдері бойынша серіктестіктер",
    tradeMethodDescription:
      "2016-2019 ашық кезеңіндегі ең ірі сатып алу тәсілдері",
    competition: "Бәсеке",
    tooltipNormalized: "норм.",
    tooltipLog: "лог.",
    tooltipValue: "мән",
  },
};

type PublicAnalyticsCopy = (typeof copyByLocale)[Locale];

export function PublicAnalyticsSection() {
  const locale = getLocale();
  const copy = copyByLocale[locale];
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
      { label: copy.contracts, value: Number(marketStats.totalContracts) },
      { label: copy.customers, value: Number(marketStats.totalCustomers) },
      { label: copy.suppliers, value: Number(marketStats.totalSuppliers) },
    ];
  }, [copy.contracts, copy.customers, copy.suppliers, marketStats]);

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
          <Badge variant="secondary" className="gap-2 rounded-full px-3 py-1">
            <Globe2 className="h-3.5 w-3.5" />
            {copy.openDataBadge}
          </Badge>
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

        <Card className="max-w-md border-primary/20 bg-background/85">
          <CardContent className="flex items-start gap-3 p-4">
            <div className="rounded-xl bg-primary/10 p-2 text-primary">
              <LockKeyhole className="h-4 w-4" />
            </div>
            <div className="space-y-3">
              <div>
                <p className="font-medium">
                  {copy.fullAccessTitle(currentYear)}
                </p>
                <p className="text-sm leading-6 text-muted-foreground">
                  {copy.fullAccessDescription}
                </p>
              </div>
              <Button asChild size="sm" className="rounded-full px-4">
                <Link to="/login">
                  {m.common_go_to_login()}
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
                    {formatCompact(card.value, locale)}
                  </p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {copy.period}
                  </p>
                </CardContent>
              </Card>
            ))}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 rounded-[1.25rem] border bg-card/70 px-4 py-3">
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

      <div className="grid gap-6 xl:grid-cols-2">
        <ChartCard
          title={copy.marketTitle}
          description={copy.marketDescription}
          loading={marketLoading}
          option={buildMarketOption(
            marketStats?.years ?? [],
            chartScaleMode,
            copy,
            locale,
          )}
          height="420px"
        />
        <ChartCard
          title={copy.competitionTitle}
          description={copy.competitionDescription}
          loading={competitionLoading}
          option={buildCompetitionOption(
            tenderCompetition?.years ?? [],
            chartScaleMode,
            copy,
            locale,
          )}
          height="420px"
        />
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1.2fr)_minmax(340px,0.95fr)]">
        <ChartCard
          title={copy.riskByYearTitle}
          description={copy.riskByYearDescription}
          loading={byYearLoading}
          option={buildIndicatorYearOption(
            indicatorsByYear?.indicators ?? [],
            chartScaleMode,
            locale,
            copy,
          )}
          height="520px"
          defaultHiddenNames={DEFAULT_HIDDEN_YEAR_INDICATORS}
        />

        <Card className="rounded-[1.5rem] border bg-card/85">
          <CardHeader className="space-y-3">
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              <MapPin className="h-4 w-4" />
              {copy.regionDetail}
            </div>
            <div className="space-y-2">
              <CardTitle>{copy.regionTrends}</CardTitle>
              <CardDescription>{copy.regionTrendsDescription}</CardDescription>
            </div>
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
          title={copy.regionIndicatorsTitle}
          description={copy.regionIndicatorsDescription}
          loading={byRegionLoading}
          option={buildRegionOption(
            indicatorsByRegion?.regions ?? [],
            chartScaleMode,
            locale,
            copy,
          )}
          height="520px"
        />
        <ChartCard
          title={copy.tradeMethodTitle}
          description={copy.tradeMethodDescription}
          loading={tradeLoading}
          option={buildTradeMethodOption(
            procurementByTradeMethod?.tradeMethods ?? [],
            chartScaleMode,
            locale,
            copy,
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

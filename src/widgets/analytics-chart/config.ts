import type { ComposeOption } from "echarts/core";
import type {
  LineSeriesOption,
  BarSeriesOption,
  PieSeriesOption,
} from "echarts/charts";
import type {
  TooltipComponentOption,
  LegendComponentOption,
  GridComponentOption,
} from "echarts/components";
import { api } from "@/shared/api";
import {
  transformIndicatorsByYear,
  transformIndicatorsByYearNormalized,
  transformIndicatorsByRegion,
  transformIndicatorsByRegionNormalized,
  transformMarketStats,
  transformMarketStatsNormalized,
  transformTenderCompetition,
  transformParticipantDistribution,
  transformHighRiskCobidders,
  transformHighRiskCobiddersNormalized,
  transformPartnershipByTrade,
} from "./transformers";

type EChartsOption = ComposeOption<
  | TooltipComponentOption
  | LegendComponentOption
  | GridComponentOption
  | LineSeriesOption
  | BarSeriesOption
  | PieSeriesOption
>;

export type ChartSection = "indicators" | "market" | "risks";

export interface YearParams {
  fromYear: number;
  toYear: number;
}

export interface ChartConfig {
  key: string;
  title: string;
  description: string;
  section: ChartSection;
  supportsYearFilter: boolean;
  queryFn: (params: YearParams) => Promise<unknown>;
  transformer: (data: unknown) => EChartsOption;
  /** Key of the paired normalized chart (for correlation analysis) */
  pairedWith?: string;
  /** If true, this is a normalized variant (shows % scale) */
  isNormalized?: boolean;
}

export const DEFAULT_FROM_YEAR = 2016;
const currentYear = new Date().getFullYear();

export const ANALYTICS_CHARTS: ChartConfig[] = [
  // === Секция: Динамика индикаторов ===
  {
    key: "indicators-by-year",
    title: "Динамика индикаторов",
    description: "Тренды индикаторов по годам",
    section: "indicators",
    supportsYearFilter: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getIndicatorsByYear({ fromYear, toYear }),
    transformer: transformIndicatorsByYear as (data: unknown) => EChartsOption,
    pairedWith: "indicators-by-year-normalized",
  },
  {
    key: "indicators-by-year-normalized",
    title: "Динамика (нормализованная)",
    description: "Все индикаторы приведены к шкале 0-100% для анализа корреляций",
    section: "indicators",
    supportsYearFilter: true,
    isNormalized: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getIndicatorsByYear({ fromYear, toYear }),
    transformer: transformIndicatorsByYearNormalized as (data: unknown) => EChartsOption,
  },
  {
    key: "indicators-by-region",
    title: "Распределение по регионам",
    description: "Индикаторы в разрезе регионов",
    section: "indicators",
    supportsYearFilter: false,
    queryFn: () => api.getIndicatorsByRegion({}),
    transformer: transformIndicatorsByRegion as (
      data: unknown,
    ) => EChartsOption,
    pairedWith: "indicators-by-region-normalized",
  },
  {
    key: "indicators-by-region-normalized",
    title: "Регионы (на 1000 договоров)",
    description: "Нормализованные индикаторы на 1000 договоров по регионам",
    section: "indicators",
    supportsYearFilter: false,
    isNormalized: true,
    queryFn: () => api.getIndicatorsByRegion({}),
    transformer: transformIndicatorsByRegionNormalized as (
      data: unknown,
    ) => EChartsOption,
  },

  // === Секция: Анализ рынка ===
  {
    key: "market-stats",
    title: "Статистика рынка",
    description: "Контракты, поставщики и заказчики по годам",
    section: "market",
    supportsYearFilter: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getMarketStatsByYear({ fromYear, toYear }),
    transformer: transformMarketStats as (data: unknown) => EChartsOption,
    pairedWith: "market-stats-normalized",
  },
  {
    key: "market-stats-normalized",
    title: "Рост рынка (YoY %)",
    description: "Годовой темп роста контрактов, поставщиков и заказчиков",
    section: "market",
    supportsYearFilter: true,
    isNormalized: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getMarketStatsByYear({ fromYear, toYear }),
    transformer: transformMarketStatsNormalized as (data: unknown) => EChartsOption,
  },
  {
    key: "tender-competition",
    title: "Конкурентность тендеров",
    description: "Среднее количество участников в тендерах",
    section: "market",
    supportsYearFilter: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getTenderCompetitionByYear({ fromYear, toYear }),
    transformer: transformTenderCompetition as (data: unknown) => EChartsOption,
  },
  {
    key: "tender-competition-no-direct",
    title: "Конкурентность без прямых закупок",
    description: "Среднее количество участников (исключая закупки из одного источника)",
    section: "market",
    supportsYearFilter: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getTenderCompetitionByYear({
        fromYear,
        toYear,
        excludeDirectProcurement: true,
      }),
    transformer: transformTenderCompetition as (data: unknown) => EChartsOption,
  },
  {
    key: "participant-distribution",
    title: "Распределение по участникам",
    description: "Доля тендеров по количеству участников",
    section: "market",
    supportsYearFilter: false,
    queryFn: () => api.getTenderParticipantDistribution({}),
    transformer: transformParticipantDistribution as (
      data: unknown,
    ) => EChartsOption,
  },
  {
    key: "participant-distribution-no-direct",
    title: "Распределение без прямых закупок",
    description: "Доля тендеров по участникам (исключая закупки из одного источника)",
    section: "market",
    supportsYearFilter: false,
    queryFn: () =>
      api.getTenderParticipantDistribution({ excludeDirectProcurement: true }),
    transformer: transformParticipantDistribution as (
      data: unknown,
    ) => EChartsOption,
  },

  // === Секция: Анализ рисков ===
  {
    key: "high-risk-cobidders",
    title: "Высокорисковые со-участники",
    description: "Пары с высокой частотой совместного участия (>70%)",
    section: "risks",
    supportsYearFilter: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getHighRiskCobiddersByYear({ fromYear, toYear }),
    transformer: transformHighRiskCobidders as (data: unknown) => EChartsOption,
    pairedWith: "high-risk-cobidders-normalized",
  },
  {
    key: "high-risk-cobidders-normalized",
    title: "Со-участники (нормализованный)",
    description: "Нормализованный индекс высокорисковых пар (0-100%)",
    section: "risks",
    supportsYearFilter: true,
    isNormalized: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getHighRiskCobiddersByYear({ fromYear, toYear }),
    transformer: transformHighRiskCobiddersNormalized as (data: unknown) => EChartsOption,
  },
  {
    key: "partnership-by-trade",
    title: "Партнёрства по методам торговли",
    description: "Интенсивность партнёрств по методам закупок",
    section: "risks",
    supportsYearFilter: true,
    queryFn: ({ fromYear, toYear }) =>
      api.getPartnershipByTradeMethod({ fromYear, toYear }),
    transformer: transformPartnershipByTrade as (
      data: unknown,
    ) => EChartsOption,
  },
];

// Helper to get charts by section
export const getChartsBySection = (section: ChartSection): ChartConfig[] =>
  ANALYTICS_CHARTS.filter((chart) => chart.section === section);

// Section titles
export const SECTION_TITLES: Record<ChartSection, string> = {
  indicators: "Динамика индикаторов",
  market: "Анализ рынка",
  risks: "Анализ рисков",
};

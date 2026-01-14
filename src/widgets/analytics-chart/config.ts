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
  transformIndicatorsByRegion,
  transformMarketStats,
  transformTenderCompetition,
  transformParticipantDistribution,
  transformHighRiskCobidders,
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

export interface ChartConfig {
  key: string;
  title: string;
  description: string;
  section: ChartSection;
  queryFn: () => Promise<unknown>;
  transformer: (data: unknown) => EChartsOption;
}

const currentYear = new Date().getFullYear();

export const ANALYTICS_CHARTS: ChartConfig[] = [
  // === Секция: Динамика индикаторов ===
  {
    key: "indicators-by-year",
    title: "Динамика индикаторов",
    description: "Тренды индикаторов по годам",
    section: "indicators",
    queryFn: () =>
      api.getIndicatorsByYear({ fromYear: 2016, toYear: currentYear }),
    transformer: transformIndicatorsByYear as (data: unknown) => EChartsOption,
  },
  {
    key: "indicators-by-region",
    title: "Распределение по регионам",
    description: "Индикаторы в разрезе регионов",
    section: "indicators",
    queryFn: () => api.getIndicatorsByRegion({}),
    transformer: transformIndicatorsByRegion as (
      data: unknown,
    ) => EChartsOption,
  },

  // === Секция: Анализ рынка ===
  {
    key: "market-stats",
    title: "Статистика рынка",
    description: "Контракты, поставщики и заказчики по годам",
    section: "market",
    queryFn: () =>
      api.getMarketStatsByYear({ fromYear: 2016, toYear: currentYear }),
    transformer: transformMarketStats as (data: unknown) => EChartsOption,
  },
  {
    key: "tender-competition",
    title: "Конкурентность тендеров",
    description: "Среднее количество участников в тендерах",
    section: "market",
    queryFn: () =>
      api.getTenderCompetitionByYear({ fromYear: 2016, toYear: currentYear }),
    transformer: transformTenderCompetition as (data: unknown) => EChartsOption,
  },
  {
    key: "tender-competition-no-direct",
    title: "Конкурентность без прямых закупок",
    description: "Среднее количество участников (исключая закупки из одного источника)",
    section: "market",
    queryFn: () =>
      api.getTenderCompetitionByYear({
        fromYear: 2016,
        toYear: currentYear,
        excludeDirectProcurement: true,
      }),
    transformer: transformTenderCompetition as (data: unknown) => EChartsOption,
  },
  {
    key: "participant-distribution",
    title: "Распределение по участникам",
    description: "Доля тендеров по количеству участников",
    section: "market",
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
    queryFn: () =>
      api.getHighRiskCobiddersByYear({ fromYear: 2016, toYear: currentYear }),
    transformer: transformHighRiskCobidders as (data: unknown) => EChartsOption,
  },
  {
    key: "partnership-by-trade",
    title: "Партнёрства по методам торговли",
    description: "Интенсивность партнёрств по методам закупок",
    section: "risks",
    queryFn: () =>
      api.getPartnershipByTradeMethod({ fromYear: 2016, toYear: currentYear }),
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

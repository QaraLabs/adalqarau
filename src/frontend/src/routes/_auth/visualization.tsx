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
import { useEffect, useRef, useState } from "react";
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
import { useRegionLabels } from "@/lib/bindings";
import { formatNumber } from "@/lib/formatters";
import type { Locale } from "@/lib/locale";
import { getLocale } from "@/paraglide/runtime.js";
import { IndicatorStatus } from "@/shared/api/proto";
import {
  useHighRiskCobidders,
  useIndicatorStatusDistribution,
  useIndicatorsByRegion,
  useIndicatorsByYear,
  useMarketStats,
  useProcurementByTradeMethod,
  useRegionalTrends,
  useTenderCompetition,
  useTenderDistribution,
} from "@/shared/api/visualization";
import type {
  HighRiskYearStats,
  IndicatorStatusCounts,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TradeMethodData,
  YearCount,
} from "@/shared/api/visualization";

type IndicatorType = "main" | "partnership" | "all";
const VISUALIZATION_PAGE_TABS = [
  "overview",
  "competition",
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
  | "/indicators/joint-bidders";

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
  allTenders: CHART_COLORS.blue,
  competitiveTenders: CHART_COLORS.green,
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
};

const DEFAULT_HIDDEN_YEAR_INDICATORS = ["ANOMALOUS_PRICES"];
const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

const copyByLocale = {
  ru: {
    title: "Аналитика",
    description: "Статистика госзакупок и коррупционных рисков",
    pageTabs: {
      overview: "Обзор",
      competition: "Конкуренция",
      risk: "Индикаторы риска",
      regions: "Регионы",
      methods: "Способы закупки",
      networks: "Связи",
    },
    showCurrentYear: (year: number) => `Показать ${year} год`,
    all: "Все",
    clear: "Очистить",
    contracts: "Договоры",
    contractsTotal: "Всего контрактов",
    customers: "Заказчики",
    suppliers: "Поставщики",
    risk60: "Риск 60+",
    open: "Открыть",
    openList: "К списку",
    openGroups: "Открыть группы",
    goToIndicator: "К индикатору",
    marketByYearTitle: "Динамика рынка по годам",
    marketByYearDescription: "Общее число контрактов, заказчиков и поставщиков",
    cumulativeMarketTitle: "Накопительный рост рынка",
    cumulativeMarketDescription: "Суммарная динамика по годам",
    checkContractsTitle: "Проверить договоры",
    checkContractsFallback:
      "Открыть список рискованных договоров с сортировкой по оценке",
    contractsInSample: (year: number, count: string) =>
      `${year}: ${count} договоров в выборке`,
    highRisksFirst: "По умолчанию первыми идут высокие риски",
    yearToYear: (value: string) => `Год к году: ${value}`,
    inspectCompanyTitle: "Разобрать компанию",
    inspectCompanyDescription:
      "Перейти к карточке компании, её индикаторам и связям",
    inspectCompanyMeta: "Подходит после выбора БИН из графа или таблиц",
    companySearch: "Поиск компаний",
    signalsTitle: "Сигналы к обработке",
    signalsDescription: "Открыть договоры с повышенной оценкой риска",
    signalsMeta: "Фильтр можно уточнить по региону, БИН и способу закупки",
    competitionSection: "Конкуренция в тендерах",
    avgParticipantsTitle: "Среднее количество участников по годам",
    avgParticipantsDescription:
      "Сравнение всех тендеров и тендеров без прямых закупок",
    participantDistributionTitle: "Распределение по числу участников",
    allTenders: "Все тендеры",
    competitiveDistributionTitle: "Распределение (без прямых закупок)",
    competitiveTenders: "Тендеры с конкурентными процедурами",
    withoutDirectProcurement: "Без прямых закупок",
    participantShort: "участн.",
    cumulativeSuffix: "накопл.",
    distribution: "Распределение",
    indicatorTrendsSection: "Тренды индикаторов",
    indicatorsByYearTitle: "Количество индикаторов по годам",
    indicatorsByYearDescription: "Динамика выявленных индикаторов риска",
    normalizedValues: "Нормализованные значения",
    logScale: "Лог. шкала",
    normalized: "Нормализовано",
    topYearIndicatorTitle: "Самый заметный годовой индикатор",
    noIndicatorData: "Нет данных по выбранному набору индикаторов",
    suspiciousContractsTitle: "Подозрительные договоры",
    suspiciousContractsDescription:
      "Сопоставить динамику индикаторов со списком договоров",
    suspiciousContractsMeta:
      "Список открывается с наиболее рискованных записей",
    regionalAnalysisSection: "Региональный анализ",
    indicatorsByRegionTitle: "Индикаторы по регионам",
    normalizedRegionDescription:
      "Нормализованное распределение для сравнения регионов",
    totalRegionDescription: "Общее количество индикаторов в каждом регионе",
    regionalTrendsTitle: "Тренды по региону",
    normalizedRegionalTrendsDescription: "Нормализованная динамика индикаторов",
    regionalTrendsDescription: "Динамика индикаторов в выбранном регионе",
    selectRegion: "Выбрать регион",
    selectRegionPrompt: "Выберите регион для отображения трендов",
    unspecifiedRegion: "Не отсортированные",
    regionFallback: (id: number) => `Регион ${id}`,
    topRegionTitle: "Регион с максимумом сигналов",
    noRegionData: "Нет данных по выбранному набору региональных индикаторов",
    openRegionContractsMeta: "Открыть договоры с фильтром по региону",
    regionContracts: "Договоры региона",
    activeIndicator: (region: string) => `Активный индикатор: ${region}`,
    activeRegionIndicator: "Активный индикатор региона",
    selectRegionForTrend: "Выберите регион, чтобы увидеть действие по тренду",
    tradeMethodsSection: "Способы закупки",
    chooseMethods: "Выберите способы",
    partnershipsByMethodTitle: "Партнерства по способам закупки",
    partnershipsByMethodDescription:
      "Распределение партнерств по годам и способам",
    methodShareTitle: "Доля способов закупки",
    methodShareDescription: "Процентное соотношение по годам",
    topTradeMethodTitle: "Способ закупки с максимумом",
    noTradeMethodSelected: "Выберите хотя бы один способ закупки",
    tradeMethodPeak: (year: number) => `Пик: ${year} год`,
    tradeMethodFilterMeta: "Фильтр выше управляет этим действием",
    tradeMethodFallback: (index: number) => `Способ ${index + 1}`,
    jointBiddersTitle: "Совместные участники",
    jointBiddersDescription:
      "Перейти к списку пар и групп с частыми совместными участиями",
    jointBiddersMeta:
      "Используйте годовой фильтр в индикаторе для сверки с графиком",
    indicatorStatusesSection: "Статусы индикаторов",
    statusDistributionTitle: "Распределение по статусам",
    statusDistributionDescription: "Текущее состояние обработки индикаторов",
    processingQueueTitle: "Очередь обработки",
    processingQueueDescription: (label: string, count: string) =>
      `${label}: ${count} на рассмотрении или в работе`,
    noActiveQueue: "Нет активных индикаторов в очереди",
    statusFilterMeta: "Открыть соответствующий список с фильтром статуса",
    highRiskCobiddersSection: "Совместные участники высокого риска",
    groupsByYearTitle: "Группы по годам",
    groupsByYearDescription: "Число групп совместных участников",
    groupDetailsTitle: "Детализация групп",
    groupDetailsDescription:
      "Перейти от годового графика к строкам индикатора совместных участников",
    yearMeta: (year: number) => `Год: ${year}`,
    yearManualMeta: "Год будет выбран в списке вручную",
    indicatorStatDescription: (label: string, count: string, year: number) =>
      `${label}: ${count} сигналов за ${year} год`,
    indicatorActionMeta: "Открыть список индикатора с фильтром по году",
    indicatorLoadingMeta: "Данные появятся после загрузки графика",
    signalCount: (count: string) => `${count} сигналов`,
    indicatorCount: (count: string) => `${count} индикаторов`,
    moreItems: (count: number) => `Еще ${count}`,
    tabs: {
      all: "Все",
      main: "Количественные",
      partnership: "Партнерские",
    },
    statuses: {
      pending: "На рассмотрении",
      inProgress: "В работе",
      resolved: "Решено",
      rejected: "Отклонено",
    },
    indicators: {
      CONTRACT_SUM_INCREASE: "Увеличение суммы договора",
      CONTRACT_FRAGMENTATION: "Фрагментация договора",
      SUPER_DUMPING: "Сверхдемпинговые договоры",
      MINIMAL_DUMPING: "Договоры с минимальным демпингом",
      ACCELERATED_PAYMENTS: "Ускоренное согласование оплаты",
      ANOMALOUS_PRICES: "Аномальные цены",
      PARTNERSHIP_INTENSITY: "Анализ интенсивности партнёрства",
      JOINT_BIDDERS: "Частые совместные участия в тендерах",
    },
  },
  en: {
    title: "Analytics",
    description: "Public procurement and corruption risk statistics",
    pageTabs: {
      overview: "Overview",
      competition: "Competition",
      risk: "Risk indicators",
      regions: "Regions",
      methods: "Procurement methods",
      networks: "Networks",
    },
    showCurrentYear: (year: number) => `Show ${year}`,
    all: "All",
    clear: "Clear",
    contracts: "Contracts",
    contractsTotal: "Total contracts",
    customers: "Customers",
    suppliers: "Suppliers",
    risk60: "Risk 60+",
    open: "Open",
    openList: "Open list",
    openGroups: "Open groups",
    goToIndicator: "To indicator",
    marketByYearTitle: "Market dynamics by year",
    marketByYearDescription: "Total contracts, customers, and suppliers",
    cumulativeMarketTitle: "Cumulative market growth",
    cumulativeMarketDescription: "Cumulative dynamics by year",
    checkContractsTitle: "Review contracts",
    checkContractsFallback:
      "Open the risky contracts list sorted by risk score",
    contractsInSample: (year: number, count: string) =>
      `${year}: ${count} contracts in the sample`,
    highRisksFirst: "High-risk contracts are shown first by default",
    yearToYear: (value: string) => `Year over year: ${value}`,
    inspectCompanyTitle: "Inspect company",
    inspectCompanyDescription:
      "Open the company profile, indicators, and relationships",
    inspectCompanyMeta: "Useful after selecting a BIN from a graph or table",
    companySearch: "Company search",
    signalsTitle: "Signals to process",
    signalsDescription: "Open contracts with elevated risk score",
    signalsMeta: "Filter by region, BIN, and procurement method",
    competitionSection: "Tender competition",
    avgParticipantsTitle: "Average participants by year",
    avgParticipantsDescription:
      "Comparison of all tenders and tenders excluding direct awards",
    participantDistributionTitle: "Distribution by participant count",
    allTenders: "All tenders",
    competitiveDistributionTitle: "Distribution excluding direct awards",
    competitiveTenders: "Tenders with competitive procedures",
    withoutDirectProcurement: "Excluding direct awards",
    participantShort: "participants",
    cumulativeSuffix: "cumulative",
    distribution: "Distribution",
    indicatorTrendsSection: "Indicator trends",
    indicatorsByYearTitle: "Indicators by year",
    indicatorsByYearDescription: "Detected risk indicator dynamics",
    normalizedValues: "Normalized values",
    logScale: "Log scale",
    normalized: "Normalized",
    topYearIndicatorTitle: "Most prominent yearly indicator",
    noIndicatorData: "No data for the selected indicator set",
    suspiciousContractsTitle: "Suspicious contracts",
    suspiciousContractsDescription:
      "Compare indicator dynamics with the contracts list",
    suspiciousContractsMeta: "The list opens with the riskiest records first",
    regionalAnalysisSection: "Regional analysis",
    indicatorsByRegionTitle: "Indicators by region",
    normalizedRegionDescription:
      "Normalized distribution for comparing regions",
    totalRegionDescription: "Total number of indicators in each region",
    regionalTrendsTitle: "Regional trends",
    normalizedRegionalTrendsDescription: "Normalized indicator dynamics",
    regionalTrendsDescription: "Indicator dynamics in the selected region",
    selectRegion: "Select region",
    selectRegionPrompt: "Select a region to view trends",
    unspecifiedRegion: "Unsorted",
    regionFallback: (id: number) => `Region ${id}`,
    topRegionTitle: "Region with the most signals",
    noRegionData: "No data for the selected regional indicator set",
    openRegionContractsMeta: "Open contracts filtered by region",
    regionContracts: "Region contracts",
    activeIndicator: (region: string) => `Active indicator: ${region}`,
    activeRegionIndicator: "Active regional indicator",
    selectRegionForTrend: "Select a region to see the trend action",
    tradeMethodsSection: "Procurement methods",
    chooseMethods: "Select methods",
    partnershipsByMethodTitle: "Partnerships by procurement method",
    partnershipsByMethodDescription:
      "Partnership distribution by year and method",
    methodShareTitle: "Procurement method share",
    methodShareDescription: "Percentage distribution by year",
    topTradeMethodTitle: "Top procurement method",
    noTradeMethodSelected: "Select at least one procurement method",
    tradeMethodPeak: (year: number) => `Peak: ${year}`,
    tradeMethodFilterMeta: "The filter above controls this action",
    tradeMethodFallback: (index: number) => `Method ${index + 1}`,
    jointBiddersTitle: "Joint bidders",
    jointBiddersDescription:
      "Open pairs and groups with frequent joint participation",
    jointBiddersMeta: "Use the indicator year filter to compare with the chart",
    indicatorStatusesSection: "Indicator statuses",
    statusDistributionTitle: "Status distribution",
    statusDistributionDescription: "Current indicator processing state",
    processingQueueTitle: "Processing queue",
    processingQueueDescription: (label: string, count: string) =>
      `${label}: ${count} in review or in progress`,
    noActiveQueue: "No active indicators in the queue",
    statusFilterMeta: "Open the related list with status filter",
    highRiskCobiddersSection: "High-risk joint bidders",
    groupsByYearTitle: "Groups by year",
    groupsByYearDescription: "Number of joint bidder groups",
    groupDetailsTitle: "Group details",
    groupDetailsDescription:
      "Open rows for the joint bidders indicator from the yearly chart",
    yearMeta: (year: number) => `Year: ${year}`,
    yearManualMeta: "The year will be selected manually in the list",
    indicatorStatDescription: (label: string, count: string, year: number) =>
      `${label}: ${count} signals in ${year}`,
    indicatorActionMeta: "Open indicator list filtered by year",
    indicatorLoadingMeta: "Data will appear after the chart loads",
    signalCount: (count: string) => `${count} signals`,
    indicatorCount: (count: string) => `${count} indicators`,
    moreItems: (count: number) => `${count} more`,
    tabs: {
      all: "All",
      main: "Quantitative",
      partnership: "Partnership",
    },
    statuses: {
      pending: "In review",
      inProgress: "In progress",
      resolved: "Resolved",
      rejected: "Rejected",
    },
    indicators: {
      CONTRACT_SUM_INCREASE: "Contract sum increase",
      CONTRACT_FRAGMENTATION: "Contract fragmentation",
      SUPER_DUMPING: "Super dumping contracts",
      MINIMAL_DUMPING: "Minimal dumping contracts",
      ACCELERATED_PAYMENTS: "Accelerated payment approval",
      ANOMALOUS_PRICES: "Anomalous prices",
      PARTNERSHIP_INTENSITY: "Partnership intensity analysis",
      JOINT_BIDDERS: "Frequent joint tender participation",
    },
  },
  kk: {
    title: "Аналитика",
    description:
      "Мемлекеттік сатып алу және сыбайлас жемқорлық тәуекелдерінің статистикасы",
    pageTabs: {
      overview: "Шолу",
      competition: "Бәсеке",
      risk: "Тәуекел индикаторлары",
      regions: "Өңірлер",
      methods: "Сатып алу тәсілдері",
      networks: "Байланыстар",
    },
    showCurrentYear: (year: number) => `${year} жылды көрсету`,
    all: "Барлығы",
    clear: "Тазарту",
    contracts: "Шарттар",
    contractsTotal: "Шарттардың жалпы саны",
    customers: "Тапсырыс берушілер",
    suppliers: "Жеткізушілер",
    risk60: "Тәуекел 60+",
    open: "Ашу",
    openList: "Тізімге",
    openGroups: "Топтарды ашу",
    goToIndicator: "Индикаторға",
    marketByYearTitle: "Жылдар бойынша нарық динамикасы",
    marketByYearDescription:
      "Шарттар, тапсырыс берушілер және жеткізушілер саны",
    cumulativeMarketTitle: "Нарықтың жинақталған өсімі",
    cumulativeMarketDescription: "Жылдар бойынша жиынтық динамика",
    checkContractsTitle: "Шарттарды тексеру",
    checkContractsFallback:
      "Тәуекел бағасы бойынша сұрыпталған шарттар тізімін ашу",
    contractsInSample: (year: number, count: string) =>
      `${year}: таңдамада ${count} шарт`,
    highRisksFirst: "Әдепкі бойынша жоғары тәуекелдер бірінші көрсетіледі",
    yearToYear: (value: string) => `Жылдық өзгеріс: ${value}`,
    inspectCompanyTitle: "Компанияны талдау",
    inspectCompanyDescription:
      "Компания карточкасына, индикаторларына және байланыстарына өту",
    inspectCompanyMeta: "Графтан немесе кестеден БСН таңдағаннан кейін ыңғайлы",
    companySearch: "Компанияларды іздеу",
    signalsTitle: "Өңделетін сигналдар",
    signalsDescription: "Тәуекел бағасы жоғары шарттарды ашу",
    signalsMeta:
      "Сүзгіні өңір, БСН және сатып алу тәсілі бойынша нақтылауға болады",
    competitionSection: "Тендердегі бәсеке",
    avgParticipantsTitle: "Жылдар бойынша қатысушылардың орташа саны",
    avgParticipantsDescription:
      "Барлық тендерлер мен тікелей сатып алуларсыз тендерлерді салыстыру",
    participantDistributionTitle: "Қатысушылар саны бойынша үлестіру",
    allTenders: "Барлық тендерлер",
    competitiveDistributionTitle: "Үлестіру (тікелей сатып алуларсыз)",
    competitiveTenders: "Бәсекелі рәсімдері бар тендерлер",
    withoutDirectProcurement: "Тікелей сатып алуларсыз",
    participantShort: "қатысушы",
    cumulativeSuffix: "жинақталған",
    distribution: "Үлестіру",
    indicatorTrendsSection: "Индикатор трендтері",
    indicatorsByYearTitle: "Жылдар бойынша индикаторлар саны",
    indicatorsByYearDescription:
      "Анықталған тәуекел индикаторларының динамикасы",
    normalizedValues: "Нормаланған мәндер",
    logScale: "Лог. шкала",
    normalized: "Нормаланған",
    topYearIndicatorTitle: "Жылдағы ең айқын индикатор",
    noIndicatorData: "Таңдалған индикаторлар жиыны бойынша дерек жоқ",
    suspiciousContractsTitle: "Күмәнді шарттар",
    suspiciousContractsDescription:
      "Индикатор динамикасын шарттар тізімімен салыстыру",
    suspiciousContractsMeta:
      "Тізім ең тәуекелі жоғары жазбалардан бастап ашылады",
    regionalAnalysisSection: "Өңірлік талдау",
    indicatorsByRegionTitle: "Өңірлер бойынша индикаторлар",
    normalizedRegionDescription:
      "Өңірлерді салыстыруға арналған нормаланған үлестіру",
    totalRegionDescription: "Әр өңірдегі индикаторлардың жалпы саны",
    regionalTrendsTitle: "Өңір бойынша трендтер",
    normalizedRegionalTrendsDescription:
      "Индикаторлардың нормаланған динамикасы",
    regionalTrendsDescription: "Таңдалған өңірдегі индикаторлар динамикасы",
    selectRegion: "Өңірді таңдау",
    selectRegionPrompt: "Трендтерді көрсету үшін өңірді таңдаңыз",
    unspecifiedRegion: "Сұрыпталмаған",
    regionFallback: (id: number) => `Өңір ${id}`,
    topRegionTitle: "Сигналдар ең көп өңір",
    noRegionData: "Таңдалған өңірлік индикаторлар жиыны бойынша дерек жоқ",
    openRegionContractsMeta: "Өңір сүзгісімен шарттарды ашу",
    regionContracts: "Өңір шарттары",
    activeIndicator: (region: string) => `Белсенді индикатор: ${region}`,
    activeRegionIndicator: "Өңірдің белсенді индикаторы",
    selectRegionForTrend: "Тренд әрекетін көру үшін өңірді таңдаңыз",
    tradeMethodsSection: "Сатып алу тәсілдері",
    chooseMethods: "Тәсілдерді таңдаңыз",
    partnershipsByMethodTitle: "Сатып алу тәсілдері бойынша серіктестіктер",
    partnershipsByMethodDescription:
      "Жылдар мен тәсілдер бойынша серіктестіктер үлестіруі",
    methodShareTitle: "Сатып алу тәсілдерінің үлесі",
    methodShareDescription: "Жылдар бойынша пайыздық арақатынас",
    topTradeMethodTitle: "Ең көп сигнал берген сатып алу тәсілі",
    noTradeMethodSelected: "Кемінде бір сатып алу тәсілін таңдаңыз",
    tradeMethodPeak: (year: number) => `Шегі: ${year} жыл`,
    tradeMethodFilterMeta: "Жоғарыдағы сүзгі осы әрекетті басқарады",
    tradeMethodFallback: (index: number) => `${index + 1}-тәсіл`,
    jointBiddersTitle: "Бірлескен қатысушылар",
    jointBiddersDescription:
      "Жиі бірге қатысатын жұптар мен топтар тізіміне өту",
    jointBiddersMeta:
      "Графикпен салыстыру үшін индикатордағы жыл сүзгісін қолданыңыз",
    indicatorStatusesSection: "Индикатор мәртебелері",
    statusDistributionTitle: "Мәртебелер бойынша үлестіру",
    statusDistributionDescription: "Индикаторларды өңдеудің ағымдағы күйі",
    processingQueueTitle: "Өңдеу кезегі",
    processingQueueDescription: (label: string, count: string) =>
      `${label}: ${count} қарауда немесе жұмыста`,
    noActiveQueue: "Кезекте белсенді индикаторлар жоқ",
    statusFilterMeta: "Тиісті тізімді мәртебе сүзгісімен ашу",
    highRiskCobiddersSection: "Тәуекелі жоғары бірлескен қатысушылар",
    groupsByYearTitle: "Жылдар бойынша топтар",
    groupsByYearDescription: "Бірлескен қатысушылар топтарының саны",
    groupDetailsTitle: "Топтар детализациясы",
    groupDetailsDescription:
      "Жылдық графиктен бірлескен қатысушылар индикаторының жолдарына өту",
    yearMeta: (year: number) => `Жыл: ${year}`,
    yearManualMeta: "Жыл тізімде қолмен таңдалады",
    indicatorStatDescription: (label: string, count: string, year: number) =>
      `${label}: ${year} жылы ${count} сигнал`,
    indicatorActionMeta: "Индикатор тізімін жыл сүзгісімен ашу",
    indicatorLoadingMeta: "Деректер график жүктелгеннен кейін пайда болады",
    signalCount: (count: string) => `${count} сигнал`,
    indicatorCount: (count: string) => `${count} индикатор`,
    moreItems: (count: number) => `Тағы ${count}`,
    tabs: {
      all: "Барлығы",
      main: "Сандық",
      partnership: "Серіктестік",
    },
    statuses: {
      pending: "Қарауда",
      inProgress: "Жұмыста",
      resolved: "Шешілді",
      rejected: "Қабылданбады",
    },
    indicators: {
      CONTRACT_SUM_INCREASE: "Шарт сомасының өсуі",
      CONTRACT_FRAGMENTATION: "Шартты бөлшектеу",
      SUPER_DUMPING: "Өте төмен бағалы шарттар",
      MINIMAL_DUMPING: "Минималды демпингі бар шарттар",
      ACCELERATED_PAYMENTS: "Төлемді жедел келісу",
      ANOMALOUS_PRICES: "Аномалды бағалар",
      PARTNERSHIP_INTENSITY: "Серіктестік қарқындылығын талдау",
      JOINT_BIDDERS: "Тендерлерге жиі бірге қатысу",
    },
  },
} as const satisfies Record<Locale, VisualizationCopy>;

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
  competitionSection: string;
  avgParticipantsTitle: string;
  avgParticipantsDescription: string;
  participantDistributionTitle: string;
  allTenders: string;
  competitiveDistributionTitle: string;
  competitiveTenders: string;
  withoutDirectProcurement: string;
  participantShort: string;
  cumulativeSuffix: string;
  distribution: string;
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
  indicatorStatusesSection: string;
  statusDistributionTitle: string;
  statusDistributionDescription: string;
  processingQueueTitle: string;
  processingQueueDescription: (label: string, count: string) => string;
  noActiveQueue: string;
  statusFilterMeta: string;
  highRiskCobiddersSection: string;
  groupsByYearTitle: string;
  groupsByYearDescription: string;
  groupDetailsTitle: string;
  groupDetailsDescription: string;
  yearMeta: (year: number) => string;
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
  statuses: {
    pending: string;
    inProgress: string;
    resolved: string;
    rejected: string;
  };
  indicators: Record<IndicatorKey, string>;
};

const AXIS_COLOR = "#9ca3af";
const SPLIT_LINE_COLOR = "rgba(255,255,255,0.12)";
const TOOLTIP_BG = "rgba(17,24,39,0.96)";
const TOOLTIP_BORDER = "rgba(255,255,255,0.08)";

function VisualizationPage() {
  const locale = getLocale();
  const regionLabels = useRegionLabels();
  const copy = copyByLocale[locale];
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
  const { data: competitionAll, isLoading: competitionAllLoading } =
    useTenderCompetition(false);
  const {
    data: competitionCompetitive,
    isLoading: competitionCompetitiveLoading,
  } = useTenderCompetition(true);
  const { data: tenderDistAll, isLoading: tenderDistAllLoading } =
    useTenderDistribution(false);
  const {
    data: tenderDistCompetitive,
    isLoading: tenderDistCompetitiveLoading,
  } = useTenderDistribution(true);
  const { data: byRegion, isLoading: regionLoading } = useIndicatorsByRegion();
  const { data: byYear, isLoading: yearLoading } = useIndicatorsByYear();
  const { data: tradeMethod, isLoading: tradeLoading } =
    useProcurementByTradeMethod();
  const numericRegionId = selectedRegionId
    ? Number(selectedRegionId)
    : undefined;
  const { data: regionalTrends, isLoading: regionalTrendsLoading } =
    useRegionalTrends(numericRegionId);
  const { data: statusDist, isLoading: statusLoading } =
    useIndicatorStatusDistribution();
  const { data: cobidders, isLoading: cobiddersLoading } =
    useHighRiskCobidders();

  useEffect(() => {
    if (byRegion?.regions.length && !selectedRegionId) {
      setSelectedRegionId(String(byRegion.regions[0]?.regionId));
    }
  }, [byRegion, selectedRegionId]);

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
  const statusAction = getStatusAction(statusDist?.byIndicators ?? [], copy);
  const cobiddersActionYear = getLatestCobiddersYear(
    cobidders?.years ?? [],
    showCurrentYear,
    currentYear,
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

        <TabsContent value="competition" className="mt-4 space-y-4">
          <SectionTitle icon={Users} title={copy.competitionSection} />
          <ChartCard
            title={copy.avgParticipantsTitle}
            description={copy.avgParticipantsDescription}
            option={buildCompetitionTrendChart(
              competitionAll?.years ?? [],
              competitionCompetitive?.years ?? [],
              showCurrentYear,
              currentYear,
              copy,
            )}
            height="420px"
            loading={competitionAllLoading || competitionCompetitiveLoading}
          />
          <div className="grid gap-6 lg:grid-cols-2">
            <ChartCard
              title={copy.participantDistributionTitle}
              description={copy.allTenders}
              option={buildTenderDistributionPieChart(
                tenderDistAll?.buckets ?? [],
                copy,
              )}
              height="420px"
              loading={tenderDistAllLoading}
            />
            <ChartCard
              title={copy.competitiveDistributionTitle}
              description={copy.competitiveTenders}
              option={buildTenderDistributionBarChart(
                tenderDistCompetitive?.buckets ?? [],
                copy,
              )}
              height="420px"
              loading={tenderDistCompetitiveLoading}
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
                  <Link
                    to="/indicators/joint-bidders"
                    search={
                      cobiddersActionYear ? { year: cobiddersActionYear } : {}
                    }
                  >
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
            <h3 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
              {copy.indicatorStatusesSection}
            </h3>
            <ChartCard
              title={copy.statusDistributionTitle}
              description={copy.statusDistributionDescription}
              option={buildStatusDistChart(
                statusDist?.byIndicators ?? [],
                copy,
              )}
              height="360px"
              loading={statusLoading}
            />
            <ActionSummaryCard
              icon={AlertTriangle}
              title={copy.processingQueueTitle}
              description={
                statusAction
                  ? copy.processingQueueDescription(
                      statusAction.label,
                      formatNumber(statusAction.pending),
                    )
                  : copy.noActiveQueue
              }
              meta={copy.statusFilterMeta}
              action={
                statusAction ? (
                  <Button asChild size="sm" variant="outline">
                    <Link
                      to={statusAction.route}
                      search={{ status: statusAction.status }}
                    >
                      {copy.openList}
                      <ArrowRight data-icon="inline-end" />
                    </Link>
                  </Button>
                ) : null
              }
            />
          </div>

          <div className="space-y-4">
            <h3 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
              {copy.highRiskCobiddersSection}
            </h3>
            <ChartCard
              title={copy.groupsByYearTitle}
              description={copy.groupsByYearDescription}
              option={buildCobiddersChart(
                cobidders?.years ?? [],
                showCurrentYear,
                currentYear,
              )}
              height="320px"
              loading={cobiddersLoading}
            />
            <ActionSummaryCard
              icon={Users}
              title={copy.groupDetailsTitle}
              description={copy.groupDetailsDescription}
              meta={
                cobiddersActionYear
                  ? copy.yearMeta(cobiddersActionYear)
                  : copy.yearManualMeta
              }
              action={
                <Button asChild size="sm" variant="outline">
                  <Link
                    to="/indicators/joint-bidders"
                    search={
                      cobiddersActionYear ? { year: cobiddersActionYear } : {}
                    }
                  >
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

function buildCompetitionTrendChart(
  allYears: { year: number; avgParticipants: number }[],
  competitiveYears: { year: number; avgParticipants: number }[],
  showCurrentYear: boolean,
  currentYear: number,
  copy: VisualizationCopy,
): echarts.EChartsOption {
  const allSeries = filterYearSeries(allYears, showCurrentYear, currentYear);
  const competitiveSeries = filterYearSeries(
    competitiveYears,
    showCurrentYear,
    currentYear,
  );

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
    },
    legend: {
      ...getChartBaseOption().legend,
      data: [copy.allTenders, copy.withoutDirectProcurement],
      bottom: 0,
    },
    grid: { ...getChartBaseOption().grid, top: 24, bottom: "14%" },
    xAxis: categoryAxis(
      allSeries.map((item) => item.year),
      {
        boundaryGap: false,
      },
    ),
    yAxis: valueAxis(),
    series: [
      {
        name: copy.allTenders,
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 9,
        lineStyle: { width: 3, color: SEMANTIC_COLORS.allTenders },
        itemStyle: { color: SEMANTIC_COLORS.allTenders },
        data: allSeries.map((item) => Number(item.avgParticipants.toFixed(2))),
      },
      {
        name: copy.withoutDirectProcurement,
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 9,
        lineStyle: { width: 3, color: SEMANTIC_COLORS.competitiveTenders },
        itemStyle: { color: SEMANTIC_COLORS.competitiveTenders },
        data: competitiveSeries.map((item) =>
          Number(item.avgParticipants.toFixed(2)),
        ),
      },
    ],
  };
}

function buildTenderDistributionPieChart(
  buckets: ParticipantCountBucket[],
  copy: VisualizationCopy,
): echarts.EChartsOption {
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "item",
      formatter: "{b}: {c} ({d}%)",
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
      type: "scroll",
    },
    series: [
      {
        name: copy.distribution,
        type: "pie",
        radius: ["40%", "68%"],
        center: ["50%", "45%"],
        avoidLabelOverlap: false,
        label: { show: false },
        labelLine: { show: false },
        itemStyle: {
          borderRadius: 4,
          borderColor: "#fff",
          borderWidth: 2,
        },
        data: buckets.map((bucket, index) => ({
          name: `${bucket.label || bucket.participantCount} ${copy.participantShort}`,
          value: Number(bucket.tenderCount),
          itemStyle: {
            color: CATEGORICAL_COLORS[index % CATEGORICAL_COLORS.length],
          },
        })),
      },
    ],
  };
}

function buildTenderDistributionBarChart(
  buckets: ParticipantCountBucket[],
  copy: VisualizationCopy,
): echarts.EChartsOption {
  const labels = buckets.map(
    (bucket) =>
      `${bucket.label || bucket.participantCount} ${copy.participantShort}`,
  );
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    grid: { ...getChartBaseOption().grid, bottom: "8%" },
    xAxis: categoryAxis(labels, {
      axisLabel: { color: AXIS_COLOR, interval: 1 },
    }),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: [
      {
        type: "bar",
        barMaxWidth: 56,
        data: buckets.map((bucket, index) => ({
          value: Number(bucket.tenderCount),
          itemStyle: {
            color: CATEGORICAL_COLORS[index % CATEGORICAL_COLORS.length],
          },
        })),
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

function buildStatusDistChart(
  indicators: IndicatorStatusCounts[],
  copy: VisualizationCopy,
): echarts.EChartsOption {
  const statusTotals = indicators.reduce(
    (acc, indicator) => {
      acc[0].value += Number(indicator.pending ?? 0);
      acc[1].value += Number(indicator.inProgress ?? 0);
      acc[2].value += Number(indicator.resolved ?? 0);
      acc[3].value += Number(indicator.rejected ?? 0);
      return acc;
    },
    [
      {
        name: copy.statuses.pending,
        value: 0,
        itemStyle: { color: CHART_COLORS.amber },
      },
      {
        name: copy.statuses.inProgress,
        value: 0,
        itemStyle: { color: CHART_COLORS.blue },
      },
      {
        name: copy.statuses.resolved,
        value: 0,
        itemStyle: { color: CHART_COLORS.green },
      },
      {
        name: copy.statuses.rejected,
        value: 0,
        itemStyle: { color: CHART_COLORS.red },
      },
    ],
  );

  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "item",
      formatter: "{b}: {c} ({d}%)",
    },
    legend: {
      ...getChartBaseOption().legend,
      bottom: 0,
    },
    series: [
      {
        type: "pie",
        radius: ["35%", "65%"],
        center: ["50%", "42%"],
        label: { show: false },
        data: statusTotals,
      },
    ],
  };
}

function buildCobiddersChart(
  years: HighRiskYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
): echarts.EChartsOption {
  const filtered = filterYearSeries(years, showCurrentYear, currentYear).sort(
    (a, b) => a.year - b.year,
  );
  return {
    ...getChartBaseOption(),
    tooltip: {
      ...getChartBaseOption().tooltip,
      trigger: "axis",
      axisPointer: { type: "shadow" },
    },
    xAxis: categoryAxis(filtered.map((item) => item.year)),
    yAxis: valueAxis({
      axisLabel: { color: AXIS_COLOR, formatter: formatCompactAxis },
    }),
    series: [
      {
        type: "bar",
        barMaxWidth: 56,
        itemStyle: { color: CHART_COLORS.gray },
        data: filtered.map((item) => Number(item.pairCount)),
      },
    ],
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

function getStatusAction(
  indicators: IndicatorStatusCounts[],
  copy: VisualizationCopy,
) {
  return indicators
    .map((indicator) => {
      const inProgress = Number(indicator.inProgress ?? 0);
      const pending = Number(indicator.pending ?? 0);
      return {
        label: getIndicatorLabel(indicator.indicator, indicator.label, copy),
        route: INDICATOR_ROUTES[indicator.indicator],
        pending: pending + inProgress,
        status:
          inProgress >= pending
            ? IndicatorStatus.IN_PROGRESS
            : IndicatorStatus.IN_REVIEW,
      };
    })
    .filter((indicator) => indicator.route && indicator.pending > 0)
    .sort((left, right) => right.pending - left.pending)[0];
}

function getLatestCobiddersYear(
  years: HighRiskYearStats[],
  showCurrentYear: boolean,
  currentYear: number,
) {
  return filterYearSeries(years, showCurrentYear, currentYear)
    .filter((year) => Number(year.pairCount ?? 0) > 0)
    .sort((left, right) => right.year - left.year)[0]?.year;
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

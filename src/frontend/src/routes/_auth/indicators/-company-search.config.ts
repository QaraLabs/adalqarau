import type { IndicatorSummary } from "@proto/company_indicators/v1/company_indicators_pb";
import {
  AlertTriangle,
  ArrowDownUp,
  CalendarClock,
  CircleDollarSign,
  Copy,
  FileWarning,
  Ruler,
  ShieldAlert,
  Scissors,
  TrendingDown,
  UserCheck,
  Users,
} from "lucide-react";
import type { IndicatorSummaryStat } from "@/lib/api/company-indicators";
import { CompanyRole } from "@/lib/api/company-indicators";
import { SortIndicator } from "@/lib/api/proto";
import type { useIndicatorLabels } from "@/lib/bindings";
import type { Locale } from "@/lib/locale";

export const INDICATOR_CONFIG = [
  {
    key: "contractSumIncrease" as const,
    sortIndicator: SortIndicator.CONTRACT_SUM_INCREASE,
    labelKey: "contract_sum_increase" as const,
    icon: ArrowDownUp,
  },
  {
    key: "partnershipIntensity" as const,
    sortIndicator: SortIndicator.PARTNERSHIP_INTENSITY,
    labelKey: "partnership_intensity" as const,
    icon: Users,
  },
  {
    key: "acceleratedPayments" as const,
    sortIndicator: SortIndicator.ACCELERATED_PAYMENTS,
    labelKey: "accelerated_payments" as const,
    icon: AlertTriangle,
  },
  {
    key: "superDumping" as const,
    sortIndicator: SortIndicator.SUPER_DUMPING,
    labelKey: "super_dumping" as const,
    icon: TrendingDown,
  },
  {
    key: "minimalDumping" as const,
    sortIndicator: SortIndicator.MINIMAL_DUMPING,
    labelKey: "minimal_dumping" as const,
    icon: FileWarning,
  },
  {
    key: "jointBidders" as const,
    sortIndicator: SortIndicator.JOINT_BIDDERS,
    labelKey: "joint_bidders" as const,
    icon: UserCheck,
  },
  {
    key: "anomalousPrices" as const,
    sortIndicator: SortIndicator.ANOMALOUS_PRICES,
    labelKey: "anomalous_prices" as const,
    icon: CircleDollarSign,
  },
  {
    key: "contractFragmentation" as const,
    sortIndicator: SortIndicator.CONTRACT_FRAGMENTATION,
    labelKey: "contract_fragmentation" as const,
    icon: Scissors,
  },
  {
    key: "seasonalYearEndSpike" as const,
    sortIndicator: SortIndicator.SEASONAL_YEAR_END_SPIKE,
    labelKey: "seasonal_year_end_spike" as const,
    icon: CalendarClock,
    adminOnly: true,
  },
  {
    key: "duplicatePlanCosts" as const,
    sortIndicator: SortIndicator.DUPLICATE_PLAN_COSTS,
    labelKey: "duplicate_plan_costs" as const,
    icon: Copy,
    adminOnly: true,
  },
  {
    key: "unitQuantityAnomalies" as const,
    sortIndicator: SortIndicator.UNIT_QUANTITY_ANOMALIES,
    labelKey: "unit_quantity_anomalies" as const,
    icon: Ruler,
    adminOnly: true,
  },
  {
    key: "directAwardConcentration" as const,
    sortIndicator: SortIndicator.DIRECT_AWARD_CONCENTRATION,
    labelKey: "direct_award_concentration" as const,
    icon: ShieldAlert,
    adminOnly: true,
  },
  {
    key: "repeatedNeed" as const,
    sortIndicator: SortIndicator.REPEATED_NEED,
    labelKey: "repeated_need" as const,
    icon: ShieldAlert,
    adminOnly: true,
  },
  {
    key: "multiSupplierFragmentation" as const,
    sortIndicator: SortIndicator.MULTI_SUPPLIER_FRAGMENTATION,
    labelKey: "multi_supplier_fragmentation" as const,
    icon: ShieldAlert,
    adminOnly: true,
  },
  {
    key: "paymentWithoutAct" as const,
    sortIndicator: SortIndicator.PAYMENT_WITHOUT_ACT,
    labelKey: "payment_without_act" as const,
    icon: ShieldAlert,
    adminOnly: true,
  },
  {
    key: "sharedSupplierContacts" as const,
    sortIndicator: SortIndicator.SHARED_SUPPLIER_CONTACTS,
    labelKey: "shared_supplier_contacts" as const,
    icon: ShieldAlert,
    adminOnly: true,
  },
  {
    key: "anomalousPrepayment" as const,
    sortIndicator: SortIndicator.ANOMALOUS_PREPAYMENT,
    labelKey: "anomalous_prepayment" as const,
    icon: ShieldAlert,
    adminOnly: true,
  },
] as const;

export type IndicatorKey = (typeof INDICATOR_CONFIG)[number]["key"];
export type CompanySearchIndicatorConfig = (typeof INDICATOR_CONFIG)[number];

export function getCompanySearchIndicatorConfig(isAdmin: boolean) {
  return INDICATOR_CONFIG.filter(
    (config) => !("adminOnly" in config) || !config.adminOnly || isAdmin,
  );
}

export const COMPANY_SEARCH_COPY = {
  ru: {
    eyebrow: "Исследование компаний",
    title: "Поиск компаний",
    description:
      "Профиль компании, её риск-индикаторы, история появлений и связанные подозрительные договоры в одном рабочем экране.",
    topCompaniesTab: "Топ компаний",
    byCompanyTab: "По компании (БИН)",
    topCompaniesTitle: "Топ компаний по индикаторам",
    topCompaniesDescription:
      "Используйте поиск по БИН или наименованию, а затем сузьте выдачу по нужным индикаторам риска.",
    inResults: "В выдаче",
    active: "Активно",
    pages: "Страниц",
    indicatorFilter: "Фильтр по индикаторам",
    selectAll: "Выбрать все",
    clearAll: "Снять все",
    companySearchPlaceholder: "БИН или наименование компании...",
    sortPlaceholder: "Сортировка",
    sortByIndicators: "По числу индикаторов",
    sortByRisk: "По индексу риска",
    minTwoChars: "Введите минимум 2 символа",
    selectIndicator: "Выберите хотя бы один индикатор",
    minTwoCharsSearch: "Введите минимум 2 символа для поиска",
    companiesNotFound: "Компании не найдены",
    company: "Компания",
    risk: "Риск",
    total: "Всего",
    actions: "Действия",
    indicatorDetails: "Подробнее об индикаторах",
    createDocxReport: "Сформировать DOCX-отчет",
    copyBin: "Скопировать БИН",
    previous: "Назад",
    next: "Вперед",
    roleCustomer: "Заказчик",
    roleSupplier: "Исполнитель",
    binLabel: "БИН",
    suspiciousContractsCount: "подозрительных договоров",
    highRisk: "высокого риска",
    mediumRisk: "среднего риска",
    lowRisk: "Низкий риск",
    totalRecords: "всего записей",
    creating: "Создание...",
    docxReport: "DOCX отчёт",
    riskTrendTitle: "Тренд индекса риска",
    riskTrendDescription:
      "Средний риск по подозрительным договорам компании за последние месяцы.",
    selectedYear: "за выбранный год",
    binPlaceholder: "Введите БИН (12 цифр)",
    binMustBe12: "БИН должен быть 12 цифр",
    yearPlaceholder: "Год",
    indicatorType: "Тип индикатора",
    role: "Роль",
    partner: "Партнер",
    year: "Год",
    details: "Детали",
    enterBinToLoad: "Введите БИН (12 цифр), чтобы загрузить данные",
    binMustBeExactly12: "БИН должен быть ровно 12 цифр",
    noData: "Нет данных",
    suspiciousContracts: "Подозрительные договоры",
    latestSuspiciousContracts:
      "Показаны последние 20 записей для выбранного БИН.",
    contract: "Договор",
    score: "Балл",
    sum: "Сумма",
    updated: "Обновлено",
    customerAndSupplier: "Заказчик и поставщик",
    contracts: (count: number) => `${count} договоров`,
    days: (count: number) => `${count} дней`,
    months: "мес.",
    amountIncrease: "Увеличение суммы:",
    contractCount: "Кол-во договоров:",
    contractNumber: "№ договора:",
    acceleration: "Ускорение:",
    price: "Цена:",
    enstruDeviation: "Откл. ENS-TRU:",
    goszakupDeviation: "Откл. ГосЗакуп:",
    period: "Период:",
  },
  en: {
    eyebrow: "Company research",
    title: "Company search",
    description:
      "Company profile, risk indicators, appearance history, and related suspicious contracts in one work screen.",
    topCompaniesTab: "Top companies",
    byCompanyTab: "By company (BIN)",
    topCompaniesTitle: "Top companies by indicators",
    topCompaniesDescription:
      "Search by BIN or company name, then narrow results by the required risk indicators.",
    inResults: "In results",
    active: "Active",
    pages: "Pages",
    indicatorFilter: "Indicator filter",
    selectAll: "Select all",
    clearAll: "Clear all",
    companySearchPlaceholder: "BIN or company name...",
    sortPlaceholder: "Sorting",
    sortByIndicators: "By indicator count",
    sortByRisk: "By risk index",
    minTwoChars: "Enter at least 2 characters",
    selectIndicator: "Select at least one indicator",
    minTwoCharsSearch: "Enter at least 2 characters to search",
    companiesNotFound: "No companies found",
    company: "Company",
    risk: "Risk",
    total: "Total",
    actions: "Actions",
    indicatorDetails: "Indicator details",
    createDocxReport: "Create DOCX report",
    copyBin: "Copy BIN",
    previous: "Back",
    next: "Next",
    roleCustomer: "Customer",
    roleSupplier: "Supplier",
    binLabel: "BIN",
    suspiciousContractsCount: "suspicious contracts",
    highRisk: "high risk",
    mediumRisk: "medium risk",
    lowRisk: "Low risk",
    totalRecords: "total records",
    creating: "Creating...",
    docxReport: "DOCX report",
    riskTrendTitle: "Risk index trend",
    riskTrendDescription:
      "Average risk for the company's suspicious contracts over recent months.",
    selectedYear: "for selected year",
    binPlaceholder: "Enter BIN (12 digits)",
    binMustBe12: "BIN must contain 12 digits",
    yearPlaceholder: "Year",
    indicatorType: "Indicator type",
    role: "Role",
    partner: "Partner",
    year: "Year",
    details: "Details",
    enterBinToLoad: "Enter BIN (12 digits) to load data",
    binMustBeExactly12: "BIN must contain exactly 12 digits",
    noData: "No data",
    suspiciousContracts: "Suspicious contracts",
    latestSuspiciousContracts:
      "Showing the latest 20 records for the selected BIN.",
    contract: "Contract",
    score: "Score",
    sum: "Amount",
    updated: "Updated",
    customerAndSupplier: "Customer and supplier",
    contracts: (count: number) => `${count} contracts`,
    days: (count: number) => `${count} days`,
    months: "mo.",
    amountIncrease: "Amount increase:",
    contractCount: "Contract count:",
    contractNumber: "Contract No.:",
    acceleration: "Acceleration:",
    price: "Price:",
    enstruDeviation: "ENS-TRU dev.:",
    goszakupDeviation: "GosZakup dev.:",
    period: "Period:",
  },
  kk: {
    eyebrow: "Компанияларды зерттеу",
    title: "Компанияларды іздеу",
    description:
      "Компания профилі, тәуекел индикаторлары, көріну тарихы және байланысты күмәнді шарттар бір жұмыс экранында.",
    topCompaniesTab: "Үздік компаниялар",
    byCompanyTab: "Компания бойынша (БСН)",
    topCompaniesTitle: "Индикаторлар бойынша үздік компаниялар",
    topCompaniesDescription:
      "БСН немесе атауы бойынша іздеп, нәтижені қажетті тәуекел индикаторлары бойынша тарылтыңыз.",
    inResults: "Нәтижеде",
    active: "Белсенді",
    pages: "Беттер",
    indicatorFilter: "Индикаторлар сүзгісі",
    selectAll: "Барлығын таңдау",
    clearAll: "Барлығын алып тастау",
    companySearchPlaceholder: "БСН немесе компания атауы...",
    sortPlaceholder: "Сұрыптау",
    sortByIndicators: "Индикатор саны бойынша",
    sortByRisk: "Тәуекел индексі бойынша",
    minTwoChars: "Кемінде 2 таңба енгізіңіз",
    selectIndicator: "Кемінде бір индикатор таңдаңыз",
    minTwoCharsSearch: "Іздеу үшін кемінде 2 таңба енгізіңіз",
    companiesNotFound: "Компаниялар табылмады",
    company: "Компания",
    risk: "Тәуекел",
    total: "Барлығы",
    actions: "Әрекеттер",
    indicatorDetails: "Индикаторлар туралы толығырақ",
    createDocxReport: "DOCX есебін жасау",
    copyBin: "БСН көшіру",
    previous: "Артқа",
    next: "Алға",
    roleCustomer: "Тапсырыс беруші",
    roleSupplier: "Жеткізуші",
    binLabel: "БСН",
    suspiciousContractsCount: "күмәнді шарт",
    highRisk: "жоғары тәуекел",
    mediumRisk: "орташа тәуекел",
    lowRisk: "Төмен тәуекел",
    totalRecords: "жалпы жазба",
    creating: "Жасалуда...",
    docxReport: "DOCX есебі",
    riskTrendTitle: "Тәуекел индексінің тренді",
    riskTrendDescription:
      "Соңғы айлардағы компанияның күмәнді шарттары бойынша орташа тәуекел.",
    selectedYear: "таңдалған жылға",
    binPlaceholder: "БСН енгізіңіз (12 цифр)",
    binMustBe12: "БСН 12 цифрдан тұруы керек",
    yearPlaceholder: "Жыл",
    indicatorType: "Индикатор түрі",
    role: "Рөл",
    partner: "Серіктес",
    year: "Жыл",
    details: "Детальдар",
    enterBinToLoad: "Деректерді жүктеу үшін БСН енгізіңіз (12 цифр)",
    binMustBeExactly12: "БСН дәл 12 цифрдан тұруы керек",
    noData: "Деректер жоқ",
    suspiciousContracts: "Күмәнді шарттар",
    latestSuspiciousContracts: "Таңдалған БСН үшін соңғы 20 жазба көрсетілді.",
    contract: "Шарт",
    score: "Балл",
    sum: "Сома",
    updated: "Жаңартылды",
    customerAndSupplier: "Тапсырыс беруші және жеткізуші",
    contracts: (count: number) => `${count} шарт`,
    days: (count: number) => `${count} күн`,
    months: "ай",
    amountIncrease: "Сома өсімі:",
    contractCount: "Шарт саны:",
    contractNumber: "Шарт №:",
    acceleration: "Жеделдету:",
    price: "Баға:",
    enstruDeviation: "ENS-TRU ауытқуы:",
    goszakupDeviation: "ГосЗакуп ауытқуы:",
    period: "Кезең:",
  },
} as const;

export const ROLE_LABEL: Record<Locale, Record<number, string>> = {
  ru: {
    [CompanyRole.CUSTOMER]: COMPANY_SEARCH_COPY.ru.roleCustomer,
    [CompanyRole.SUPPLIER]: COMPANY_SEARCH_COPY.ru.roleSupplier,
    [CompanyRole.UNSPECIFIED]: "-",
  },
  en: {
    [CompanyRole.CUSTOMER]: COMPANY_SEARCH_COPY.en.roleCustomer,
    [CompanyRole.SUPPLIER]: COMPANY_SEARCH_COPY.en.roleSupplier,
    [CompanyRole.UNSPECIFIED]: "-",
  },
  kk: {
    [CompanyRole.CUSTOMER]: COMPANY_SEARCH_COPY.kk.roleCustomer,
    [CompanyRole.SUPPLIER]: COMPANY_SEARCH_COPY.kk.roleSupplier,
    [CompanyRole.UNSPECIFIED]: "-",
  },
};

export const CARD_KEY_TO_SORT_INDICATOR: Record<string, number> = {
  contract_diff: SortIndicator.CONTRACT_SUM_INCREASE,
  problematic: SortIndicator.ACCELERATED_PAYMENTS,
  customer_supplier: SortIndicator.PARTNERSHIP_INTENSITY,
  dumping: SortIndicator.SUPER_DUMPING,
  minimal_dumping: SortIndicator.MINIMAL_DUMPING,
  frequent_cobidders: SortIndicator.JOINT_BIDDERS,
  anomalous_prices: SortIndicator.ANOMALOUS_PRICES,
  contract_fragmentation: SortIndicator.CONTRACT_FRAGMENTATION,
  seasonal_year_end_spike: SortIndicator.SEASONAL_YEAR_END_SPIKE,
  duplicate_plan_costs: SortIndicator.DUPLICATE_PLAN_COSTS,
  unit_quantity_anomalies: SortIndicator.UNIT_QUANTITY_ANOMALIES,
};

export type SummaryCard = {
  key: string;
  label: string;
  count: number;
  breakdown: IndicatorSummaryStat["breakdown"];
  icon: typeof ArrowDownUp;
};

type CompanySummaryCardConfig = {
  key: string;
  indicator: SortIndicator;
  labelKey: keyof ReturnType<typeof useIndicatorLabels>;
  fallbackKey?: keyof IndicatorSummary;
  icon: SummaryCard["icon"];
};

export const COMPANY_SUMMARY_CARD_CONFIG: readonly CompanySummaryCardConfig[] =
  [
    {
      key: "contract_diff",
      indicator: SortIndicator.CONTRACT_SUM_INCREASE,
      labelKey: "contract_sum_increase",
      fallbackKey: "contractDiffCount",
      icon: ArrowDownUp,
    },
    {
      key: "problematic",
      indicator: SortIndicator.ACCELERATED_PAYMENTS,
      labelKey: "accelerated_payments",
      fallbackKey: "problematicContractsCount",
      icon: AlertTriangle,
    },
    {
      key: "customer_supplier",
      indicator: SortIndicator.PARTNERSHIP_INTENSITY,
      labelKey: "partnership_intensity",
      fallbackKey: "customerSupplierPairCount",
      icon: Users,
    },
    {
      key: "dumping",
      indicator: SortIndicator.SUPER_DUMPING,
      labelKey: "super_dumping",
      fallbackKey: "dumpingContractsCount",
      icon: TrendingDown,
    },
    {
      key: "minimal_dumping",
      indicator: SortIndicator.MINIMAL_DUMPING,
      labelKey: "minimal_dumping",
      fallbackKey: "minimalDumpingContractsCount",
      icon: FileWarning,
    },
    {
      key: "frequent_cobidders",
      indicator: SortIndicator.JOINT_BIDDERS,
      labelKey: "joint_bidders",
      fallbackKey: "frequentCobiddersCount",
      icon: UserCheck,
    },
    {
      key: "anomalous_prices",
      indicator: SortIndicator.ANOMALOUS_PRICES,
      labelKey: "anomalous_prices",
      fallbackKey: "anomalousPricesCount",
      icon: CircleDollarSign,
    },
    {
      key: "contract_fragmentation",
      indicator: SortIndicator.CONTRACT_FRAGMENTATION,
      labelKey: "contract_fragmentation",
      fallbackKey: "contractFragmentationCount",
      icon: Scissors,
    },
    {
      key: "seasonal_year_end_spike",
      indicator: SortIndicator.SEASONAL_YEAR_END_SPIKE,
      labelKey: "seasonal_year_end_spike",
      icon: CalendarClock,
    },
    {
      key: "duplicate_plan_costs",
      indicator: SortIndicator.DUPLICATE_PLAN_COSTS,
      labelKey: "duplicate_plan_costs",
      icon: Copy,
    },
    {
      key: "unit_quantity_anomalies",
      indicator: SortIndicator.UNIT_QUANTITY_ANOMALIES,
      labelKey: "unit_quantity_anomalies",
      icon: Ruler,
    },
  ];

type IndicatorRoutePath =
  | "/indicators/accelerated-payments"
  | "/indicators/anomalous-prices"
  | "/indicators/contract-fragmentation"
  | "/indicators/contract-sum-increase"
  | "/indicators/joint-bidders"
  | "/indicators/minimal-dumping"
  | "/indicators/partnership-intensity"
  | "/indicators/super-dumping"
  | "/indicators/seasonal-year-end-spike"
  | "/indicators/duplicate-plan-costs"
  | "/indicators/unit-quantity-anomalies";

export const INDICATOR_ROUTE_MAP: Record<
  number,
  { to: IndicatorRoutePath; supportsSearchLink: boolean }
> = {
  [SortIndicator.CONTRACT_SUM_INCREASE]: {
    to: "/indicators/contract-sum-increase",
    supportsSearchLink: true,
  },
  [SortIndicator.SUPER_DUMPING]: {
    to: "/indicators/super-dumping",
    supportsSearchLink: true,
  },
  [SortIndicator.MINIMAL_DUMPING]: {
    to: "/indicators/minimal-dumping",
    supportsSearchLink: true,
  },
  [SortIndicator.PARTNERSHIP_INTENSITY]: {
    to: "/indicators/partnership-intensity",
    supportsSearchLink: true,
  },
  [SortIndicator.ACCELERATED_PAYMENTS]: {
    to: "/indicators/accelerated-payments",
    supportsSearchLink: true,
  },
  [SortIndicator.JOINT_BIDDERS]: {
    to: "/indicators/joint-bidders",
    supportsSearchLink: true,
  },
  [SortIndicator.ANOMALOUS_PRICES]: {
    to: "/indicators/anomalous-prices",
    supportsSearchLink: true,
  },
  [SortIndicator.CONTRACT_FRAGMENTATION]: {
    to: "/indicators/contract-fragmentation",
    supportsSearchLink: true,
  },
  [SortIndicator.SEASONAL_YEAR_END_SPIKE]: {
    to: "/indicators/seasonal-year-end-spike",
    supportsSearchLink: true,
  },
  [SortIndicator.DUPLICATE_PLAN_COSTS]: {
    to: "/indicators/duplicate-plan-costs",
    supportsSearchLink: true,
  },
  [SortIndicator.UNIT_QUANTITY_ANOMALIES]: {
    to: "/indicators/unit-quantity-anomalies",
    supportsSearchLink: true,
  },
};

export const DEFAULT_COMPANY_YEAR = new Date().getFullYear() - 1;
export const YEARS = Array.from(
  { length: 8 },
  (_, i) => DEFAULT_COMPANY_YEAR - i,
);

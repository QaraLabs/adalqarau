import type { IndicatorCounts } from "@proto/company_indicators/v1/company_indicators_pb";
import { Indicator } from "@proto/unload_excel/v1/unload_excel_pb";
import {
  AlertTriangle,
  ArrowDownUp,
  CalendarClock,
  CircleDollarSign,
  Copy,
  FileWarning,
  Ruler,
  Scissors,
  ShieldAlert,
  TrendingDown,
  UserCheck,
  Users,
} from "lucide-react";
import { SortIndicator } from "@/lib/api/proto";
import { m } from "@/paraglide/messages.js";

type MessageFn = () => string;

export type IndicatorFamily =
  | "costPrices"
  | "planningFragmentation"
  | "relationshipsConcentration"
  | "paymentsExecution";

export type IndicatorAnalyticsKey =
  | "CONTRACT_SUM_INCREASE"
  | "SUPER_DUMPING"
  | "MINIMAL_DUMPING"
  | "ANOMALOUS_PRICES"
  | "UNIT_QUANTITY_ANOMALIES"
  | "CONTRACT_FRAGMENTATION"
  | "DUPLICATE_PLAN_COSTS"
  | "REPEATED_NEED"
  | "MULTI_SUPPLIER_FRAGMENTATION"
  | "PARTNERSHIP_INTENSITY"
  | "JOINT_BIDDERS"
  | "DIRECT_AWARD_CONCENTRATION"
  | "SHARED_SUPPLIER_CONTACTS"
  | "ACCELERATED_PAYMENTS"
  | "SEASONAL_YEAR_END_SPIKE"
  | "PAYMENT_WITHOUT_ACT"
  | "ANOMALOUS_PREPAYMENT";

export type IndicatorAccessKey = `SORT_INDICATOR_${IndicatorAnalyticsKey}`;

export type RoadmapIndicator =
  | "direct_award_concentration"
  | "repeated_need"
  | "multi_supplier_fragmentation"
  | "payment_without_act"
  | "shared_supplier_contacts"
  | "anomalous_prepayment";

export type IndicatorRoute =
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
  | "/indicators/roadmap-signals";

type CatalogItem = {
  key: string;
  analyticsKey: IndicatorAnalyticsKey;
  labelKey: string;
  message: MessageFn;
  notificationMessage: MessageFn;
  group: MessageFn;
  family: IndicatorFamily;
  route: IndicatorRoute;
  search?: { indicator: RoadmapIndicator };
  accessKey: IndicatorAccessKey;
  sortIndicator: SortIndicator;
  unloadIndicator: Indicator;
  companyCountKey: keyof IndicatorCounts;
  icon: typeof ShieldAlert;
  color: string;
  hiddenByDefaultInYearChart?: boolean;
};

export const PRODUCT_INDICATORS = [
  {
    key: "contract-sum-increase",
    analyticsKey: "CONTRACT_SUM_INCREASE",
    labelKey: "contract_sum_increase",
    message: m.indicator_contract_sum_increase,
    notificationMessage: m.notification_unload_contract_sum_increase,
    group: m.indicator_group_cost_prices,
    family: "costPrices",
    route: "/indicators/contract-sum-increase",
    accessKey: "SORT_INDICATOR_CONTRACT_SUM_INCREASE",
    sortIndicator: SortIndicator.CONTRACT_SUM_INCREASE,
    unloadIndicator: Indicator.CONTRACT_SUM_INCREASE,
    companyCountKey: "contractSumIncrease",
    icon: ArrowDownUp,
    color: "#3b82f6",
  },
  {
    key: "super-dumping",
    analyticsKey: "SUPER_DUMPING",
    labelKey: "super_dumping",
    message: m.indicator_super_dumping,
    notificationMessage: m.notification_unload_super_dumping,
    group: m.indicator_group_cost_prices,
    family: "costPrices",
    route: "/indicators/super-dumping",
    accessKey: "SORT_INDICATOR_SUPER_DUMPING",
    sortIndicator: SortIndicator.SUPER_DUMPING,
    unloadIndicator: Indicator.SUPER_DUMPING,
    companyCountKey: "superDumping",
    icon: TrendingDown,
    color: "#ef4444",
  },
  {
    key: "minimal-dumping",
    analyticsKey: "MINIMAL_DUMPING",
    labelKey: "minimal_dumping",
    message: m.indicator_minimal_dumping,
    notificationMessage: m.notification_unload_minimal_dumping,
    group: m.indicator_group_cost_prices,
    family: "costPrices",
    route: "/indicators/minimal-dumping",
    accessKey: "SORT_INDICATOR_MINIMAL_DUMPING",
    sortIndicator: SortIndicator.MINIMAL_DUMPING,
    unloadIndicator: Indicator.MINIMAL_DUMPING,
    companyCountKey: "minimalDumping",
    icon: FileWarning,
    color: "#f97316",
  },
  {
    key: "anomalous-prices",
    analyticsKey: "ANOMALOUS_PRICES",
    labelKey: "anomalous_prices",
    message: m.indicator_anomalous_prices,
    notificationMessage: m.notification_unload_anomalous_prices,
    group: m.indicator_group_cost_prices,
    family: "costPrices",
    route: "/indicators/anomalous-prices",
    accessKey: "SORT_INDICATOR_ANOMALOUS_PRICES",
    sortIndicator: SortIndicator.ANOMALOUS_PRICES,
    unloadIndicator: Indicator.ANOMALOUS_PRICES,
    companyCountKey: "anomalousPrices",
    icon: CircleDollarSign,
    color: "#ec4899",
    hiddenByDefaultInYearChart: true,
  },
  {
    key: "unit-quantity-anomalies",
    analyticsKey: "UNIT_QUANTITY_ANOMALIES",
    labelKey: "unit_quantity_anomalies",
    message: m.indicator_unit_quantity_anomalies,
    notificationMessage: m.indicator_unit_quantity_anomalies,
    group: m.indicator_group_cost_prices,
    family: "costPrices",
    route: "/indicators/unit-quantity-anomalies",
    accessKey: "SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES",
    sortIndicator: SortIndicator.UNIT_QUANTITY_ANOMALIES,
    unloadIndicator: Indicator.UNIT_QUANTITY_ANOMALIES,
    companyCountKey: "unitQuantityAnomalies",
    icon: Ruler,
    color: "#f59e0b",
  },
  {
    key: "contract-fragmentation",
    analyticsKey: "CONTRACT_FRAGMENTATION",
    labelKey: "contract_fragmentation",
    message: m.indicator_contract_fragmentation,
    notificationMessage: m.notification_unload_contract_fragmentation,
    group: m.indicator_group_planning_fragmentation,
    family: "planningFragmentation",
    route: "/indicators/contract-fragmentation",
    accessKey: "SORT_INDICATOR_CONTRACT_FRAGMENTATION",
    sortIndicator: SortIndicator.CONTRACT_FRAGMENTATION,
    unloadIndicator: Indicator.CONTRACT_FRAGMENTATION,
    companyCountKey: "contractFragmentation",
    icon: Scissors,
    color: "#84cc16",
  },
  {
    key: "duplicate-plan-costs",
    analyticsKey: "DUPLICATE_PLAN_COSTS",
    labelKey: "duplicate_plan_costs",
    message: m.indicator_duplicate_plan_costs,
    notificationMessage: m.indicator_duplicate_plan_costs,
    group: m.indicator_group_planning_fragmentation,
    family: "planningFragmentation",
    route: "/indicators/duplicate-plan-costs",
    accessKey: "SORT_INDICATOR_DUPLICATE_PLAN_COSTS",
    sortIndicator: SortIndicator.DUPLICATE_PLAN_COSTS,
    unloadIndicator: Indicator.DUPLICATE_PLAN_COSTS,
    companyCountKey: "duplicatePlanCosts",
    icon: Copy,
    color: "#6b7280",
  },
  {
    key: "repeated-need",
    analyticsKey: "REPEATED_NEED",
    labelKey: "repeated_need",
    message: m.suspicious_contracts_factor_repeated_need,
    notificationMessage: m.suspicious_contracts_factor_repeated_need,
    group: m.indicator_group_planning_fragmentation,
    family: "planningFragmentation",
    route: "/indicators/roadmap-signals",
    search: { indicator: "repeated_need" },
    accessKey: "SORT_INDICATOR_REPEATED_NEED",
    sortIndicator: SortIndicator.REPEATED_NEED,
    unloadIndicator: Indicator.REPEATED_NEED,
    companyCountKey: "repeatedNeed",
    icon: ShieldAlert,
    color: "#a21caf",
  },
  {
    key: "multi-supplier-fragmentation",
    analyticsKey: "MULTI_SUPPLIER_FRAGMENTATION",
    labelKey: "multi_supplier_fragmentation",
    message: m.suspicious_contracts_factor_multi_supplier_fragmentation,
    notificationMessage:
      m.suspicious_contracts_factor_multi_supplier_fragmentation,
    group: m.indicator_group_planning_fragmentation,
    family: "planningFragmentation",
    route: "/indicators/roadmap-signals",
    search: { indicator: "multi_supplier_fragmentation" },
    accessKey: "SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION",
    sortIndicator: SortIndicator.MULTI_SUPPLIER_FRAGMENTATION,
    unloadIndicator: Indicator.MULTI_SUPPLIER_FRAGMENTATION,
    companyCountKey: "multiSupplierFragmentation",
    icon: ShieldAlert,
    color: "#0369a1",
  },
  {
    key: "partnership-intensity",
    analyticsKey: "PARTNERSHIP_INTENSITY",
    labelKey: "partnership_intensity",
    message: m.indicator_partnership_intensity,
    notificationMessage: m.notification_unload_partnership_intensity,
    group: m.indicator_group_relationships_concentration,
    family: "relationshipsConcentration",
    route: "/indicators/partnership-intensity",
    accessKey: "SORT_INDICATOR_PARTNERSHIP_INTENSITY",
    sortIndicator: SortIndicator.PARTNERSHIP_INTENSITY,
    unloadIndicator: Indicator.PARTNERSHIP_INTENSITY,
    companyCountKey: "partnershipIntensity",
    icon: Users,
    color: "#10b981",
  },
  {
    key: "joint-bidders",
    analyticsKey: "JOINT_BIDDERS",
    labelKey: "joint_bidders",
    message: m.indicator_joint_bidders,
    notificationMessage: m.notification_unload_joint_bidders,
    group: m.indicator_group_relationships_concentration,
    family: "relationshipsConcentration",
    route: "/indicators/joint-bidders",
    accessKey: "SORT_INDICATOR_JOINT_BIDDERS",
    sortIndicator: SortIndicator.JOINT_BIDDERS,
    unloadIndicator: Indicator.JOINT_BIDDERS,
    companyCountKey: "jointBidders",
    icon: UserCheck,
    color: "#06b6d4",
  },
  {
    key: "direct-award-concentration",
    analyticsKey: "DIRECT_AWARD_CONCENTRATION",
    labelKey: "direct_award_concentration",
    message: m.suspicious_contracts_factor_direct_award_concentration,
    notificationMessage:
      m.suspicious_contracts_factor_direct_award_concentration,
    group: m.indicator_group_relationships_concentration,
    family: "relationshipsConcentration",
    route: "/indicators/roadmap-signals",
    search: { indicator: "direct_award_concentration" },
    accessKey: "SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION",
    sortIndicator: SortIndicator.DIRECT_AWARD_CONCENTRATION,
    unloadIndicator: Indicator.DIRECT_AWARD_CONCENTRATION,
    companyCountKey: "directAwardConcentration",
    icon: ShieldAlert,
    color: "#0f766e",
  },
  {
    key: "shared-supplier-contacts",
    analyticsKey: "SHARED_SUPPLIER_CONTACTS",
    labelKey: "shared_supplier_contacts",
    message: m.suspicious_contracts_factor_shared_supplier_contacts,
    notificationMessage: m.suspicious_contracts_factor_shared_supplier_contacts,
    group: m.indicator_group_relationships_concentration,
    family: "relationshipsConcentration",
    route: "/indicators/roadmap-signals",
    search: { indicator: "shared_supplier_contacts" },
    accessKey: "SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS",
    sortIndicator: SortIndicator.SHARED_SUPPLIER_CONTACTS,
    unloadIndicator: Indicator.SHARED_SUPPLIER_CONTACTS,
    companyCountKey: "sharedSupplierContacts",
    icon: ShieldAlert,
    color: "#4d7c0f",
  },
  {
    key: "accelerated-payments",
    analyticsKey: "ACCELERATED_PAYMENTS",
    labelKey: "accelerated_payments",
    message: m.indicator_accelerated_payments,
    notificationMessage: m.notification_unload_accelerated_payments,
    group: m.indicator_group_payments_execution,
    family: "paymentsExecution",
    route: "/indicators/accelerated-payments",
    accessKey: "SORT_INDICATOR_ACCELERATED_PAYMENTS",
    sortIndicator: SortIndicator.ACCELERATED_PAYMENTS,
    unloadIndicator: Indicator.ACCELERATED_PAYMENTS,
    companyCountKey: "acceleratedPayments",
    icon: AlertTriangle,
    color: "#8b5cf6",
  },
  {
    key: "seasonal-year-end-spike",
    analyticsKey: "SEASONAL_YEAR_END_SPIKE",
    labelKey: "seasonal_year_end_spike",
    message: m.indicator_seasonal_year_end_spike,
    notificationMessage: m.indicator_seasonal_year_end_spike,
    group: m.indicator_group_payments_execution,
    family: "paymentsExecution",
    route: "/indicators/seasonal-year-end-spike",
    accessKey: "SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE",
    sortIndicator: SortIndicator.SEASONAL_YEAR_END_SPIKE,
    unloadIndicator: Indicator.SEASONAL_YEAR_END_SPIKE,
    companyCountKey: "seasonalYearEndSpike",
    icon: CalendarClock,
    color: "#6366f1",
  },
  {
    key: "payment-without-act",
    analyticsKey: "PAYMENT_WITHOUT_ACT",
    labelKey: "payment_without_act",
    message: m.suspicious_contracts_factor_payment_without_act,
    notificationMessage: m.suspicious_contracts_factor_payment_without_act,
    group: m.indicator_group_payments_execution,
    family: "paymentsExecution",
    route: "/indicators/roadmap-signals",
    search: { indicator: "payment_without_act" },
    accessKey: "SORT_INDICATOR_PAYMENT_WITHOUT_ACT",
    sortIndicator: SortIndicator.PAYMENT_WITHOUT_ACT,
    unloadIndicator: Indicator.PAYMENT_WITHOUT_ACT,
    companyCountKey: "paymentWithoutAct",
    icon: ShieldAlert,
    color: "#be123c",
  },
  {
    key: "anomalous-prepayment",
    analyticsKey: "ANOMALOUS_PREPAYMENT",
    labelKey: "anomalous_prepayment",
    message: m.suspicious_contracts_factor_anomalous_prepayment,
    notificationMessage: m.suspicious_contracts_factor_anomalous_prepayment,
    group: m.indicator_group_payments_execution,
    family: "paymentsExecution",
    route: "/indicators/roadmap-signals",
    search: { indicator: "anomalous_prepayment" },
    accessKey: "SORT_INDICATOR_ANOMALOUS_PREPAYMENT",
    sortIndicator: SortIndicator.ANOMALOUS_PREPAYMENT,
    unloadIndicator: Indicator.ANOMALOUS_PREPAYMENT,
    companyCountKey: "anomalousPrepayment",
    icon: ShieldAlert,
    color: "#c2410c",
  },
] as const satisfies readonly CatalogItem[];

export type ProductIndicator = (typeof PRODUCT_INDICATORS)[number];
export type ProductIndicatorLabelKey = ProductIndicator["labelKey"];
export type ProductIndicatorCompanyCountKey =
  ProductIndicator["companyCountKey"];

export const PRODUCT_INDICATOR_BY_ANALYTICS_KEY = Object.fromEntries(
  PRODUCT_INDICATORS.map((indicator) => [indicator.analyticsKey, indicator]),
) as Record<IndicatorAnalyticsKey, ProductIndicator>;

export const PRODUCT_INDICATOR_BY_SORT: ReadonlyMap<
  SortIndicator,
  ProductIndicator
> = new Map(
  PRODUCT_INDICATORS.map((indicator) => [indicator.sortIndicator, indicator]),
);

export const PRODUCT_INDICATOR_BY_UNLOAD: ReadonlyMap<
  Indicator,
  ProductIndicator
> = new Map(
  PRODUCT_INDICATORS.map((indicator) => [indicator.unloadIndicator, indicator]),
);

export const PRODUCT_INDICATORS_BY_FAMILY: Record<
  IndicatorFamily,
  readonly ProductIndicator[]
> = {
  costPrices: PRODUCT_INDICATORS.filter(
    (indicator) => indicator.family === "costPrices",
  ),
  planningFragmentation: PRODUCT_INDICATORS.filter(
    (indicator) => indicator.family === "planningFragmentation",
  ),
  relationshipsConcentration: PRODUCT_INDICATORS.filter(
    (indicator) => indicator.family === "relationshipsConcentration",
  ),
  paymentsExecution: PRODUCT_INDICATORS.filter(
    (indicator) => indicator.family === "paymentsExecution",
  ),
};

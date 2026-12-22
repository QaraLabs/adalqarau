import { formatPercent } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";

/**
 * Labels of the measured values the API sends keyed by name: the roadmap
 * indicators' list columns and the evidence of a company's signals of the
 * indicators without details of their own.
 */
const SIGNAL_METRIC_LABELS: Record<string, () => string> = {
  direct_amount: m.roadmap_metric_direct_amount,
  category_direct_amount: m.roadmap_metric_category_direct_amount,
  category_total_amount: m.roadmap_metric_category_total_amount,
  allocated_sum: m.roadmap_metric_allocated_sum,
  total_sum: m.roadmap_metric_total_sum,
  avg_month_sum: m.roadmap_metric_avg_month_sum,
  contract_sum: m.roadmap_metric_contract_sum,
  paid_sum: m.roadmap_metric_paid_sum,
  supplier_share: m.roadmap_metric_supplier_share,
  strict_direct_share: m.roadmap_metric_strict_direct_share,
  paid_share: m.roadmap_metric_paid_share,
  act_coverage: m.roadmap_metric_act_coverage,
  supplier_contract_count: m.roadmap_metric_supplier_contract_count,
  direct_contract_count: m.roadmap_metric_direct_contract_count,
  supplier_count: m.roadmap_metric_supplier_count,
  contract_count: m.roadmap_metric_contract_count,
  months_count: m.roadmap_metric_months_count,
  coverage_contract_count: m.roadmap_metric_coverage_contract_count,
  coverage_act_contract_count: m.roadmap_metric_coverage_act_contract_count,
  group_size: m.roadmap_metric_group_size,
  december_sum: m.roadmap_metric_december_sum,
  december_share: m.roadmap_metric_december_share,
  december_payment_count: m.roadmap_metric_december_payment_count,
  payment_count: m.roadmap_metric_payment_count,
  duplicate_sum: m.roadmap_metric_duplicate_sum,
  duplicate_price: m.roadmap_metric_duplicate_price,
  duplicate_count: m.roadmap_metric_duplicate_count,
  unit_price: m.roadmap_metric_unit_price,
  group_avg_unit_price: m.roadmap_metric_group_avg_unit_price,
  comparison_group_size: m.roadmap_metric_comparison_group_size,
};

/** The label of a measured value, or its key spelled out when unknown. */
export function signalMetricLabel(key: string) {
  return SIGNAL_METRIC_LABELS[key]?.() ?? key.replaceAll("_", " ");
}

/** A share between 0 and 1 as a percentage. */
export function formatShareMetric(value: number | bigint) {
  return formatPercent(Number(value) * 100);
}

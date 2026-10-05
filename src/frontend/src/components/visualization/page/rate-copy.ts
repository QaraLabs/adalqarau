import type {
  CountCaveat,
  FindingUnit,
  RateBase,
  RateContract,
  RateUnavailableReason,
} from "@/lib/indicator-rates";
import { m } from "@/paraglide/messages.js";
import type { RateChartCopy } from "./rate-charts";

const FINDING_UNIT_LABELS: Record<FindingUnit, () => string> = {
  contract: m.visualization_unit_contract,
  planLine: m.visualization_unit_plan_line,
  duplicatePlanGroup: m.visualization_unit_duplicate_plan_group,
  contractGroup: m.visualization_unit_contract_group,
  customerSupplierPair: m.visualization_unit_customer_supplier_pair,
  supplierPairMonth: m.visualization_unit_supplier_pair_month,
  paymentGroup: m.visualization_unit_payment_group,
  categoryRelationship: m.visualization_unit_category_relationship,
  contactSignal: m.visualization_unit_contact_signal,
};

const RATE_BASE_LABELS: Record<RateBase, () => string> = {
  contracts10m: m.visualization_base_contracts_10m,
  items100k: m.visualization_base_items_100k,
  uniquePairs: m.visualization_base_unique_pairs,
};

const UNAVAILABLE_REASON_LABELS: Record<RateUnavailableReason, () => string> = {
  noBase: m.visualization_rate_reason_no_base,
  unitMismatch: m.visualization_rate_reason_unit_mismatch,
  populationMismatch: m.visualization_rate_reason_population_mismatch,
  yearMismatch: m.visualization_rate_reason_year_mismatch,
};

const COUNT_CAVEAT_LABELS: Record<CountCaveat, () => string> = {
  multiRegion: m.visualization_caveat_multi_region,
  multiYearRegion: m.visualization_caveat_multi_year_region,
};

/** Localized text for one indicator's rate contract. */
export function getRateCopy(contract: RateContract) {
  const unit = FINDING_UNIT_LABELS[contract.findingUnit]();
  const base =
    contract.status === "available" ? RATE_BASE_LABELS[contract.base]() : null;
  const chart: RateChartCopy = {
    countAxis: m.visualization_count_axis({ unit }),
    baseAxis: base ?? "",
    rateAxis: base ? m.visualization_normalized_axis_single({ base }) : "",
    count: m.visualization_count_label(),
    base: m.visualization_base_label(),
    rate: m.visualization_rate_label(),
    noRow: m.visualization_no_row(),
    rateUnavailable: m.visualization_rate_unavailable(),
  };

  return {
    unit,
    base,
    chart,
    definition: base ? m.visualization_rate_definition({ unit, base }) : null,
    unavailableReasons:
      contract.status === "unavailable"
        ? contract.reasons.map((reason) => UNAVAILABLE_REASON_LABELS[reason]())
        : [],
    caveat: contract.countCaveat
      ? COUNT_CAVEAT_LABELS[contract.countCaveat]()
      : null,
  };
}

export type RateCopy = ReturnType<typeof getRateCopy>;

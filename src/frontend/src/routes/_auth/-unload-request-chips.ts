import { DeviationType } from "@proto/indicators/v1/anomalous_prices_pb";
import { SortOrder } from "@/lib/api/proto";
import type { UnloadRequest } from "@/lib/api/unloads";
import type { useRegionLabels, useSortIndicatorLabels } from "@/lib/bindings";
import { CONCRETE_REGIONS } from "@/lib/bindings";
import { formatDate, formatMonthName } from "@/lib/formatters";
import { localizedTradeMethodName } from "@/lib/localized-domain";
import { parseRiskBand } from "@/lib/risk-band";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

const riskLevelLabels = {
  high: m.suspicious_contracts_risk_high,
  medium: m.suspicious_contracts_risk_medium,
  low: m.suspicious_contracts_risk_low,
};

const statusGroups = [
  { ids: [190n, 290n, 310n], label: m.suspicious_contracts_status_active },
  { ids: [455n], label: m.suspicious_contracts_status_changed },
  { ids: [450n], label: m.suspicious_contracts_status_extra_agreement },
  { ids: [345n], label: m.suspicious_contracts_status_termination_pending },
];

/** Column titles of the fields that the exported lists sort by. */
const sortFieldLabels: Record<string, (() => string) | undefined> = {
  score: m.suspicious_contracts_score,
  contractSum: m.suspicious_contracts_sum,
  lastUpdateDate: m.suspicious_contracts_updated,
  ID: () => "ID",
  YEAR: m.indicator_layout_year,
  REGION: m.suspicious_contracts_region,
  FIRST_ID: m.public_indicators_main_contract,
  LAST_ID: m.public_indicators_additional_agreement,
  CONTRACT_SUM_DIFF_PERCENT: m.public_indicators_sum_change,
  TOTAL_PLANNED_SUM: m.public_indicators_planned_sum,
  TOTAL_CONTRACT_SUM: m.public_indicators_sum,
  DUMPING_PERCENTAGE: m.public_indicators_dumping,
  CONTRACT_NUMBER_SYS: m.public_indicators_contract_number,
  CRDATE: m.public_indicators_contract_date,
  PAY_DATE: m.public_indicators_payment_date,
  PAY_SUM: m.public_indicators_payment_amount,
  ACTUAL_PRICE: m.risk_indicator_price,
  DEVIATION_PERCENTAGE: m.anomalous_above_median,
  COUNT: m.public_indicators_count,
  CUSTOMER_PERCENTAGE: m.public_indicators_customer_percent,
  SUPPLIER_PERCENTAGE: m.public_indicators_supplier_percent,
  JOINT_TENDER_COUNT: m.public_indicators_joint_tenders,
  CONTRACT_COUNT: m.risk_indicator_contracts,
  AMOUNT: m.roadmap_signals_amounts,
  SHARE: m.roadmap_signals_shares,
  SPIKE_MONTH_SUM: m.risk_indicator_spike_sum,
  AVERAGE_MONTH_SUM: m.risk_indicator_average_month_sum,
  SPIKE_RATIO: m.risk_indicator_ratio,
  REF_ENSTRU_CODE: m.risk_indicator_tru,
  QUANTITY: m.risk_indicator_quantity,
  UNIT_PRICE: m.risk_indicator_unit_price,
  GROUP_AVG_UNIT_PRICE: m.risk_indicator_group_average,
  ZSCORE: m.risk_indicator_z_score,
  GROUP_SIZE: m.risk_indicator_group_size,
  DUPLICATE_PRICE: m.risk_indicator_item_sum,
  DUPLICATE_COUNT: m.risk_indicator_duplicates,
  DUPLICATE_SUM: m.risk_indicator_total,
  PARTICIPANT_1_PERCENTAGE: () =>
    m.public_indicators_participant_percent({ index: 1 }),
  PARTICIPANT_2_PERCENTAGE: () =>
    m.public_indicators_participant_percent({ index: 2 }),
};

function sortFieldLabel(field: string) {
  return (
    sortFieldLabels[field]?.().toLocaleLowerCase(getLocale()) ??
    field.replaceAll("_", " ").toLowerCase()
  );
}

function boundsLabel(label: string, min?: number, max?: number) {
  if (min == null && max == null) return null;
  const bounds = [
    min == null ? null : `≥ ${min}`,
    max == null ? null : `≤ ${max}`,
  ].filter((bound) => bound != null);
  return `${label}: ${bounds.join(", ")}`;
}

function statusLabels(ids: readonly bigint[]) {
  const known = statusGroups.flatMap((group) => group.ids);
  return [
    ...statusGroups
      .filter((group) => group.ids.some((id) => ids.includes(id)))
      .map((group) => group.label()),
    ...ids.filter((id) => !known.includes(id)).map(String),
  ].join(", ");
}

/** What a saved export was asked for, one line per limit it applies. */
export function getRequestChips(
  request: UnloadRequest | undefined,
  regionLabels: ReturnType<typeof useRegionLabels>,
  sortIndicatorLabels: ReturnType<typeof useSortIndicatorLabels>,
): string[] {
  if (!request) return [m.unloads_no_saved_params()];

  const { pagination, commonFilters: common, sort } = request;
  const search = common?.search;
  const labelled = (label: string, value: string | number | undefined) =>
    value ? `${label}: ${value}` : null;
  const regions = common?.regions ?? [];
  const riskLevel = parseRiskBand(request.suspiciousPriorityLevel);
  // An export with no regions chosen is saved with every region the author
  // may see; all of them together are no limit.
  const allRegions = CONCRETE_REGIONS.every((id) => regions.includes(id));

  return [
    request.isFetchAll
      ? m.unloads_all_found_records()
      : pagination?.page || pagination?.limit
        ? m.unloads_page_limit({
            page: pagination.page || 1,
            limit: pagination.limit || "—",
          })
        : null,
    ...(common?.years ?? []).map((year) => m.unloads_year({ year })),
    labelled(
      m.risk_indicator_month(),
      (common?.months ?? []).map(formatMonthName).join(", "),
    ),
    allRegions
      ? null
      : labelled(
          m.suspicious_contracts_region(),
          regions.map((id) => regionLabels[id] ?? String(id)).join(", "),
        ),
    labelled(
      m.public_indicators_procurement_method(),
      (common?.tradeMethods ?? [])
        .map((name) => localizedTradeMethodName(name, undefined, getLocale()))
        .join(", "),
    ),
    ...[search?.customer, search?.customerBin].map((value) =>
      value ? m.unloads_customer({ value }) : null,
    ),
    ...[search?.supplier, search?.supplierBin].map((value) =>
      value ? m.unloads_supplier({ value }) : null,
    ),
    labelled("ID", search?.id),
    labelled("ID", request.exactId?.toString()),
    labelled(m.suspicious_contracts_contract_number(), search?.contractId),
    request.truCode
      ? m.public_indicators_tru_code_label({ code: request.truCode })
      : null,
    labelled(m.public_indicators_participant_count(), request.participantCount),
    labelled(m.common_bin(), request.participantBins.join(", ")),
    labelled(
      m.joint_bidders_minimum_joint_tenders(),
      request.minimumJointTenderCount,
    ),
    boundsLabel(
      `${m.indicator_copy_deviation()}, %`,
      request.minDeviation,
      request.maxDeviation,
    ),
    request.deviationType === DeviationType.UNDERPRICED
      ? m.unloads_underpriced_discontinued()
      : null,
    riskLevel
      ? `${m.suspicious_contracts_risk_level()}: ${riskLevelLabels[riskLevel]()}`
      : null,
    boundsLabel(
      m.suspicious_contracts_score(),
      request.minRiskScore,
      request.maxRiskScore,
    ),
    request.suspiciousUpdatedFrom
      ? `${m.suspicious_contracts_updated_from()}: ${formatDate(request.suspiciousUpdatedFrom)}`
      : null,
    request.suspiciousUpdatedThrough
      ? `${m.suspicious_contracts_updated_to()}: ${formatDate(request.suspiciousUpdatedThrough)}`
      : null,
    labelled(
      m.suspicious_contracts_contract_status(),
      statusLabels(request.suspiciousContractStatusIds),
    ),
    sort ? sortLabel(sort, sortIndicatorLabels[sort.indicator]) : null,
  ].filter((chip) => chip != null);
}

function sortLabel(
  sort: NonNullable<UnloadRequest["sort"]>,
  indicator: string | undefined,
) {
  const field = sortFieldLabel(sort.sortField);
  const direction =
    sort.sortOrder === SortOrder.ASC
      ? m.unloads_sort_asc()
      : m.unloads_sort_desc();
  return indicator
    ? m.unloads_sort_with_indicator({ field, direction, indicator })
    : m.unloads_sort({ field, direction });
}

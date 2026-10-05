import { RISK_BAND_THRESHOLDS } from "@/lib/risk-band";
import { m } from "@/paraglide/messages.js";

const bandParams = {
  high: { min: RISK_BAND_THRESHOLDS.high },
  medium: {
    min: RISK_BAND_THRESHOLDS.medium,
    max: RISK_BAND_THRESHOLDS.high - 1,
  },
  low: { limit: RISK_BAND_THRESHOLDS.medium },
};

export function getSuspiciousContractsCopy() {
  return {
    title: m.suspicious_contracts_title(),
    subtitle: (total: string) => m.suspicious_contracts_subtitle({ total }),
    preventiveControlDescription:
      m.suspicious_contracts_preventive_description(),
    riskBands: [
      m.suspicious_contracts_high_risk_count(bandParams.high),
      m.suspicious_contracts_medium_risk_count(bandParams.medium),
      m.suspicious_contracts_low_risk_band(bandParams.low),
    ],
    averageScoreOnPage: m.suspicious_contracts_average_score_on_page(),
    investigationQueue: m.suspicious_contracts_investigation_queue(),
    investigationQueueDescription:
      m.suspicious_contracts_investigation_queue_description(),
    region: m.suspicious_contracts_region(),
    allRegions: m.suspicious_contracts_all_regions(),
    riskLevel: m.suspicious_contracts_risk_level(),
    any: m.suspicious_contracts_any(),
    riskOptions: {
      high: m.suspicious_contracts_high_risk_option(bandParams.high),
      medium: m.suspicious_contracts_medium_risk_option(bandParams.medium),
      low: m.suspicious_contracts_low_risk_option(bandParams.low),
    },
    minScore: m.suspicious_contracts_min_score(),
    maxScore: m.suspicious_contracts_max_score(),
    updatedFrom: m.suspicious_contracts_updated_from(),
    updatedTo: m.suspicious_contracts_updated_to(),
    customerBin: m.suspicious_contracts_customer_bin(),
    supplierBin: m.suspicious_contracts_supplier_bin(),
    enterBin: m.suspicious_contracts_enter_bin(),
    contractStatus: m.suspicious_contracts_contract_status(),
    allStatuses: m.suspicious_contracts_all_statuses(),
    procurementType: m.suspicious_contracts_procurement_type(),
    allTypes: m.suspicious_contracts_all_types(),
    pageSize: m.suspicious_contracts_page_size(),
    quick: m.suspicious_contracts_quick(),
    highRisk: m.suspicious_contracts_high_risk(),
    reset: m.suspicious_contracts_reset(),
    copied: m.suspicious_contracts_copied(),
    copyFilterLink: m.suspicious_contracts_copy_filter_link(),
    requestExport: m.suspicious_contracts_request_export(),
    noContracts: m.suspicious_contracts_no_contracts(),
    contractNumber: m.suspicious_contracts_contract_number(),
    customer: m.suspicious_contracts_customer(),
    supplier: m.suspicious_contracts_supplier(),
    sum: m.suspicious_contracts_sum(),
    score: m.suspicious_contracts_score(),
    status: m.suspicious_contracts_status(),
    mainRisks: m.suspicious_contracts_main_risks(),
    updated: m.suspicious_contracts_updated(),
    pagination: (
      total: string,
      shown: number,
      page: number,
      totalPages: number,
    ) => m.suspicious_contracts_pagination({ total, shown, page, totalPages }),
    contractDetails: m.suspicious_contracts_contract_details(),
    linkedContractMissing: (id: string) =>
      m.suspicious_contracts_linked_contract_missing({ id }),
    close: m.common_close(),
    riskScore: m.suspicious_contracts_risk_score(),
    contractSum: m.suspicious_contracts_contract_sum(),
    procurementParticipants: m.suspicious_contracts_procurement_participants(),
    noParticipantData: m.suspicious_contracts_no_participant_data(),
    check: m.suspicious_contracts_check(),
    riskFactorBreakdown: m.suspicious_contracts_risk_factor_breakdown(),
    contribution: (value: string) =>
      m.suspicious_contracts_contribution({ value }),
    value: (value: number) => m.suspicious_contracts_value({ value }),
    weight: (value: string) => m.suspicious_contracts_weight({ value }),
    factorMethod: m.suspicious_contracts_factor_method(),
    factorNoSignal: m.suspicious_contracts_factor_no_signal(),
    factorNotCounted: m.suspicious_contracts_factor_not_counted(),
    listedTotal: m.suspicious_contracts_listed_total(),
    unlistedTotal: m.suspicious_contracts_unlisted_total(),
    composition: m.suspicious_contracts_composition(),
    compositionHint: m.suspicious_contracts_composition_hint(),
    unlistedSegment: m.suspicious_contracts_segment_unlisted(),
    decisive: m.suspicious_contracts_decisive(),
    withoutFactor: (score: number, band: string) =>
      m.suspicious_contracts_without_factor({ score, band }),
    scoreHistory: m.suspicious_contracts_score_history(),
    noActiveFactors: m.suspicious_contracts_no_active_factors(),
    execution: {
      title: m.contract_execution_title(),
      loading: m.contract_execution_loading(),
      status: m.contract_execution_status(),
      cancellationBasis: m.contract_execution_cancel_basis(),
      actualSum: m.contract_execution_actual_sum(),
      currency: m.contract_execution_currency(),
      signed: m.contract_execution_signed(),
      electronicEnd: m.contract_execution_electronic_end(),
      planned: m.contract_execution_planned(),
      actual: m.contract_execution_actual(),
      ended: m.contract_execution_ended(),
      deleted: m.contract_execution_deleted(),
      timeline: m.contract_execution_timeline(),
      noEvents: m.contract_execution_no_events(),
      payment: m.contract_execution_payment(),
      act: m.contract_execution_act(),
      revoked: m.contract_execution_revoked(),
      overdue: (days: number) => m.contract_execution_overdue({ days }),
      fine: (amount: string) => m.contract_execution_fine({ amount }),
      amendments: m.contract_execution_amendments(),
      noAmendments: m.contract_execution_no_amendments(),
    },
    contributionShort: (value: string) =>
      m.suspicious_contracts_contribution_short({ value }),
    riskEvaluation: m.suspicious_contracts_risk_evaluation(),
    scoreByActiveFactors: m.suspicious_contracts_score_by_active_factors(),
    scoreNoActiveFactors: m.suspicious_contracts_score_no_active_factors(),
    factorUnavailable: m.suspicious_contracts_factor_unavailable(),
    activeFactors: m.suspicious_contracts_active_factors(),
    participants: m.suspicious_contracts_participants(),
    undefinedRisk: m.suspicious_contracts_undefined_risk(),
    queueModes: {
      risk: {
        label: m.suspicious_contracts_queue_risk_label(),
        description: m.suspicious_contracts_queue_risk_description(),
      },
      fresh: {
        label: m.suspicious_contracts_queue_fresh_label(),
        description: m.suspicious_contracts_queue_fresh_description(),
      },
      amount: {
        label: m.suspicious_contracts_queue_amount_label(),
        description: m.suspicious_contracts_queue_amount_description(),
      },
    },
    contractStatuses: {
      active: m.suspicious_contracts_status_active(),
      changed: m.suspicious_contracts_status_changed(),
      extra_agreement: m.suspicious_contracts_status_extra_agreement(),
      termination_pending: m.suspicious_contracts_status_termination_pending(),
    },
    factors: {
      low_competition: m.suspicious_contracts_factor_low_competition(),
      price_deviation: m.suspicious_contracts_factor_price_deviation(),
      fragmentation_risk: m.suspicious_contracts_factor_fragmentation_risk(),
      link_concentration: m.suspicious_contracts_factor_link_concentration(),
      dumping_early_sum_increase:
        m.suspicious_contracts_factor_dumping_early_sum_increase(),
      direct_award_concentration:
        m.suspicious_contracts_factor_direct_award_concentration(),
      repeated_need: m.suspicious_contracts_factor_repeated_need(),
      multi_supplier_fragmentation:
        m.suspicious_contracts_factor_multi_supplier_fragmentation(),
      payment_without_act: m.suspicious_contracts_factor_payment_without_act(),
      shared_supplier_contacts:
        m.suspicious_contracts_factor_shared_supplier_contacts(),
      anomalous_prepayment:
        m.suspicious_contracts_factor_anomalous_prepayment(),
      collusive_competition:
        m.suspicious_contracts_factor_collusive_competition(),
      single_bidder: m.suspicious_contracts_factor_single_bidder(),
      direct_award: m.suspicious_contracts_factor_direct_award(),
      short_deadline: m.suspicious_contracts_factor_short_deadline(),
      suspicious_supplier: m.suspicious_contracts_factor_suspicious_supplier(),
      supplier_dominance: m.suspicious_contracts_factor_supplier_dominance(),
      customer_supplier_link:
        m.suspicious_contracts_factor_customer_supplier_link(),
    },
    risks: {
      high: m.suspicious_contracts_risk_high(),
      medium: m.suspicious_contracts_risk_medium(),
      low: m.suspicious_contracts_risk_low(),
    },
  } as const;
}

export type SuspiciousContractsCopy = ReturnType<
  typeof getSuspiciousContractsCopy
>;

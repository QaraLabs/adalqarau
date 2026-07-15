import { IndicatorVerdict } from "@/lib/api/suspicious-contracts";
import { m } from "@/paraglide/messages.js";

export function getSuspiciousContractsCopy() {
  return {
    title: m.suspicious_contracts_title(),
    subtitle: (total: string) => m.suspicious_contracts_subtitle({ total }),
    preventiveControlDescription:
      m.suspicious_contracts_preventive_description(),
    inQueue: m.suspicious_contracts_in_queue(),
    inProgress: m.suspicious_contracts_in_progress(),
    confirmedFactorsShort: m.suspicious_contracts_confirmed_factors_short(),
    highRiskCount: m.suspicious_contracts_high_risk_count(),
    mediumRiskCount: m.suspicious_contracts_medium_risk_count(),
    averageScoreOnPage: m.suspicious_contracts_average_score_on_page(),
    investigationQueue: m.suspicious_contracts_investigation_queue(),
    investigationQueueDescription:
      m.suspicious_contracts_investigation_queue_description(),
    region: m.suspicious_contracts_region(),
    allRegions: m.suspicious_contracts_all_regions(),
    riskLevel: m.suspicious_contracts_risk_level(),
    any: m.suspicious_contracts_any(),
    highRiskOption: m.suspicious_contracts_high_risk_option(),
    mediumRiskOption: m.suspicious_contracts_medium_risk_option(),
    lowRiskOption: m.suspicious_contracts_low_risk_option(),
    minScore: m.suspicious_contracts_min_score(),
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
    scoreAtLeast80: m.suspicious_contracts_score_at_least_80(),
    last24Hours: m.suspicious_contracts_last_24_hours(),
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
    riskScore: m.suspicious_contracts_risk_score(),
    contractSum: m.suspicious_contracts_contract_sum(),
    procurementParticipants: m.suspicious_contracts_procurement_participants(),
    check: m.suspicious_contracts_check(),
    lastChange: (name: string, value: string) =>
      m.suspicious_contracts_last_change({ name, value }),
    analyst: m.suspicious_contracts_analyst(),
    statusNeverChanged: m.suspicious_contracts_status_never_changed(),
    riskFactorBreakdown: m.suspicious_contracts_risk_factor_breakdown(),
    precision: (value: string) => m.suspicious_contracts_precision({ value }),
    contribution: (value: string) =>
      m.suspicious_contracts_contribution({ value }),
    value: (value: number) => m.suspicious_contracts_value({ value }),
    weight: (value: string) => m.suspicious_contracts_weight({ value }),
    statusHistory: m.suspicious_contracts_status_history(),
    scoreHistory: m.suspicious_contracts_score_history(),
    markDone: m.suspicious_contracts_mark_done(),
    markCancelled: m.suspicious_contracts_mark_cancelled(),
    indicatorsQuestion: m.suspicious_contracts_indicators_question(),
    noActiveFactors: m.suspicious_contracts_no_active_factors(),
    contributionShort: (value: string) =>
      m.suspicious_contracts_contribution_short({ value }),
    comment: m.suspicious_contracts_comment(),
    commentPlaceholder: m.suspicious_contracts_comment_placeholder(),
    cancel: m.suspicious_contracts_cancel(),
    saving: m.suspicious_contracts_saving(),
    saveDone: m.suspicious_contracts_save_done(),
    saveCancelled: m.suspicious_contracts_save_cancelled(),
    riskEvaluation: m.suspicious_contracts_risk_evaluation(),
    scoreByActiveFactors: m.suspicious_contracts_score_by_active_factors(),
    scoreNoActiveFactors: m.suspicious_contracts_score_no_active_factors(),
    activeFactors: m.suspicious_contracts_active_factors(),
    confirmed: m.suspicious_contracts_confirmed(),
    participants: m.suspicious_contracts_participants(),
    precisionInline: (value: string) =>
      m.suspicious_contracts_precision_inline({ value }),
    undefinedRisk: m.suspicious_contracts_undefined_risk(),
    queueModes: {
      risk: {
        label: m.suspicious_contracts_queue_risk_label(),
        description: m.suspicious_contracts_queue_risk_description(),
      },
      review: {
        label: m.suspicious_contracts_queue_review_label(),
        description: m.suspicious_contracts_queue_review_description(),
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
      historical_issues: m.suspicious_contracts_factor_historical_issues(),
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
      critical: m.suspicious_contracts_risk_critical(),
    },
    indicatorVerdicts: {
      [IndicatorVerdict.UNSPECIFIED]:
        m.suspicious_contracts_verdict_unspecified(),
      [IndicatorVerdict.CONFIRMED]: m.suspicious_contracts_verdict_confirmed(),
      [IndicatorVerdict.IRRELEVANT]:
        m.suspicious_contracts_verdict_irrelevant(),
    },
  } as const;
}

export type SuspiciousContractsCopy = ReturnType<
  typeof getSuspiciousContractsCopy
>;

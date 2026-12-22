// Package suspiciouscontracts declares the review-priority score: a number
// from 0 to 100 that orders root contracts for human review, with the factors
// it is made of and the reasons shown with it.
package suspiciouscontracts

import "github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"

// Parameters of the step. A weight is the stored weight of a factor; only
// their proportions matter. A threshold is the lowest score of a review band.
const (
	ParamWeightLowCompetition          = "weight_low_competition"
	ParamWeightFragmentationRisk       = "weight_fragmentation_risk"
	ParamWeightLinkConcentration       = "weight_link_concentration"
	ParamWeightDumpingEarlySumIncrease = "weight_dumping_early_sum_increase"
	ParamThresholdHigh                 = "threshold_high"
	ParamThresholdMedium               = "threshold_medium"
)

// Module is the review-priority score, algorithm version 3. The statuses in
// which a contract is scored, the competitive procurement methods, the bands
// of each factor, and the limits of the discount-then-growth rule are
// constants of the definition in the sql directory.
var Module = module.Module{
	Name: "suspicious_contracts",
	Requires: []string{
		"super_dumping",
		"contract_sum_increase",
		"direct_award_concentration",
		"repeated_need",
		"multi_supplier_fragmentation",
		"payment_without_act",
		"shared_supplier_contacts",
		"joint_bidders",
	},
	Params: []string{
		ParamWeightLowCompetition,
		ParamWeightFragmentationRisk,
		ParamWeightLinkConcentration,
		ParamWeightDumpingEarlySumIncrease,
		ParamThresholdHigh,
		ParamThresholdMedium,
	},
	Run:     run,
	Publish: publishSQL,
	Tables: []module.Table{{
		Name:   "suspicious_contracts",
		Region: "region_id",
		Key:    []string{"id"},
		Columns: []module.Column{
			{Name: "id", Kind: module.Integer},
			// The identifiers as text, for searching by a part of them.
			{Name: "id_text", Kind: module.Text},
			{Name: "contract_number", Kind: module.Text},
			{Name: "trd_buy_id", Kind: module.Integer},
			{Name: "trd_buy_id_text", Kind: module.Text},
			{Name: "trd_buy_number_anno", Kind: module.Text},
			{Name: "customer_bin", Kind: module.Text},
			{Name: "customer_name", Kind: module.Text},
			{Name: "customer_pid", Kind: module.Integer},
			{Name: "supplier_bin", Kind: module.Text},
			{Name: "supplier_name", Kind: module.Text},
			{Name: "supplier_pid", Kind: module.Integer},
			{Name: "contract_sum", Kind: module.Number},
			{Name: "fakt_trade_name", Kind: module.Text},
			{Name: "status_id", Kind: module.Integer},
			{Name: "region_id", Kind: module.Integer},
			{Name: "year", Kind: module.Integer},
			// When the contract was created, or last changed when the source
			// has no creation date. Month filters apply to it.
			{Name: "contract_date", Kind: module.Time},
			{Name: "last_update_date", Kind: module.Time},
			{Name: "score", Kind: module.Integer},
			// low, medium, high, or unknown when no weighted factor has
			// evidence; the score of an unknown contract is a placeholder.
			{Name: "risk_level", Kind: module.Text},
			{Name: "algorithm_version", Kind: module.Integer},
			{Name: "top_reasons", Kind: module.Texts},
			// The same reasons in the same order without their wording: a
			// JSON list, each with code, numbers by name, and, for shared
			// contacts, contact_types. The code is the factor of the reason,
			// or no_risk_factors or insufficient_data when there is none.
			// Shares are from 0 to 1, percentages from 0 to 100.
			{Name: "reason_details", Kind: module.Text},
			// A JSON list of the factors in a fixed order, each with factor,
			// weight, value, contribution, and available.
			{Name: "factor_breakdown", Kind: module.Text},
			// What the weighted factors were computed from.
			{Name: "participant_count", Kind: module.Integer},
			{Name: "siblings_count", Kind: module.Integer},
			{Name: "concentration", Kind: module.Number},
			{Name: "dumping_percentage", Kind: module.Number},
			{Name: "sum_increase_percentage", Kind: module.Number},
			{Name: "first_increase_days", Kind: module.Integer},
			// Other indicators that flagged the contract, its supplier, or
			// its tender.
			{Name: "signal_factors", Kind: module.Texts},
			// Who applied to the tender, aligned by position and sorted by
			// name; at most 500, participant_total counts all of them.
			{Name: "participant_bins", Kind: module.Texts},
			{Name: "participant_names", Kind: module.Texts},
			{Name: "participant_pids", Kind: module.Integers},
			{Name: "participant_total", Kind: module.Integer},
		},
	}, {
		// The score of each contract across builds; see
		// chdb/schema/0004_score_history.sql.
		Name:   "suspicious_contract_score_history",
		InBase: true,
		Region: "region_id",
		Key:    []string{"contract_id", "calculated_at"},
		Columns: []module.Column{
			{Name: "contract_id", Kind: module.Integer},
			{Name: "calculated_at", Kind: module.Time},
			{Name: "build_id", Kind: module.Text},
			{Name: "region_id", Kind: module.Integer},
			{Name: "score", Kind: module.Integer},
			{Name: "risk_level", Kind: module.Text},
			{Name: "algorithm_version", Kind: module.Integer},
		},
	}},
}

// Package jointbidders declares the joint-bidders indicator: pairs and triples
// of suppliers that apply to the same tenders unusually often, and the
// evidence of how those suppliers shared the awards.
package jointbidders

import (
	_ "embed"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

// Statements of the step, in the order run.go executes them.
var (
	//go:embed sql/prepare.sql
	prepareSQL string
	//go:embed sql/contract_months.sql
	contractMonthsSQL string
	//go:embed sql/collusion_membership.sql
	collusionMembershipSQL string
	//go:embed sql/collusion_pairs.sql
	collusionPairsSQL string
	//go:embed sql/collusion.sql
	collusionSQL string
	//go:embed sql/batch.sql
	batchSQL string
	//go:embed sql/triple_candidates.sql
	tripleCandidatesSQL string
	//go:embed sql/triples.sql
	triplesSQL string
	//go:embed sql/cleanup.sql
	cleanupSQL string
)

// Parameters of the step.
const (
	// ParamThreshold is the share of a supplier's tenders, in percent, that
	// the joint tenders of a pair or triple must reach.
	ParamThreshold = "frequent_cobidders_threshold"
	// ParamThroughYear is the last financial year computed.
	ParamThroughYear = "through_year"
	// ParamThroughMonth is the last month, 1 to 12, of the twelve-month
	// collusion window; ParamThroughYear is its year.
	ParamThroughMonth = "through_month"
)

// collusionColumns are the evidence columns a pair or a triple carries when
// the same suppliers form a group of the collusion window. They are empty
// otherwise.
var collusionColumns = []module.Column{
	{Name: "collusion_distinct_winner_count", Kind: module.Integer},
	{Name: "collusion_winner_switch_count", Kind: module.Integer},
	{Name: "collusion_distinct_customer_count", Kind: module.Integer},
	{Name: "collusion_single_customer", Kind: module.Flag},
	{Name: "collusion_market_enstru_family", Kind: module.Text},
	{Name: "collusion_market_tender_count", Kind: module.Integer},
	{Name: "collusion_market_supplier_count", Kind: module.Integer},
}

func columns(groups ...[]module.Column) []module.Column {
	var all []module.Column
	for _, group := range groups {
		all = append(all, group...)
	}
	return all
}

// jointTenders are the contracts behind a group's joint tenders. A group has
// the region most of its tenders are of; the others can be of another.
var jointTenders = &module.Members{List: "joint_tender_ids", Key: "trd_buy_id", Values: map[string]module.MemberValue{
	"joint_tender_ids":     {Expression: "trd_buy_id"},
	"joint_tender_numbers": {Expression: "trd_buy_number_anno"},
	"trade_methods":        {Expression: "fakt_trade_name"},
}}

// Module is the joint-bidders indicator.
var Module = module.Module{
	Name:   "joint_bidders",
	Params: []string{ParamThreshold, ParamThroughYear, ParamThroughMonth},
	Run:    run,
	Tables: []module.Table{
		{
			Name:    "joint_bidders_pairs",
			Region:  "region_id",
			Members: jointTenders,
			Key:     []string{"year", "month", "participant_bin_1", "participant_bin_2"},
			Columns: columns([]module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "participant_bin_1", Kind: module.Text},
				{Name: "participant_bin_2", Kind: module.Text},
				{Name: "participant_name_1", Kind: module.Text},
				{Name: "participant_name_2", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "month", Kind: module.Integer},
				{Name: "joint_tender_count", Kind: module.Integer},
				{Name: "participant_1_total", Kind: module.Integer},
				{Name: "participant_2_total", Kind: module.Integer},
				{Name: "participant_1_percentage", Kind: module.Number},
				{Name: "participant_2_percentage", Kind: module.Number},
				{Name: "max_percentage", Kind: module.Number},
				{Name: "region_id", Kind: module.Integer},
				{Name: "joint_tender_ids", Kind: module.Integers},
				{Name: "joint_tender_numbers", Kind: module.Texts},
				{Name: "trade_methods", Kind: module.Texts},
			}, collusionColumns),
		},
		{
			Name:    "joint_bidders_triples",
			Region:  "region_id",
			Members: jointTenders,
			Key:     []string{"year", "month", "participant_bin_1", "participant_bin_2", "participant_bin_3"},
			Columns: columns([]module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "participant_bin_1", Kind: module.Text},
				{Name: "participant_bin_2", Kind: module.Text},
				{Name: "participant_bin_3", Kind: module.Text},
				{Name: "participant_name_1", Kind: module.Text},
				{Name: "participant_name_2", Kind: module.Text},
				{Name: "participant_name_3", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "month", Kind: module.Integer},
				{Name: "joint_tender_count", Kind: module.Integer},
				{Name: "participant_1_total", Kind: module.Integer},
				{Name: "participant_2_total", Kind: module.Integer},
				{Name: "participant_3_total", Kind: module.Integer},
				{Name: "participant_1_percentage", Kind: module.Number},
				{Name: "participant_2_percentage", Kind: module.Number},
				{Name: "participant_3_percentage", Kind: module.Number},
				{Name: "max_percentage", Kind: module.Number},
				{Name: "region_id", Kind: module.Integer},
				{Name: "joint_tender_ids", Kind: module.Integers},
				{Name: "joint_tender_numbers", Kind: module.Texts},
				{Name: "trade_methods", Kind: module.Texts},
			}, collusionColumns),
		},
		{
			// The groups of the collusion window on their own. The table has
			// no region: a group is not tied to one, so only callers that may
			// read every region can read it. Regional callers see the same
			// evidence on the pairs and triples of their regions.
			Name: "joint_bidders_collusion",
			Key:  []string{"participant_count", "participant_bin_1", "participant_bin_2", "participant_bin_3"},
			Columns: []module.Column{
				{Name: "participant_count", Kind: module.Integer},
				{Name: "participant_bin_1", Kind: module.Text},
				{Name: "participant_bin_2", Kind: module.Text},
				// Empty for a pair.
				{Name: "participant_bin_3", Kind: module.Text},
				{Name: "participant_name_1", Kind: module.Text},
				{Name: "participant_name_2", Kind: module.Text},
				{Name: "participant_name_3", Kind: module.Text},
				// The window, half-open: [period_from; period_before).
				{Name: "period_from", Kind: module.Time},
				{Name: "period_before", Kind: module.Time},
				{Name: "joint_tender_count", Kind: module.Integer},
				{Name: "participant_1_total", Kind: module.Integer},
				{Name: "participant_2_total", Kind: module.Integer},
				{Name: "participant_3_total", Kind: module.Integer},
				// Shares between 0 and 1, not percentages.
				{Name: "participant_1_percentage", Kind: module.Number},
				{Name: "participant_2_percentage", Kind: module.Number},
				{Name: "participant_3_percentage", Kind: module.Number},
				{Name: "distinct_winner_count", Kind: module.Integer},
				{Name: "winner_switch_count", Kind: module.Integer},
				{Name: "distinct_customer_count", Kind: module.Integer},
				{Name: "single_customer", Kind: module.Flag},
				{Name: "joint_tender_ids", Kind: module.Integers},
				{Name: "market_region_id", Kind: module.Integer},
				{Name: "market_enstru_family", Kind: module.Text},
				{Name: "market_tender_count", Kind: module.Integer},
				{Name: "market_supplier_count", Kind: module.Integer},
			},
		},
	},
}

package analytics

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	duplicatePlanCostsTable      = "duplicate_plan_costs"
	duplicatePlanCostsItemsTable = "duplicate_plan_costs_items"
)

// DuplicatePlanCostsReads serves the duplicate plan costs indicator's reads
// from the published analytics build.
type DuplicatePlanCostsReads struct {
	client *Client
}

// DuplicatePlanCostsReads returns the indicator's read adapter.
func (c *Client) DuplicatePlanCostsReads() *DuplicatePlanCostsReads {
	return &DuplicatePlanCostsReads{client: c}
}

// duplicatePlanCostsSortable maps the API's sort fields to table columns.
// DUPLICATE_PRICE is the sum of one of the repeated items, which is the
// group's sum over its count.
var duplicatePlanCostsSortable = map[string]string{
	"ID":              "id",
	"REF_ENSTRU_CODE": "ref_enstru_code",
	"DUPLICATE_PRICE": "duplicate_price",
	"DUPLICATE_COUNT": "duplicate_count",
	"DUPLICATE_SUM":   "duplicate_sum",
	"YEAR":            "year",
	"REGION":          "region_id",
}

// duplicatePlanCostsGroup is the key of a group of repeated items.
type duplicatePlanCostsGroup struct {
	contractID, groupPlanID int64
}

// ListDuplicate returns one page of groups of repeated items, the most
// repeated first unless the filter sorts otherwise, with the number of groups
// matching the filter. Each group carries its items as evidence.
func (r *DuplicatePlanCostsReads) ListDuplicate(
	ctx context.Context,
	filter indicator.RiskListFilter,
) ([]indicator.DuplicatePlanCost, int64, error) {
	where, matches := duplicatePlanCostsClauses(filter)
	if !matches {
		return []indicator.DuplicatePlanCost{}, 0, nil
	}
	rows, total, err := r.client.seasonalRiskPage(ctx, duplicatePlanCostsTable, filter, where, duplicatePlanCostsOrder(filter))
	if err != nil {
		return nil, 0, err
	}
	costs, err := r.costs(ctx, filter, rows)
	if err != nil {
		return nil, 0, err
	}
	return costs, total, nil
}

// StreamDuplicate reads every group the filter matches, in the order of
// ListDuplicate, in one pass, and hands the groups on in batches of up to
// size with their items. Limit and Offset do not apply.
func (r *DuplicatePlanCostsReads) StreamDuplicate(
	ctx context.Context,
	filter indicator.RiskListFilter,
	size int,
	yield func([]indicator.DuplicatePlanCost) error,
) error {
	where, matches := duplicatePlanCostsClauses(filter)
	if !matches {
		return nil
	}
	return r.client.seasonalRiskStream(ctx, duplicatePlanCostsTable, filter, where, duplicatePlanCostsOrder(filter), size,
		func(rows []record) error {
			costs, err := r.costs(ctx, filter, rows)
			if err != nil {
				return err
			}
			return yield(costs)
		})
}

func duplicatePlanCostsOrder(filter indicator.RiskListFilter) []*analyticsv1.Order {
	return seasonalRiskOrder(filter, duplicatePlanCostsSortable,
		order("duplicate_count", true), order("duplicate_sum", true), order("id", false))
}

// costs maps rows to groups with the repeated items of each.
func (r *DuplicatePlanCostsReads) costs(
	ctx context.Context,
	filter indicator.RiskListFilter,
	rows []record,
) ([]indicator.DuplicatePlanCost, error) {
	groups := make([]duplicatePlanCostsGroup, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, duplicatePlanCostsGroup{row.integer("contract_id"), row.integer("group_plan_id")})
	}
	items, err := r.items(ctx, seasonalRiskScope(filter.RegionIDs), groups)
	if err != nil {
		return nil, err
	}

	costs := make([]indicator.DuplicatePlanCost, 0, len(rows))
	for position, row := range rows {
		group := groups[position]
		evidence, marshalErr := seasonalRiskJSON(items[group])
		if marshalErr != nil {
			return nil, fmt.Errorf("analytics: duplicate plan costs of contract %d evidence: %w", group.contractID, marshalErr)
		}
		costs = append(costs, indicator.DuplicatePlanCost{
			ID:             row.integer("id"),
			Evidence:       evidence,
			Customer:       seasonalRiskCompany(row, "customer_bin", "customer_name"),
			Supplier:       seasonalRiskCompany(row, "supplier_bin", "supplier_name"),
			Year:           int32(row.integer("year")),
			RegionID:       int32(row.integer("region_id")),
			RefEnstruCode:  row.text("ref_enstru_code"),
			RefEnstruName:  seasonalRiskName(row, "ref_enstru_name"),
			RefUnitsCode:   row.text("ref_units_code"),
			DuplicateSum:   row.number("duplicate_sum"),
			DuplicateCount: int32(row.integer("duplicate_count")),
		})
	}
	return costs, nil
}

// ListYears returns the financial years that have groups, newest first. The
// indicator name of the port is not used: the adapter serves one indicator.
func (r *DuplicatePlanCostsReads) ListYears(ctx context.Context, _ string) ([]int32, error) {
	return r.client.availableYears(ctx, duplicatePlanCostsTable)
}

// ListTradeMethods returns the trade method names present in the indicator,
// in alphabetical order.
func (r *DuplicatePlanCostsReads) ListTradeMethods(ctx context.Context, _ string) ([]string, error) {
	return r.client.seasonalRiskTradeMethods(ctx, duplicatePlanCostsTable)
}

// LastUpdated returns when the build serving the indicator was published, or
// nil when nothing has been published yet.
func (r *DuplicatePlanCostsReads) LastUpdated(ctx context.Context, _ string) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// duplicatePlanCostsClauses converts the filter. It reports false when the
// filter cannot match any group, so that no query is needed.
func duplicatePlanCostsClauses(filter indicator.RiskListFilter) ([]*analyticsv1.Clause, bool) {
	clauses, matches := seasonalRiskItemClauses(filter)
	if !matches {
		return nil, false
	}
	if search, ok := seasonalRiskText(filter.IDSearch); ok {
		clauses = append(clauses, seasonalRiskIDPrefix(search, "id"))
	}
	return clauses, true
}

// items returns the repeated items of the given groups, in item order.
//
// The items of a page of groups can exceed one page of a query, so the table
// is read as an export stream. The reader has no condition on a pair of
// columns: the two conditions select every wanted group and at most a few
// others of the same contracts, which are dropped here.
func (r *DuplicatePlanCostsReads) items(
	ctx context.Context,
	scope *analyticsv1.Scope,
	groups []duplicatePlanCostsGroup,
) (map[duplicatePlanCostsGroup][]seasonalRiskPlanEvidence, error) {
	items := make(map[duplicatePlanCostsGroup][]seasonalRiskPlanEvidence, len(groups))
	if len(groups) == 0 {
		return items, nil
	}
	wanted := make(map[duplicatePlanCostsGroup]bool, len(groups))
	contractIDs := make([]int64, 0, len(groups))
	groupPlanIDs := make([]int64, 0, len(groups))
	for _, group := range groups {
		wanted[group] = true
		contractIDs = append(contractIDs, group.contractID)
		groupPlanIDs = append(groupPlanIDs, group.groupPlanID)
	}

	in := analyticsv1.Operator_OPERATOR_IN
	err := r.client.export(ctx, &analyticsv1.ExportRequest{
		Table: duplicatePlanCostsItemsTable,
		Scope: scope,
		Where: []*analyticsv1.Clause{
			anyOf(condition("contract_id", in, integerValues(contractIDs)...)),
			anyOf(condition("group_plan_id", in, integerValues(groupPlanIDs)...)),
		},
	}, func(row record) error {
		group := duplicatePlanCostsGroup{row.integer("contract_id"), row.integer("group_plan_id")}
		if !wanted[group] {
			return nil
		}
		items[group] = append(items[group], seasonalRiskPlanEvidence{
			ContractID:            group.contractID,
			ContractPlanID:        row.integer("contract_plan_id"),
			RefEnstruCode:         row.text("ref_enstru_code"),
			RefEnstruName:         row.text("ref_enstru_name"),
			RefUnitsCode:          row.text("ref_units_code"),
			NormalizedDescription: row.text("normalized_description"),
			PlanPrice:             row.number("plan_price"),
			PlanQuantity:          row.number("plan_quantity"),
			PlanSum:               row.number("plan_sum"),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

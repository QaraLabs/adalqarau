package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	unitQuantityAnomaliesTable      = "unit_quantity_anomalies"
	unitQuantityAnomaliesItemsTable = "unit_quantity_anomalies_items"
)

// UnitQuantityAnomaliesReads serves the unit quantity anomalies indicator's
// reads from the published analytics build.
type UnitQuantityAnomaliesReads struct {
	client *Client
}

// UnitQuantityAnomaliesReads returns the indicator's read adapter.
func (c *Client) UnitQuantityAnomaliesReads() *UnitQuantityAnomaliesReads {
	return &UnitQuantityAnomaliesReads{client: c}
}

// unitQuantityAnomaliesSortable maps the API's sort fields to table columns.
var unitQuantityAnomaliesSortable = map[string]string{
	"ID":                   "id",
	"REF_ENSTRU_CODE":      "ref_enstru_code",
	"QUANTITY":             "quantity",
	"UNIT_PRICE":           "unit_price",
	"GROUP_AVG_UNIT_PRICE": "group_avg_unit_price",
	"ZSCORE":               "zscore",
	"GROUP_SIZE":           "group_size",
	"YEAR":                 "year",
	"REGION":               "region_id",
}

// ListUnitQuantity returns one page of anomalies, the farthest from its
// group's mean first unless the filter sorts otherwise, with the number of
// anomalies matching the filter.
func (r *UnitQuantityAnomaliesReads) ListUnitQuantity(
	ctx context.Context,
	filter indicator.RiskListFilter,
) ([]indicator.UnitQuantityAnomaly, int64, error) {
	where, matches := unitQuantityAnomaliesClauses(filter)
	if !matches {
		return []indicator.UnitQuantityAnomaly{}, 0, nil
	}
	rows, total, err := r.client.seasonalRiskPage(ctx, unitQuantityAnomaliesTable, filter, where, unitQuantityAnomaliesOrder(filter))
	if err != nil {
		return nil, 0, err
	}
	anomalies, err := unitQuantityAnomaliesOf(rows)
	if err != nil {
		return nil, 0, err
	}
	return anomalies, total, nil
}

// StreamUnitQuantity reads every anomaly the filter matches, in the order of
// ListUnitQuantity, in one pass, and hands them on in batches of up to size.
// Limit and Offset do not apply.
func (r *UnitQuantityAnomaliesReads) StreamUnitQuantity(
	ctx context.Context,
	filter indicator.RiskListFilter,
	size int,
	yield func([]indicator.UnitQuantityAnomaly) error,
) error {
	where, matches := unitQuantityAnomaliesClauses(filter)
	if !matches {
		return nil
	}
	return r.client.seasonalRiskStream(ctx, unitQuantityAnomaliesTable, filter, where, unitQuantityAnomaliesOrder(filter), size,
		func(rows []record) error {
			anomalies, err := unitQuantityAnomaliesOf(rows)
			if err != nil {
				return err
			}
			return yield(anomalies)
		})
}

func unitQuantityAnomaliesOrder(filter indicator.RiskListFilter) []*analyticsv1.Order {
	return seasonalRiskOrder(filter, unitQuantityAnomaliesSortable, order("zscore_abs", true), order("id", false))
}

func unitQuantityAnomaliesOf(rows []record) ([]indicator.UnitQuantityAnomaly, error) {
	anomalies := make([]indicator.UnitQuantityAnomaly, 0, len(rows))
	for _, row := range rows {
		anomaly, err := unitQuantityAnomaliesAnomaly(row)
		if err != nil {
			return nil, err
		}
		anomalies = append(anomalies, anomaly)
	}
	return anomalies, nil
}

// GetUnitQuantityComparison returns an anomaly, one page of the items its
// price was compared with, and the number of those items the caller may see,
// the anomalous item included. The anomalous item comes first and the others
// follow from the highest unit price down; page counts from one.
//
// A nil regionIDs allows every region. The comparison group spans the
// country, and a caller restricted to some regions sees and counts the items
// of those regions only.
func (r *UnitQuantityAnomaliesReads) GetUnitQuantityComparison(
	ctx context.Context,
	anomalyID int64,
	page, limit int32,
	regionIDs []int32,
) (indicator.UnitQuantityAnomaly, []indicator.UnitQuantityComparisonPosition, int64, error) {
	fail := func(err error) (
		indicator.UnitQuantityAnomaly, []indicator.UnitQuantityComparisonPosition, int64, error,
	) {
		return indicator.UnitQuantityAnomaly{}, nil, 0, err
	}
	notFound := fmt.Errorf("analytics: unit quantity anomaly %d: %w", anomalyID, indicator.ErrRiskIndicatorNotFound)

	// An empty list that is not nil allows no region at all, unlike the empty
	// list of a filter.
	if regionIDs != nil && len(regionIDs) == 0 {
		return fail(notFound)
	}
	scope := seasonalRiskScope(regionIDs)
	in := analyticsv1.Operator_OPERATOR_IN

	found, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table: unitQuantityAnomaliesTable,
		Scope: scope,
		Where: []*analyticsv1.Clause{anyOf(condition("id", in, integerValues([]int64{anomalyID})...))},
		Page:  &analyticsv1.Page{Limit: 1},
	})
	if err != nil {
		return fail(err)
	}
	if len(found.records) == 0 {
		return fail(notFound)
	}
	anomaly, err := unitQuantityAnomaliesAnomaly(found.records[0])
	if err != nil {
		return fail(err)
	}

	group := []*analyticsv1.Clause{
		anyOf(condition("ref_enstru_code", in, textValues(anomaly.RefEnstruCode)...)),
		anyOf(condition("ref_units_code", in, textValues(anomaly.RefUnitsCode)...)),
		anyOf(condition("year", in, integerValues([]int32{anomaly.Year})...)),
	}
	// The stored group size counts the whole country, which is what a caller
	// of every region sees.
	total := int64(anomaly.GroupSize)
	if regionIDs != nil {
		total, err = r.client.count(ctx, unitQuantityAnomaliesItemsTable, scope, group)
		if err != nil {
			return fail(err)
		}
	}

	// The anomaly's row repeats every column of its item in the comparison
	// table, so it is the anomalous position without another read.
	target := unitQuantityAnomaliesPosition(found.records[0])
	target.Suspicious = true
	positions, err := r.comparisonPage(ctx, scope, group, target, (int64(page)-1)*int64(limit), int64(limit))
	if err != nil {
		return fail(err)
	}
	return anomaly, positions, total, nil
}

// comparisonPage returns the positions from offset on, at most limit of them,
// of the sequence that starts with target and continues with the other items
// of its group from the highest unit price down.
//
// The reader cannot leave out one row by its two-column key, so the group is
// read in that order with target wherever its price puts it, and target is
// taken out here. Position i of the sequence, for i of one or more, is row
// i-1 of the group when that row comes before target and row i otherwise. The
// window read is therefore the limit+1 rows from offset-1, which holds the
// page whether target comes before the window, inside it, or after it.
func (r *UnitQuantityAnomaliesReads) comparisonPage(
	ctx context.Context,
	scope *analyticsv1.Scope,
	group []*analyticsv1.Clause,
	target indicator.UnitQuantityComparisonPosition,
	offset, limit int64,
) ([]indicator.UnitQuantityComparisonPosition, error) {
	offset = max(offset, 0)
	if limit <= 0 {
		return []indicator.UnitQuantityComparisonPosition{}, nil
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: unitQuantityAnomaliesItemsTable,
		Scope: scope,
		Where: group,
		OrderBy: []*analyticsv1.Order{
			order("unit_price", true), order("contract_plan_id", false), order("contract_id", false),
		},
		Page: &analyticsv1.Page{Limit: uint32(limit + 1), Offset: uint64(max(offset-1, 0))},
	})
	if err != nil {
		return nil, err
	}

	positions := make([]indicator.UnitQuantityComparisonPosition, 0, len(rows)+1)
	if offset == 0 {
		positions = append(positions, target)
	}
	targetInWindow := false
	for _, row := range rows {
		position := unitQuantityAnomaliesPosition(row)
		if position.ContractID == target.ContractID && position.ContractPlanID == target.ContractPlanID {
			targetInWindow = true
			continue
		}
		positions = append(positions, position)
	}
	// With target before the window, the window's first row belongs to the
	// previous page.
	if offset > 0 && !targetInWindow && len(positions) > 0 && unitQuantityAnomaliesPrecedes(target, positions[0]) {
		positions = positions[1:]
	}
	return positions[:min(int64(len(positions)), limit)], nil
}

// unitQuantityAnomaliesPrecedes reports whether a comes before b in the order
// of a comparison: the highest unit price first, then by item and contract.
func unitQuantityAnomaliesPrecedes(a, b indicator.UnitQuantityComparisonPosition) bool {
	if a.UnitPrice != b.UnitPrice {
		return a.UnitPrice > b.UnitPrice
	}
	if a.ContractPlanID != b.ContractPlanID {
		return a.ContractPlanID < b.ContractPlanID
	}
	return a.ContractID < b.ContractID
}

// ListYears returns the financial years that have anomalies, newest first.
// The indicator name of the port is not used: the adapter serves one
// indicator.
func (r *UnitQuantityAnomaliesReads) ListYears(ctx context.Context, _ string) ([]int32, error) {
	return r.client.availableYears(ctx, unitQuantityAnomaliesTable)
}

// ListTradeMethods returns the trade method names present in the indicator,
// in alphabetical order.
func (r *UnitQuantityAnomaliesReads) ListTradeMethods(ctx context.Context, _ string) ([]string, error) {
	return r.client.seasonalRiskTradeMethods(ctx, unitQuantityAnomaliesTable)
}

// LastUpdated returns when the build serving the indicator was published, or
// nil when nothing has been published yet.
func (r *UnitQuantityAnomaliesReads) LastUpdated(ctx context.Context, _ string) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// unitQuantityAnomaliesClauses converts the filter. It reports false when the
// filter cannot match any anomaly, so that no query is needed.
func unitQuantityAnomaliesClauses(filter indicator.RiskListFilter) ([]*analyticsv1.Clause, bool) {
	clauses, matches := seasonalRiskItemClauses(filter)
	if !matches {
		return nil, false
	}

	// The number searched for is an anomaly's identifier or a contract's:
	// exactly, when the API could read the text as a number, and by its
	// first digits. The API sends both forms of the same input.
	in := analyticsv1.Operator_OPERATOR_IN
	if filter.IDSearchID != nil {
		exact := integerValues([]int64{*filter.IDSearchID})
		clauses = append(clauses, anyOf(condition("id", in, exact...), condition("contract_id", in, exact...)))
	}
	if search, ok := seasonalRiskText(filter.IDSearch); ok {
		clauses = append(clauses, seasonalRiskIDPrefix(search, "id", "contract_id"))
	}
	return clauses, true
}

// unitQuantityAnomaliesAnomaly maps one row. Its evidence is the anomalous
// item itself, as PostgreSQL stored it.
func unitQuantityAnomaliesAnomaly(row record) (indicator.UnitQuantityAnomaly, error) {
	contractID, contractPlanID := row.integer("contract_id"), row.integer("contract_plan_id")
	evidence, err := json.Marshal(seasonalRiskPlanEvidence{
		ContractID:     contractID,
		ContractPlanID: contractPlanID,
		RefEnstruCode:  row.text("ref_enstru_code"),
		RefEnstruName:  row.text("ref_enstru_name"),
		RefUnitsCode:   row.text("ref_units_code"),
		PlanPrice:      row.number("unit_price"),
		PlanQuantity:   row.number("quantity"),
		PlanSum:        row.number("amount"),
	})
	if err != nil {
		return indicator.UnitQuantityAnomaly{},
			fmt.Errorf("analytics: unit quantity anomaly of contract %d evidence: %w", contractID, err)
	}
	return indicator.UnitQuantityAnomaly{
		ID:                   row.integer("id"),
		Evidence:             evidence,
		ContractID:           contractID,
		ContractPlanID:       contractPlanID,
		Customer:             seasonalRiskCompany(row, "customer_bin", "customer_name"),
		Supplier:             seasonalRiskCompany(row, "supplier_bin", "supplier_name"),
		Year:                 int32(row.integer("year")),
		RegionID:             int32(row.integer("region_id")),
		RefEnstruCode:        row.text("ref_enstru_code"),
		RefEnstruName:        seasonalRiskName(row, "ref_enstru_name"),
		RefUnitsCode:         row.text("ref_units_code"),
		Quantity:             row.number("quantity"),
		Amount:               row.number("amount"),
		UnitPrice:            row.number("unit_price"),
		GroupAvgUnitPrice:    row.number("group_avg_unit_price"),
		GroupStddevUnitPrice: row.number("group_stddev_unit_price"),
		Zscore:               row.number("zscore"),
		GroupSize:            int32(row.integer("group_size")),
	}, nil
}

// unitQuantityAnomaliesPosition maps one compared item. Both tables of the
// indicator have its columns.
func unitQuantityAnomaliesPosition(row record) indicator.UnitQuantityComparisonPosition {
	return indicator.UnitQuantityComparisonPosition{
		ContractID:     row.integer("contract_id"),
		ContractPlanID: row.integer("contract_plan_id"),
		Customer:       seasonalRiskCompany(row, "customer_bin", "customer_name"),
		Supplier:       seasonalRiskCompany(row, "supplier_bin", "supplier_name"),
		RegionID:       int32(row.integer("region_id")),
		Year:           int32(row.integer("year")),
		RefEnstruCode:  row.text("ref_enstru_code"),
		RefEnstruName:  row.text("ref_enstru_name"),
		RefUnitsCode:   row.text("ref_units_code"),
		Quantity:       row.number("quantity"),
		Amount:         row.number("amount"),
		UnitPrice:      row.number("unit_price"),
	}
}

package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	seasonalYearEndSpikeTable         = "seasonal_year_end_spike"
	seasonalYearEndSpikePaymentsTable = "seasonal_year_end_spike_payments"
)

// SeasonalYearEndSpikeReads serves the seasonal year-end spike indicator's
// reads from the published analytics build.
type SeasonalYearEndSpikeReads struct {
	client *Client
}

// SeasonalYearEndSpikeReads returns the indicator's read adapter.
func (c *Client) SeasonalYearEndSpikeReads() *SeasonalYearEndSpikeReads {
	return &SeasonalYearEndSpikeReads{client: c}
}

// seasonalYearEndSpikeSortable maps the API's sort fields to table columns.
// SPIKE_MONTH is left out: the month is December on every row, so sorting by
// it leaves the default order.
var seasonalYearEndSpikeSortable = map[string]string{
	"ID":                "id",
	"SPIKE_MONTH_SUM":   "december_sum",
	"AVERAGE_MONTH_SUM": "average_month_sum",
	"SPIKE_RATIO":       "december_share",
	"CONTRACT_COUNT":    "contract_count",
	"YEAR":              "year",
	"REGION":            "region_id",
}

// ListSeasonal returns one page of groups, the largest December share first
// unless the filter sorts otherwise, with the number of groups matching the
// filter. Each group carries its contracts and their payments as evidence.
func (r *SeasonalYearEndSpikeReads) ListSeasonal(
	ctx context.Context,
	filter indicator.RiskListFilter,
) ([]indicator.SeasonalYearEndSpikeRecord, int64, error) {
	where, matches := seasonalYearEndSpikeClauses(filter)
	if !matches {
		return []indicator.SeasonalYearEndSpikeRecord{}, 0, nil
	}
	rows, total, err := r.client.seasonalRiskPage(ctx, seasonalYearEndSpikeTable, filter, where, seasonalYearEndSpikeOrder(filter))
	if err != nil {
		return nil, 0, err
	}
	records, err := r.records(ctx, filter, rows)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

// StreamSeasonal reads every group the filter matches, in the order of
// ListSeasonal, in one pass, and hands the groups on in batches of up to size
// with their evidence. Limit and Offset do not apply.
func (r *SeasonalYearEndSpikeReads) StreamSeasonal(
	ctx context.Context,
	filter indicator.RiskListFilter,
	size int,
	yield func([]indicator.SeasonalYearEndSpikeRecord) error,
) error {
	where, matches := seasonalYearEndSpikeClauses(filter)
	if !matches {
		return nil
	}
	return r.client.seasonalRiskStream(ctx, seasonalYearEndSpikeTable, filter, where, seasonalYearEndSpikeOrder(filter), size,
		func(rows []record) error {
			records, err := r.records(ctx, filter, rows)
			if err != nil {
				return err
			}
			return yield(records)
		})
}

func seasonalYearEndSpikeOrder(filter indicator.RiskListFilter) []*analyticsv1.Order {
	return seasonalRiskOrder(filter, seasonalYearEndSpikeSortable,
		order("december_share", true), order("december_sum", true), order("id", false))
}

// records maps rows to groups with the contracts and payments of each.
func (r *SeasonalYearEndSpikeReads) records(
	ctx context.Context,
	filter indicator.RiskListFilter,
	rows []record,
) ([]indicator.SeasonalYearEndSpikeRecord, error) {
	keys := make([]string, 0, len(rows))
	for _, row := range rows {
		keys = append(keys, row.text("evidence_key"))
	}
	contracts, err := r.contracts(ctx, seasonalRiskScope(filter.RegionIDs), keys)
	if err != nil {
		return nil, err
	}

	records := make([]indicator.SeasonalYearEndSpikeRecord, 0, len(rows))
	for _, row := range rows {
		key := row.text("evidence_key")
		evidence, marshalErr := seasonalRiskJSON(contracts[key])
		if marshalErr != nil {
			return nil, fmt.Errorf("analytics: seasonal year-end spike %s evidence: %w", key, marshalErr)
		}
		records = append(records, indicator.SeasonalYearEndSpikeRecord{
			ID:            row.integer("id"),
			Evidence:      evidence,
			Customer:      seasonalRiskCompany(row, "customer_bin", "customer_name"),
			Supplier:      seasonalRiskCompany(row, "supplier_bin", "supplier_name"),
			Year:          int32(row.integer("year")),
			RegionID:      int32(row.integer("region_id")),
			TotalSum:      row.number("total_sum"),
			DecemberSum:   row.number("december_sum"),
			DecemberShare: row.number("december_share"),
			ContractCount: int32(row.integer("contract_count")),
		})
	}
	return records, nil
}

// ListYears returns the calendar years that have groups, newest first. The
// indicator name of the port is not used: the adapter serves one indicator.
func (r *SeasonalYearEndSpikeReads) ListYears(ctx context.Context, _ string) ([]int32, error) {
	return r.client.availableYears(ctx, seasonalYearEndSpikeTable)
}

// ListTradeMethods returns the trade method names present in the indicator,
// in alphabetical order.
func (r *SeasonalYearEndSpikeReads) ListTradeMethods(ctx context.Context, _ string) ([]string, error) {
	return r.client.seasonalRiskTradeMethods(ctx, seasonalYearEndSpikeTable)
}

// LastUpdated returns when the build serving the indicator was published, or
// nil when nothing has been published yet.
func (r *SeasonalYearEndSpikeReads) LastUpdated(ctx context.Context, _ string) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// seasonalYearEndSpikeClauses converts the filter. It reports false when the
// filter cannot match any group, so that no query is needed.
func seasonalYearEndSpikeClauses(filter indicator.RiskListFilter) ([]*analyticsv1.Clause, bool) {
	// Every group is a December spike, so a month filter keeps all groups or
	// none.
	if len(filter.Months) > 0 && !slices.Contains(filter.Months, 12) {
		return nil, false
	}
	clauses := seasonalRiskClauses(filter)

	if search, ok := seasonalRiskText(filter.IDSearch); ok {
		clauses = append(clauses, seasonalRiskIDPrefix(search, "id"))
	}
	if search, ok := seasonalRiskText(filter.ContractID); ok {
		contractID, isID := seasonalRiskInteger(search)
		if !isID {
			return nil, false
		}
		clauses = append(clauses,
			anyOf(condition("contract_ids", analyticsv1.Operator_OPERATOR_HAS_ANY, integerValues([]int64{contractID})...)))
	}
	if search, ok := seasonalRiskText(filter.TenderID); ok {
		clauses = append(clauses,
			seasonalRiskTender(search, "trd_buy_number_annos", "trd_buy_ids", analyticsv1.Operator_OPERATOR_HAS_ANY))
	}
	return clauses, true
}

// seasonalYearEndSpikeContract is one contract of a group's evidence, in the
// shape PostgreSQL stored as JSON and the API layer decodes.
type seasonalYearEndSpikeContract struct {
	ContractID        int64                         `json:"contract_id"`
	ContractNumberSys string                        `json:"contract_number_sys"`
	PaymentSum        float64                       `json:"payment_sum"`
	Payments          []seasonalYearEndSpikePayment `json:"payments"`
}

type seasonalYearEndSpikePayment struct {
	Sum  float64 `json:"sum"`
	Date string  `json:"date"`
}

// contracts returns the contracts of the given groups by evidence key, in
// contract order, each with its payments in date order.
//
// The payments of a page of groups can exceed one page of a query, so the
// table is read as an export stream.
func (r *SeasonalYearEndSpikeReads) contracts(
	ctx context.Context,
	scope *analyticsv1.Scope,
	keys []string,
) (map[string][]seasonalYearEndSpikeContract, error) {
	contracts := make(map[string][]seasonalYearEndSpikeContract, len(keys))
	if len(keys) == 0 {
		return contracts, nil
	}
	err := r.client.export(ctx, &analyticsv1.ExportRequest{
		Table:   seasonalYearEndSpikePaymentsTable,
		Scope:   scope,
		Where:   []*analyticsv1.Clause{anyOf(condition("evidence_key", analyticsv1.Operator_OPERATOR_IN, textValues(keys...)...))},
		OrderBy: []*analyticsv1.Order{order("evidence_key", false), order("contract_id", false), order("pay_date", false)},
		Columns: []string{
			"evidence_key", "contract_id", "contract_number_sys", "contract_payment_sum", "pay_date", "pay_sum",
		},
	}, func(row record) error {
		key, contractID := row.text("evidence_key"), row.integer("contract_id")
		group := contracts[key]
		if len(group) == 0 || group[len(group)-1].ContractID != contractID {
			group = append(group, seasonalYearEndSpikeContract{
				ContractID:        contractID,
				ContractNumberSys: row.text("contract_number_sys"),
				PaymentSum:        row.number("contract_payment_sum"),
			})
		}
		payment := seasonalYearEndSpikePayment{Sum: row.number("pay_sum")}
		if paidAt := row.time("pay_date"); paidAt != nil {
			// The instant with Kazakhstan's offset, so a client that shows
			// its date shows the calendar date the payment counted for.
			payment.Date = paidAt.In(calendarZone).Format(time.RFC3339)
		}
		last := &group[len(group)-1]
		last.Payments = append(last.Payments, payment)
		contracts[key] = group
		return nil
	})
	if err != nil {
		return nil, err
	}
	return contracts, nil
}

// The helpers below are shared by the adapters of the indicators listed with
// a RiskListFilter: this one, duplicate plan costs, and unit quantity
// anomalies.

// seasonalRiskScope converts the regions of a risk list filter to a scope.
// The API has already reduced them to what the authenticated user may read;
// an empty list means the user may read every region.
func seasonalRiskScope(regionIDs []int32) *analyticsv1.Scope {
	return scopeOf(region.FromInt32s(regionIDs))
}

// seasonalRiskText returns a search text of the filter. A missing or empty
// text is no search.
func seasonalRiskText(text *string) (string, bool) {
	if text == nil || *text == "" {
		return "", false
	}
	return *text, true
}

// seasonalRiskInteger reads a search text as an identifier. Only the plain
// decimal form counts, because PostgreSQL compared the text of the number.
func seasonalRiskInteger(text string) (int64, bool) {
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil || strconv.FormatInt(value, 10) != text {
		return 0, false
	}
	return value, true
}

// seasonalRiskClauses converts the part of the filter every risk list shares.
// The table must have the columns year, fakt_trade_name, customer_bin,
// customer_name, supplier_bin, and supplier_name. Regions are not conditions:
// they travel in the scope.
func seasonalRiskClauses(filter indicator.RiskListFilter) []*analyticsv1.Clause {
	in, contains := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS
	var clauses []*analyticsv1.Clause

	if len(filter.Years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(filter.Years)...)))
	}
	if len(filter.TradeMethods) > 0 {
		clauses = append(clauses, anyOf(condition("fakt_trade_name", in, textValues(filter.TradeMethods...)...)))
	}
	// A party is searched by the BIN when one is given and by the free text
	// otherwise; either is looked for in both the BIN and the name.
	parties := []struct {
		bin, text         *string
		binColumn, column string
	}{
		{filter.CustomerBIN, filter.CustomerSearch, "customer_bin", "customer_name"},
		{filter.SupplierBIN, filter.SupplierSearch, "supplier_bin", "supplier_name"},
	}
	for _, party := range parties {
		search, ok := seasonalRiskText(party.bin)
		if !ok {
			search, ok = seasonalRiskText(party.text)
		}
		if ok {
			clauses = append(clauses, anyOf(
				condition(party.binColumn, contains, textValues(search)...),
				condition(party.column, contains, textValues(search)...),
			))
		}
	}
	return clauses
}

// seasonalRiskItemClauses converts the filter of a risk list whose rows each
// belong to one contract and one catalogue code: the shared part, then the
// month of the contract, the catalogue code, the contract, and the tender.
// The table must also have the columns contract_date, ref_enstru_code,
// contract_id, trd_buy_id, and trd_buy_number_anno. It reports false when the
// filter cannot match any row.
func seasonalRiskItemClauses(filter indicator.RiskListFilter) ([]*analyticsv1.Clause, bool) {
	clauses := seasonalRiskClauses(filter)
	if len(filter.Months) > 0 {
		clauses = append(clauses,
			anyOf(condition("contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(filter.Months)...)))
	}
	if code, ok := seasonalRiskText(filter.TruCode); ok {
		clauses = append(clauses,
			anyOf(condition("ref_enstru_code", analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues(code)...)))
	}
	if search, ok := seasonalRiskText(filter.ContractID); ok {
		contractID, isID := seasonalRiskInteger(search)
		if !isID {
			return nil, false
		}
		clauses = append(clauses,
			anyOf(condition("contract_id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{contractID})...)))
	}
	if search, ok := seasonalRiskText(filter.TenderID); ok {
		clauses = append(clauses,
			seasonalRiskTender(search, "trd_buy_number_anno", "trd_buy_id", analyticsv1.Operator_OPERATOR_IN))
	}
	return clauses, true
}

// seasonalRiskTender matches a tender by a prefix of its announcement number
// or, when the text is a number, by its exact identifier. idOperator is the
// exact match of the identifier column: IN for a scalar, HAS_ANY for a list.
func seasonalRiskTender(text, announcementColumn, idColumn string, idOperator analyticsv1.Operator) *analyticsv1.Clause {
	alternatives := []*analyticsv1.Condition{
		condition(announcementColumn, analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues(text)...),
	}
	if tenderID, ok := seasonalRiskInteger(text); ok {
		alternatives = append(alternatives, condition(idColumn, idOperator, integerValues([]int64{tenderID})...))
	}
	return anyOf(alternatives...)
}

// seasonalRiskIDPrefix matches rows whose identifier, written in decimal,
// starts with the text in one of the columns.
func seasonalRiskIDPrefix(text string, columns ...string) *analyticsv1.Clause {
	alternatives := make([]*analyticsv1.Condition, 0, len(columns))
	for _, column := range columns {
		alternatives = append(alternatives,
			condition(column, analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues(text)...))
	}
	return anyOf(alternatives...)
}

// seasonalRiskOrder returns the order of a risk list: the column of the
// filter's sort field, when the table can sort by it, and then the default
// order, which ends with the identifier so that pages are stable.
func seasonalRiskOrder(
	filter indicator.RiskListFilter,
	sortable map[string]string,
	defaults ...*analyticsv1.Order,
) []*analyticsv1.Order {
	var orders []*analyticsv1.Order
	if filter.SortField != nil && filter.SortAsc != nil {
		if column, ok := sortable[*filter.SortField]; ok {
			orders = append(orders, order(column, !*filter.SortAsc))
		}
	}
	for _, fallback := range defaults {
		if !slices.ContainsFunc(orders, func(chosen *analyticsv1.Order) bool {
			return chosen.GetColumn() == fallback.GetColumn()
		}) {
			orders = append(orders, fallback)
		}
	}
	return orders
}

// seasonalRiskPage reads the page of a risk list the filter asks for and
// counts the rows matching across all pages.
func (c *Client) seasonalRiskPage(
	ctx context.Context,
	table string,
	filter indicator.RiskListFilter,
	where []*analyticsv1.Clause,
	orderBy []*analyticsv1.Order,
) ([]record, int64, error) {
	scope := seasonalRiskScope(filter.RegionIDs)
	pageLimit := max(filter.Limit, 0)
	pageOffset := uint64(max(filter.Offset, 0))
	if pageLimit > 0 && pageLimit <= maxPageSize {
		page, err := c.query(ctx, &analyticsv1.QueryRequest{
			Table:     table,
			Scope:     scope,
			Where:     where,
			OrderBy:   orderBy,
			Page:      &analyticsv1.Page{Limit: uint32(pageLimit), Offset: pageOffset},
			WithTotal: true,
		})
		if err != nil {
			return nil, 0, err
		}
		return page.records, int64(page.total), nil
	}
	var (
		total int64
		rows  []record
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		total, err = c.count(gctx, table, scope, where)
		return err
	})
	g.Go(func() error {
		var err error
		rows, err = c.queryRows(gctx, &analyticsv1.QueryRequest{
			Table:   table,
			Scope:   scope,
			Where:   where,
			OrderBy: orderBy,
			Page:    &analyticsv1.Page{Limit: uint32(pageLimit), Offset: pageOffset},
		})
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// seasonalRiskStream reads every row of a risk table matching where, in the
// given order, in one export stream, in batches of up to size.
func (c *Client) seasonalRiskStream(
	ctx context.Context,
	table string,
	filter indicator.RiskListFilter,
	where []*analyticsv1.Clause,
	orderBy []*analyticsv1.Order,
	size int,
	each func([]record) error,
) error {
	return c.exportBatches(ctx, &analyticsv1.ExportRequest{
		Table:   table,
		Scope:   seasonalRiskScope(filter.RegionIDs),
		Where:   where,
		OrderBy: orderBy,
	}, size, each)
}

// seasonalRiskTradeMethods returns the trade method names present in a
// table, in alphabetical order, without blank ones.
func (c *Client) seasonalRiskTradeMethods(ctx context.Context, table string) ([]string, error) {
	rows, err := c.distinct(ctx, table, "fakt_trade_name", false)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		if name := row.text("fakt_trade_name"); strings.TrimSpace(name) != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// seasonalRiskCompany maps a party of a row. The analytics service stores the Russian short
// name only; the other names stay empty.
func seasonalRiskCompany(row record, binColumn, nameColumn string) indicator.CompanyIdentity {
	return indicator.CompanyIdentity{BIN: row.text(binColumn), Name: row.text(nameColumn)}
}

// seasonalRiskName returns a catalogue name column as the optional text the
// domain model carries: nil only when the row has no value.
func seasonalRiskName(row record, column string) *string {
	if !row.has(column) {
		return nil
	}
	name := row.text(column)
	return &name
}

// seasonalRiskJSON encodes the evidence of a row as the JSON the API layer
// decodes. A row without evidence gets an empty list, as PostgreSQL stored.
func seasonalRiskJSON[T any](items []T) ([]byte, error) {
	if items == nil {
		items = []T{}
	}
	return json.Marshal(items)
}

// seasonalRiskPlanEvidence is one planned item of a row's evidence, in the
// shape PostgreSQL stored as JSON and the API layer decodes.
type seasonalRiskPlanEvidence struct {
	ContractID            int64   `json:"contract_id"`
	ContractPlanID        int64   `json:"contract_plan_id"`
	RefEnstruCode         string  `json:"ref_enstru_code"`
	RefEnstruName         string  `json:"ref_enstru_name"`
	RefUnitsCode          string  `json:"ref_units_code"`
	NormalizedDescription string  `json:"normalized_description,omitempty"`
	PlanPrice             float64 `json:"plan_price"`
	PlanQuantity          float64 `json:"plan_quantity"`
	PlanSum               float64 `json:"plan_sum"`
}

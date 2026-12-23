package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// RoadmapSignalReads serves the reads of the five roadmap indicators from the
// published analytics build: direct-award concentration, repeated need,
// multi-supplier fragmentation, payment without act, and shared supplier
// contacts.
type RoadmapSignalReads struct {
	client *Client
}

// RoadmapSignalReads returns the roadmap indicators' read adapter.
func (c *Client) RoadmapSignalReads() *RoadmapSignalReads {
	return &RoadmapSignalReads{client: c}
}

// roadmapSignalSource describes how one indicator's table answers the filter
// the roadmap indicators share.
type roadmapSignalSource struct {
	table string
	// year is the financial-year column.
	year string
	// id is the integer column that identifies a signal to the API.
	id string
	// truCode is the subject-code column. It is empty for an indicator
	// without a subject, for which a code filter matches nothing.
	truCode string
	// customer says whether a signal has a customer. Without one a customer
	// search matches nothing.
	customer bool
	// supplierBIN and supplierName are text columns or lists of texts.
	supplierBIN, supplierName string
	// tradeMethod is the procurement-method column: a text, or a list when
	// methodMonths is set. It is empty for an indicator that does not record
	// the method, for which a method filter matches nothing.
	tradeMethod string
	// perContract marks a table with one contract per row, which has the
	// columns contract_id, contract_date, trd_buy_id, and
	// trd_buy_number_anno. Other tables have the lists contract_ids,
	// trd_buy_ids, and trd_buy_number_annos, and months.
	perContract bool
	// months is the list of the months in which the contracts were created.
	months string
	// methodMonths is the list of "month|method" pairs of the contracts, for
	// a filter on both at once.
	methodMonths string
	// amount, share, and count are the columns the API's AMOUNT, SHARE, and
	// COUNT sort fields order by; empty when the indicator has no such value.
	amount, share, count string
	// spansRegions tells that a row can name contracts of other regions than
	// the one it is read by; see visible.
	spansRegions bool
	// describe fills what is specific to the indicator.
	describe func(row record, signal *indicatormodel.RoadmapSignal)
}

var roadmapSignalSources = map[string]roadmapSignalSource{
	indicatormodel.KeyDirectAwardConcentration: {
		// Rows can span regions: The analytics service applies the scope to region_ids.
		table: "direct_award_concentration", year: "fin_year", id: "id", spansRegions: true,
		truCode: "ref_enstru_prefix", customer: true,
		supplierBIN: "supplier_bin", supplierName: "supplier_name",
		months: "contract_months",
		amount: "direct_amount", share: "supplier_share", count: "direct_contract_count",
		describe: func(row record, signal *indicatormodel.RoadmapSignal) {
			signal.Suppliers = roadmapSignalSuppliers([]string{row.text("supplier_bin")}, []string{row.text("supplier_name")})
			signal.RefEnstruCode = row.text("ref_enstru_prefix")
			signal.AmountMetrics = roadmapSignalNumbers(row, "direct_amount", "category_direct_amount", "category_total_amount")
			signal.ShareMetrics = roadmapSignalNumbers(row, "supplier_share", "strict_direct_share")
			signal.CountMetrics = roadmapSignalIntegers(row, "supplier_contract_count", "direct_contract_count", "supplier_count")
		},
	},
	indicatormodel.KeyRepeatedNeed: {
		// A row has the region of its last contract; the earlier ones can be
		// of another.
		table: "repeated_need", year: "year", id: "id", spansRegions: true,
		truCode: "ref_enstru_code", customer: true,
		supplierBIN: "supplier_bins", supplierName: "supplier_names",
		months: "contract_months",
		amount: "allocated_sum", count: "contract_count",
		describe: func(row record, signal *indicatormodel.RoadmapSignal) {
			signal.Suppliers = roadmapSignalSuppliers(row.texts("supplier_bins"), row.texts("supplier_names"))
			signal.RefEnstruCode = row.text("ref_enstru_code")
			signal.RefEnstruName = row.text("normalized_description")
			signal.RefUnitsCode = row.text("ref_units_code")
			signal.AmountMetrics = roadmapSignalNumbers(row, "allocated_sum")
			signal.CountMetrics = roadmapSignalIntegers(row, "contract_count", "supplier_count")
		},
	},
	indicatormodel.KeyMultiSupplierFragmentation: {
		table: "multi_supplier_fragmentation", year: "year", id: "id",
		truCode: "ref_enstru_code", customer: true,
		supplierBIN: "supplier_bins", supplierName: "supplier_names",
		tradeMethod: "fakt_trade_name", months: "contract_months",
		amount: "total_sum", count: "contract_count",
		describe: func(row record, signal *indicatormodel.RoadmapSignal) {
			signal.Suppliers = roadmapSignalSuppliers(row.texts("supplier_bins"), row.texts("supplier_names"))
			signal.RefEnstruCode = row.text("ref_enstru_code")
			signal.RefEnstruName = row.text("ref_enstru_name")
			signal.RefUnitsCode = row.text("ref_units_code")
			signal.AmountMetrics = roadmapSignalNumbers(row, "total_sum", "avg_month_sum")
			signal.CountMetrics = roadmapSignalIntegers(row, "months_count", "contract_count", "supplier_count")
		},
	},
	indicatormodel.KeyPaymentWithoutAct: {
		table: "payment_without_act", year: "year", id: "contract_id",
		truCode: "ref_enstru_code", customer: true,
		supplierBIN: "supplier_bin", supplierName: "supplier_name",
		tradeMethod: "fakt_trade_name", perContract: true,
		amount: "contract_sum", share: "paid_share", count: "coverage_contract_count",
		describe: func(row record, signal *indicatormodel.RoadmapSignal) {
			signal.Suppliers = roadmapSignalSuppliers([]string{row.text("supplier_bin")}, []string{row.text("supplier_name")})
			signal.RefEnstruCode = row.text("ref_enstru_code")
			signal.RefEnstruName = row.text("ref_enstru_name")
			signal.RefUnitsCode = row.text("ref_units_code")
			signal.AmountMetrics = roadmapSignalNumbers(row, "contract_sum", "paid_sum")
			signal.ShareMetrics = roadmapSignalNumbers(row, "paid_share", "act_coverage")
			signal.CountMetrics = roadmapSignalIntegers(row, "coverage_contract_count", "coverage_act_contract_count", "enstru_code_count")
		},
	},
	indicatormodel.KeySharedSupplierContacts: {
		// One row per signal, year, and region. The dimensions repeat the
		// signal's columns and identifier, so the signals table itself is
		// not read.
		table: "shared_supplier_contact_dimensions", year: "year", id: "id",
		supplierBIN: "supplier_bins", supplierName: "supplier_names",
		tradeMethod: "trade_methods", months: "months", methodMonths: "method_months",
		count: "group_size",
		describe: func(row record, signal *indicatormodel.RoadmapSignal) {
			signal.Suppliers = roadmapSignalSuppliers(row.texts("supplier_bins"), row.texts("supplier_names"))
			signal.CountMetrics = map[string]int64{"supplier_count": row.integer("group_size")}
		},
	},
}

func roadmapSignalSourceOf(indicator string) (roadmapSignalSource, error) {
	source, ok := roadmapSignalSources[indicator]
	if !ok {
		return roadmapSignalSource{}, fmt.Errorf("analytics: unsupported roadmap indicator %q", indicator)
	}
	return source, nil
}

// ListRoadmapSignals returns one page of an indicator's signals and the
// number of signals matching the filter. A page holds at most what the analytics service
// returns in one query, which is also the API's largest page.
func (r *RoadmapSignalReads) ListRoadmapSignals(
	ctx context.Context,
	indicator string,
	filter indicatormodel.RiskListFilter,
) ([]indicatormodel.RoadmapSignal, int64, error) {
	source, err := roadmapSignalSourceOf(indicator)
	if err != nil {
		return nil, 0, err
	}
	request, matchable := source.request(filter)
	if !matchable {
		return []indicatormodel.RoadmapSignal{}, 0, nil
	}
	request.WithTotal = true
	client, err := source.reader(ctx, r.client, request.GetScope())
	if err != nil {
		return nil, 0, err
	}
	page, err := client.query(ctx, request)
	if err != nil {
		return nil, 0, err
	}
	signals, err := source.visible(ctx, client, request.GetScope(), source.signals(indicator, page.records))
	if err != nil {
		return nil, 0, err
	}
	return signals, int64(page.total), nil
}

// ListRoadmapExport returns one page of an indicator's signals as export
// rows. CalculatedAt stays empty, as it does when PostgreSQL serves the
// export.
func (r *RoadmapSignalReads) ListRoadmapExport(
	ctx context.Context,
	indicator string,
	filter indicatormodel.RiskListFilter,
) ([]indicatormodel.RoadmapExportRow, error) {
	source, err := roadmapSignalSourceOf(indicator)
	if err != nil {
		return nil, err
	}
	request, matchable := source.request(filter)
	if !matchable {
		return []indicatormodel.RoadmapExportRow{}, nil
	}
	// An export batch is larger than one analytics service page.
	client, err := source.reader(ctx, r.client, request.GetScope())
	if err != nil {
		return nil, err
	}
	rows, err := client.queryRows(ctx, request)
	if err != nil {
		return nil, err
	}
	signals, err := source.visible(ctx, client, request.GetScope(), source.signals(indicator, rows))
	if err != nil {
		return nil, err
	}
	return roadmapExportRows(indicator, signals)
}

// StreamRoadmapExport reads every signal of an indicator the filter matches,
// in the order of ListRoadmapExport, in one pass, and hands them on as export
// rows in batches of up to size. Limit and Offset do not apply.
func (r *RoadmapSignalReads) StreamRoadmapExport(
	ctx context.Context,
	indicator string,
	filter indicatormodel.RiskListFilter,
	size int,
	yield func([]indicatormodel.RoadmapExportRow) error,
) error {
	source, err := roadmapSignalSourceOf(indicator)
	if err != nil {
		return err
	}
	request, matchable := source.request(filter)
	if !matchable {
		return nil
	}
	client, err := source.reader(ctx, r.client, request.GetScope())
	if err != nil {
		return err
	}
	return client.exportBatches(ctx, &analyticsv1.ExportRequest{
		Table:   request.GetTable(),
		Scope:   request.GetScope(),
		Where:   request.GetWhere(),
		OrderBy: request.GetOrderBy(),
	}, size, func(rows []record) error {
		signals, readErr := source.visible(ctx, client, request.GetScope(), source.signals(indicator, rows))
		if readErr != nil {
			return readErr
		}
		items, encodeErr := roadmapExportRows(indicator, signals)
		if encodeErr != nil {
			return encodeErr
		}
		return yield(items)
	})
}

// roadmapExportRows encodes signals as export rows.
func roadmapExportRows(indicator string, signals []indicatormodel.RoadmapSignal) ([]indicatormodel.RoadmapExportRow, error) {
	items := make([]indicatormodel.RoadmapExportRow, 0, len(signals))
	for _, signal := range signals {
		evidence, marshalErr := json.Marshal(signal)
		if marshalErr != nil {
			return nil, fmt.Errorf("analytics: encode roadmap export row: %w", marshalErr)
		}
		var customerBIN string
		if signal.Customer != nil {
			customerBIN = signal.Customer.BIN
		}
		supplierBINs := make([]string, 0, len(signal.Suppliers))
		for _, supplier := range signal.Suppliers {
			supplierBINs = append(supplierBINs, supplier.BIN)
		}
		items = append(items, indicatormodel.RoadmapExportRow{
			ID:          signal.ID,
			EvidenceKey: fmt.Sprintf("%s:%d", indicator, signal.ID),
			Evidence:    string(evidence),
			CustomerBIN: customerBIN,
			SupplierBIN: strings.Join(supplierBINs, ", "),
			Year:        signal.Year,
			RegionID:    signal.RegionID,
		})
	}
	return items, nil
}

// ListYears returns the financial years in which an indicator has signals,
// newest first. Years are read across all regions, as PostgreSQL reads them:
// they describe which values exist, not which signals a user may see.
func (r *RoadmapSignalReads) ListYears(ctx context.Context, indicator string) ([]int32, error) {
	source, err := roadmapSignalSourceOf(indicator)
	if err != nil {
		return nil, err
	}
	rows, err := r.client.distinct(ctx, source.table, source.year, true)
	if err != nil {
		return nil, err
	}
	years := make([]int32, 0, len(rows))
	for _, row := range rows {
		if year := int32(row.integer(source.year)); year > 0 {
			years = append(years, year)
		}
	}
	return years, nil
}

// LastUpdated returns when the build serving the indicator was published, or
// nil when nothing has been published yet.
func (r *RoadmapSignalReads) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	if _, err := roadmapSignalSourceOf(indicator); err != nil {
		return nil, err
	}
	return r.client.publishedAt(ctx)
}

// request converts the filter to a query for the page it asks for. It
// reports false when the filter cannot match any signal of the indicator, so
// that nothing needs to be read.
func (s roadmapSignalSource) request(filter indicatormodel.RiskListFilter) (*analyticsv1.QueryRequest, bool) {
	where, matchable := s.clauses(filter)
	if !matchable {
		return nil, false
	}
	return &analyticsv1.QueryRequest{
		Table:   s.table,
		Scope:   roadmapSignalScope(filter.RegionIDs),
		Where:   where,
		OrderBy: s.order(filter),
		Page:    &analyticsv1.Page{Limit: uint32(max(filter.Limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	}, true
}

// roadmapSignalScope converts the regions of a filter to a scope. The API
// has already reduced them to what the authenticated user may read; an empty
// set means the user may read every region.
func roadmapSignalScope(regionIDs []int32) *analyticsv1.Scope {
	if len(regionIDs) == 0 {
		return allRegions()
	}
	return &analyticsv1.Scope{Regions: &analyticsv1.Scope_Allowed{Allowed: &analyticsv1.RegionList{RegionIds: regionIDs}}}
}

// clauses converts the filter. Regions are not conditions: they travel in
// the scope. It reports false when the filter cannot match any signal.
func (s roadmapSignalSource) clauses(filter indicatormodel.RiskListFilter) ([]*analyticsv1.Clause, bool) {
	in, contains, startsWith := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS, analyticsv1.Operator_OPERATOR_STARTS_WITH
	var clauses []*analyticsv1.Clause

	if len(filter.Years) > 0 {
		clauses = append(clauses, anyOf(condition(s.year, in, integerValues(filter.Years)...)))
	}

	if truCode := roadmapSignalText(filter.TruCode); truCode != "" {
		if s.truCode == "" {
			return nil, false
		}
		clauses = append(clauses, anyOf(condition(s.truCode, startsWith, textValues(truCode)...)))
	}

	// A BIN takes precedence over free text; both are matched against the
	// BIN and the name.
	if customer := roadmapSignalSearch(filter.CustomerBIN, filter.CustomerSearch); customer != "" {
		if !s.customer {
			return nil, false
		}
		clauses = append(clauses, anyOf(
			condition("customer_bin", contains, textValues(customer)...),
			condition("customer_name", contains, textValues(customer)...),
		))
	}
	if supplier := roadmapSignalSearch(filter.SupplierBIN, filter.SupplierSearch); supplier != "" {
		clauses = append(clauses, anyOf(
			condition(s.supplierBIN, contains, textValues(supplier)...),
			condition(s.supplierName, contains, textValues(supplier)...),
		))
	}

	if idSearch := roadmapSignalText(filter.IDSearch); idSearch != "" {
		clauses = append(clauses, anyOf(condition(s.id, startsWith, textValues(idSearch)...)))
	}

	if contractID := roadmapSignalText(filter.ContractID); contractID != "" {
		id, ok := roadmapSignalInteger(contractID)
		if !ok {
			return nil, false
		}
		clauses = append(clauses, anyOf(s.oneOf("contract_id", "contract_ids", integerValues([]int64{id}))))
	}

	if tenderID := roadmapSignalText(filter.TenderID); tenderID != "" {
		// A tender is matched by a prefix of its announcement number or, when
		// the text is a number, by its exact identifier.
		number := "trd_buy_number_annos"
		if s.perContract {
			number = "trd_buy_number_anno"
		}
		alternatives := []*analyticsv1.Condition{condition(number, startsWith, textValues(tenderID)...)}
		if id, ok := roadmapSignalInteger(tenderID); ok {
			alternatives = append(alternatives, s.oneOf("trd_buy_id", "trd_buy_ids", integerValues([]int64{id})))
		}
		clauses = append(clauses, anyOf(alternatives...))
	}

	methodClauses, matchable := s.methodAndMonthClauses(filter.TradeMethods, filter.Months)
	return append(clauses, methodClauses...), matchable
}

// methodAndMonthClauses converts the procurement-method and month filters.
func (s roadmapSignalSource) methodAndMonthClauses(methods []string, months []int32) ([]*analyticsv1.Clause, bool) {
	hasAny := analyticsv1.Operator_OPERATOR_HAS_ANY
	if len(methods) > 0 && s.tradeMethod == "" {
		return nil, false
	}
	if s.methodMonths != "" && len(methods) > 0 && len(months) > 0 {
		// One contract has to match both, so the pairs are matched, not the
		// two lists separately.
		pairs := make([]string, 0, len(methods)*len(months))
		for _, month := range months {
			for _, method := range methods {
				pairs = append(pairs, strconv.Itoa(int(month))+"|"+method)
			}
		}
		return []*analyticsv1.Clause{anyOf(condition(s.methodMonths, hasAny, textValues(pairs...)...))}, true
	}

	var clauses []*analyticsv1.Clause
	if len(methods) > 0 {
		operator := analyticsv1.Operator_OPERATOR_IN
		if s.methodMonths != "" {
			operator = hasAny
		}
		clauses = append(clauses, anyOf(condition(s.tradeMethod, operator, textValues(methods...)...)))
	}
	if len(months) > 0 {
		if s.perContract {
			clauses = append(clauses, anyOf(condition("contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(months)...)))
		} else {
			clauses = append(clauses, anyOf(condition(s.months, hasAny, integerValues(months)...)))
		}
	}
	return clauses, true
}

// oneOf matches the values exactly against the column of a table with one
// contract per row, or against the elements of the list of another table.
func (s roadmapSignalSource) oneOf(column, list string, values []*analyticsv1.Value) *analyticsv1.Condition {
	if s.perContract {
		return condition(column, analyticsv1.Operator_OPERATOR_IN, values...)
	}
	return condition(list, analyticsv1.Operator_OPERATOR_HAS_ANY, values...)
}

// order sorts by the field the filter asks for, then newest year, highest
// region, and highest identifier first, as PostgreSQL does. The analytics service appends
// the table's key, which makes pages stable.
func (s roadmapSignalSource) order(filter indicatormodel.RiskListFilter) []*analyticsv1.Order {
	var orders []*analyticsv1.Order
	sorted := ""
	if filter.SortField != nil && filter.SortAsc != nil {
		if sorted = s.sortColumn(*filter.SortField); sorted != "" {
			orders = append(orders, order(sorted, !*filter.SortAsc))
		}
	}
	for _, column := range []string{s.year, "region_id", s.id} {
		if column != sorted {
			orders = append(orders, order(column, true))
		}
	}
	return orders
}

// sortColumn maps one of the API's sort fields to a column, or to nothing
// when the indicator has no such value.
func (s roadmapSignalSource) sortColumn(field string) string {
	switch field {
	case "ID":
		return s.id
	case "YEAR":
		return s.year
	case "REGION":
		return "region_id"
	case "AMOUNT":
		return s.amount
	case "SHARE":
		return s.share
	case "COUNT":
		return s.count
	default:
		return ""
	}
}

func (s roadmapSignalSource) signals(indicator string, rows []record) []indicatormodel.RoadmapSignal {
	signals := make([]indicatormodel.RoadmapSignal, 0, len(rows))
	for _, row := range rows {
		signals = append(signals, s.signal(indicator, row))
	}
	return signals
}

// needsVisible reports whether signals read under the scope can name contracts
// outside it.
func (s roadmapSignalSource) needsVisible(scope *analyticsv1.Scope) bool {
	return s.spansRegions && !scope.GetAllRegions()
}

// reader returns the client to read signals with: one pinned to a build when
// visible will read the contracts of the same build.
func (s roadmapSignalSource) reader(ctx context.Context, client *Client, scope *analyticsv1.Scope) (*Client, error) {
	if !s.needsVisible(scope) {
		return client, nil
	}
	return client.consistent(ctx)
}

// visible leaves in each signal the contracts of the caller's regions and the
// suppliers of those contracts. The counts and sums stay those of the whole
// signal: they are what makes it one.
func (s roadmapSignalSource) visible(
	ctx context.Context,
	client *Client,
	scope *analyticsv1.Scope,
	signals []indicatormodel.RoadmapSignal,
) ([]indicatormodel.RoadmapSignal, error) {
	if !s.needsVisible(scope) {
		return signals, nil
	}
	var ids []int64
	for _, signal := range signals {
		ids = append(ids, signal.ContractIDs...)
	}
	supplierOf, err := client.contractSuppliers(ctx, scope, ids)
	if err != nil {
		return nil, err
	}
	for i := range signals {
		signal := &signals[i]
		suppliers := make(map[string]bool, len(signal.Suppliers))
		signal.ContractIDs = slices.DeleteFunc(signal.ContractIDs, func(id int64) bool {
			supplier, ok := supplierOf[id]
			suppliers[supplier] = suppliers[supplier] || ok
			return !ok
		})
		signal.Suppliers = slices.DeleteFunc(signal.Suppliers, func(supplier indicatormodel.CompanyIdentity) bool {
			return !suppliers[supplier.BIN]
		})
	}
	return signals, nil
}

// signal maps one row. Lists and metrics an indicator does not have are
// empty, not nil, as they are when PostgreSQL serves the signal; of a
// company only the Russian short name is known.
func (s roadmapSignalSource) signal(indicator string, row record) indicatormodel.RoadmapSignal {
	signal := indicatormodel.RoadmapSignal{
		Indicator:       indicator,
		ID:              row.integer(s.id),
		Year:            int32(row.integer(s.year)),
		RegionID:        int32(row.integer("region_id")),
		ContractPlanIDs: []int64{},
		AmountMetrics:   map[string]float64{},
		ShareMetrics:    map[string]float64{},
		CountMetrics:    map[string]int64{},
	}
	if bin := row.text("customer_bin"); s.customer && bin != "" {
		signal.Customer = &indicatormodel.CompanyIdentity{BIN: bin, Name: row.text("customer_name")}
	}
	if s.perContract {
		signal.ContractIDs = []int64{row.integer("contract_id")}
	} else {
		signal.ContractIDs = append([]int64{}, row.integers("contract_ids")...)
	}
	s.describe(row, &signal)
	return signal
}

// roadmapSignalInteger parses a number written the way a database prints
// it. PostgreSQL compares the text of identifiers, so "07" or "+7" does not
// match 7.
func roadmapSignalInteger(text string) (int64, bool) {
	value, err := strconv.ParseInt(text, 10, 64)
	return value, err == nil && strconv.FormatInt(value, 10) == text
}

func roadmapSignalText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// roadmapSignalSearch returns the BIN searched for or, without one, the free
// text.
func roadmapSignalSearch(bin, text *string) string {
	if value := roadmapSignalText(bin); value != "" {
		return value
	}
	return roadmapSignalText(text)
}

// roadmapSignalSuppliers pairs BINs with names, in BIN order. A supplier
// without a BIN is left out.
func roadmapSignalSuppliers(bins, names []string) []indicatormodel.CompanyIdentity {
	suppliers := make([]indicatormodel.CompanyIdentity, 0, len(bins))
	for position, bin := range bins {
		if bin == "" {
			continue
		}
		supplier := indicatormodel.CompanyIdentity{BIN: bin}
		if position < len(names) {
			supplier.Name = names[position]
		}
		suppliers = append(suppliers, supplier)
	}
	slices.SortStableFunc(suppliers, func(a, b indicatormodel.CompanyIdentity) int {
		return strings.Compare(a.BIN, b.BIN)
	})
	return suppliers
}

func roadmapSignalNumbers(row record, columns ...string) map[string]float64 {
	metrics := make(map[string]float64, len(columns))
	for _, column := range columns {
		metrics[column] = row.number(column)
	}
	return metrics
}

func roadmapSignalIntegers(row record, columns ...string) map[string]int64 {
	metrics := make(map[string]int64, len(columns))
	for _, column := range columns {
		metrics[column] = row.integer(column)
	}
	return metrics
}

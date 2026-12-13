package analytics

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"connectrpc.com/connect"
	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// CompanyCountReads serves what the company pages read from signal counts:
// the counts of one company, the years they cover, and the search over every
// company, from the published analytics build.
//
// A caller who may read every region reads the national counts. Any other
// caller counts the signals of its own regions, so a signal reported in
// several of them counts once.
type CompanyCountReads struct {
	client *Client
}

// CompanyCountReads returns the company counts adapter.
func (c *Client) CompanyCountReads() *CompanyCountReads {
	return &CompanyCountReads{client: c}
}

// companyCountColumns are the count columns of company_indicator_counts and
// company_indicator_yearly_counts, with the field each fills.
var companyCountColumns = []struct {
	column string
	field  func(*companyindicators.SignalCounts) *int32
}{
	{"contract_sum_increase", func(c *companyindicators.SignalCounts) *int32 { return &c.ContractSumIncrease }},
	{"partnership_intensity", func(c *companyindicators.SignalCounts) *int32 { return &c.PartnershipIntensity }},
	{"accelerated_payments", func(c *companyindicators.SignalCounts) *int32 { return &c.AcceleratedPayments }},
	{"super_dumping", func(c *companyindicators.SignalCounts) *int32 { return &c.SuperDumping }},
	{"minimal_dumping", func(c *companyindicators.SignalCounts) *int32 { return &c.MinimalDumping }},
	{"joint_bidders", func(c *companyindicators.SignalCounts) *int32 { return &c.JointBidders }},
	{"joint_bidders_pairs", func(c *companyindicators.SignalCounts) *int32 { return &c.JointBiddersPairs }},
	{"joint_bidders_triples", func(c *companyindicators.SignalCounts) *int32 { return &c.JointBiddersTriples }},
	{"anomalous_prices", func(c *companyindicators.SignalCounts) *int32 { return &c.AnomalousPrices }},
	{"contract_fragmentation", func(c *companyindicators.SignalCounts) *int32 { return &c.ContractFragmentation }},
	{"seasonal_year_end_spike", func(c *companyindicators.SignalCounts) *int32 { return &c.SeasonalYearEndSpike }},
	{"duplicate_plan_costs", func(c *companyindicators.SignalCounts) *int32 { return &c.DuplicatePlanCosts }},
	{"unit_quantity_anomalies", func(c *companyindicators.SignalCounts) *int32 { return &c.UnitQuantityAnomalies }},
	{"direct_award_concentration", func(c *companyindicators.SignalCounts) *int32 { return &c.DirectAwardConcentration }},
	{"repeated_need", func(c *companyindicators.SignalCounts) *int32 { return &c.RepeatedNeed }},
	{"multi_supplier_fragmentation", func(c *companyindicators.SignalCounts) *int32 { return &c.MultiSupplierFragmentation }},
	{"payment_without_act", func(c *companyindicators.SignalCounts) *int32 { return &c.PaymentWithoutAct }},
	{"shared_supplier_contacts", func(c *companyindicators.SignalCounts) *int32 { return &c.SharedSupplierContacts }},
	{"total_count", func(c *companyindicators.SignalCounts) *int32 { return &c.TotalCount }},
}

func signalCounts(row record) companyindicators.SignalCounts {
	var counts companyindicators.SignalCounts
	for _, column := range companyCountColumns {
		*column.field(&counts) = int32(row.integer(column.column))
	}
	return counts
}

// GetCompanyIndicatorsSummary returns the signal counts of one company over
// every year and per year.
func (r *CompanyCountReads) GetCompanyIndicatorsSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*companyindicators.IndicatorSummary, error) {
	regions, ok := authctx.GetRegions(ctx)
	if !ok {
		// Without a scope nothing is visible.
		return companyindicators.NewIndicatorSummary(companyindicators.SignalCounts{}, nil, year), nil
	}
	var (
		aggregate companyindicators.SignalCounts
		yearly    []companyindicators.SignalCounts
		err       error
	)
	if _, all := regions.AccessFilterInt32s(); all {
		aggregate, yearly, err = r.nationalCounts(ctx, bin)
	} else {
		aggregate, yearly, err = r.regionalCounts(ctx, bin, scopeOf(regions))
	}
	if err != nil {
		return nil, fmt.Errorf("analytics: company %s summary: %w", bin, err)
	}
	return companyindicators.NewIndicatorSummary(aggregate, yearly, year), nil
}

// nationalCounts reads the company's stored counts. A shared-contacts
// signal belongs to no year and is counted under year 0.
func (r *CompanyCountReads) nationalCounts(ctx context.Context, bin string) (
	companyindicators.SignalCounts, []companyindicators.SignalCounts, error,
) {
	var (
		page  result
		years result
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		page, err = r.client.query(gctx, &analyticsv1.QueryRequest{
			Table: "company_indicator_counts",
			Scope: allRegions(),
			Where: []*analyticsv1.Clause{anyOf(condition("bin", analyticsv1.Operator_OPERATOR_IN, textValues(bin)...))},
			Page:  &analyticsv1.Page{Limit: 1},
		})
		return err
	})
	g.Go(func() error {
		var err error
		// A company has one row per year it has signals in.
		years, err = r.client.query(gctx, &analyticsv1.QueryRequest{
			Table:   "company_indicator_yearly_counts",
			Scope:   allRegions(),
			Where:   []*analyticsv1.Clause{anyOf(condition("bin", analyticsv1.Operator_OPERATOR_IN, textValues(bin)...))},
			OrderBy: []*analyticsv1.Order{order("year", true)},
			Page:    &analyticsv1.Page{Limit: maxPageSize},
		})
		return err
	})
	if err := g.Wait(); err != nil {
		return companyindicators.SignalCounts{}, nil, err
	}
	var aggregate companyindicators.SignalCounts
	if len(page.records) > 0 {
		aggregate = signalCounts(page.records[0])
	}
	yearly := make([]companyindicators.SignalCounts, 0, len(years.records))
	for _, row := range years.records {
		counts := signalCounts(row)
		counts.Year = int32(row.integer("year"))
		yearly = append(yearly, counts)
	}
	return aggregate, yearly, nil
}

// regionalCounts counts the company's distinct signals in the caller's
// regions, per indicator and year and per indicator.
func (r *CompanyCountReads) regionalCounts(ctx context.Context, bin string, scope *analyticsv1.Scope) (
	companyindicators.SignalCounts, []companyindicators.SignalCounts, error,
) {
	count := func(qctx context.Context, groupBy ...string) ([]record, error) {
		page, err := r.client.aggregate(qctx, &analyticsv1.AggregateRequest{
			Table:   "company_indicator_signals",
			Scope:   scope,
			Where:   []*analyticsv1.Clause{anyOf(condition("bin", analyticsv1.Operator_OPERATOR_IN, textValues(bin)...))},
			GroupBy: groupBy,
			Measures: []*analyticsv1.Measure{{
				Name: "signals", Function: analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_COUNT_DISTINCT,
				Columns: []string{"signal_id"},
			}},
			Page: &analyticsv1.Page{Limit: maxPageSize},
		})
		return page.records, err
	}

	var (
		totals  []record
		perYear []record
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		totals, err = count(gctx, "indicator")
		return err
	})
	g.Go(func() error {
		var err error
		perYear, err = count(gctx, "indicator", "year")
		return err
	})
	if err := g.Wait(); err != nil {
		return companyindicators.SignalCounts{}, nil, err
	}
	var aggregate companyindicators.SignalCounts
	for _, row := range totals {
		aggregate.AddSignals(row.text("indicator"), int32(row.integer("signals")))
	}
	byYear := make(map[int32]*companyindicators.SignalCounts)
	var years []int32
	for _, row := range perYear {
		year := int32(row.integer("year"))
		counts, seen := byYear[year]
		if !seen {
			counts = &companyindicators.SignalCounts{Year: year}
			byYear[year] = counts
			years = append(years, year)
		}
		counts.AddSignals(row.text("indicator"), int32(row.integer("signals")))
	}
	yearly := make([]companyindicators.SignalCounts, 0, len(years))
	for _, year := range years {
		yearly = append(yearly, *byYear[year])
	}
	slices.SortFunc(yearly, func(a, b companyindicators.SignalCounts) int { return cmp.Compare(b.Year, a.Year) })
	return aggregate, yearly, nil
}

// yearFilterIndicators are the indicators whose years the company page
// offers as filters: PostgreSQL lists the years of its yearly table, which
// holds these.
var yearFilterIndicators = []string{
	"contract_sum_increase", "partnership_intensity", "accelerated_payments", "super_dumping",
	"minimal_dumping", "joint_bidders", "anomalous_prices", "contract_fragmentation",
}

// ListFilterYears returns the financial years with signals, newest first.
// They describe which years exist, not which signals a caller may see, so
// they are read across all regions.
func (r *CompanyCountReads) ListFilterYears(ctx context.Context) ([]int32, error) {
	signalled := make([]*analyticsv1.Condition, 0, len(yearFilterIndicators))
	for _, column := range yearFilterIndicators {
		signalled = append(signalled, condition(column, analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{0})...))
	}
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table: "company_indicator_yearly_counts",
		Scope: allRegions(),
		Where: []*analyticsv1.Clause{
			anyOf(condition("year", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{0})...)),
			{AnyOf: signalled},
		},
		Columns:  []string{"year"},
		Distinct: true,
		OrderBy:  []*analyticsv1.Order{order("year", true)},
		Page:     &analyticsv1.Page{Limit: maxPageSize},
	})
	if err != nil {
		return nil, fmt.Errorf("analytics: company filter years: %w", err)
	}
	years := make([]int32, 0, len(page.records))
	for _, row := range page.records {
		years = append(years, int32(row.integer("year")))
	}
	return years, nil
}

// GetLastUpdatedAt returns when the build the counts are read from was
// published, or the zero time before the first build.
func (r *CompanyCountReads) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	at, err := r.client.publishedAt(ctx)
	if err != nil {
		return nil, err
	}
	if at == nil {
		return &time.Time{}, nil
	}
	return at, nil
}

// searchIndicators are the count columns of the company search tables, with
// the indicator each counts and the field it fills.
var searchIndicators = []struct {
	indicator companyindicators.IndicatorType
	field     func(*companyindicators.CompanyWithIndicatorCounts) *int32
}{
	{companyindicators.IndicatorContractSumIncrease, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.ContractSumIncrease }},
	{companyindicators.IndicatorPartnershipIntensity, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.PartnershipIntensity }},
	{companyindicators.IndicatorAcceleratedPayments, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.AcceleratedPayments }},
	{companyindicators.IndicatorSuperDumping, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.SuperDumping }},
	{companyindicators.IndicatorMinimalDumping, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.MinimalDumping }},
	{companyindicators.IndicatorJointBidders, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.JointBidders }},
	{companyindicators.IndicatorAnomalousPrices, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.AnomalousPrices }},
	{companyindicators.IndicatorContractFragmentation, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.ContractFragmentation }},
	{companyindicators.IndicatorSeasonalYearEndSpike, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.SeasonalYearEndSpike }},
	{companyindicators.IndicatorDuplicatePlanCosts, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.DuplicatePlanCosts }},
	{companyindicators.IndicatorUnitQuantityAnomalies, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.UnitQuantityAnomalies }},
	{companyindicators.IndicatorDirectAwardConcentration, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.DirectAwardConcentration }},
	{companyindicators.IndicatorRepeatedNeed, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.RepeatedNeed }},
	{companyindicators.IndicatorMultiSupplierFragmentation, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.MultiSupplierFragmentation }},
	{companyindicators.IndicatorPaymentWithoutAct, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.PaymentWithoutAct }},
	{companyindicators.IndicatorSharedSupplierContacts, func(c *companyindicators.CompanyWithIndicatorCounts) *int32 { return &c.SharedSupplierContacts }},
}

// companySearchNames are the name columns of the search tables.
var companySearchNames = []string{"name_ru", "full_name_ru", "name_kk", "full_name_kk"}

// SearchCompanies lists companies with at least minimumSignalCount signals
// (and at least one) of the indicators not excluded: by exact BIN for twelve
// digits, by BIN prefix for fewer, by name otherwise, and every company for
// an empty query. A company is one row, under the card that names it (see the
// company search projection). Companies are sorted by that count or by risk,
// then by the other, then by name.
//
// It reads in two steps. The first ranks the companies and counts them,
// keeping only a number and the sort keys per company; the second reads the
// names and counts of the companies of the page.
func (r *CompanyCountReads) SearchCompanies(
	ctx context.Context,
	query string,
	excludedIndicators []companyindicators.IndicatorType,
	sortBy companyindicators.CompanySearchSort,
	minimumSignalCount int32,
	limit, offset uint64,
) (*companyindicators.SearchCompaniesResult, error) {
	empty := &companyindicators.SearchCompaniesResult{Companies: []companyindicators.CompanyWithIndicatorCounts{}}
	regions, ok := authctx.GetRegions(ctx)
	if !ok {
		return empty, nil
	}
	excluded := make(map[companyindicators.IndicatorType]bool, len(excludedIndicators))
	for _, indicator := range excludedIndicators {
		excluded[indicator] = true
	}
	var visible []string
	for _, column := range searchIndicators {
		if !excluded[column.indicator] {
			visible = append(visible, string(column.indicator))
		}
	}
	if len(visible) == 0 {
		// Nothing counts, so no company reaches one signal.
		return empty, nil
	}

	search := companySearch{
		regions: regions,
		where:   companySearchConditions(query),
		visible: visible,
		minimum: int64(max(minimumSignalCount, 1)),
	}
	switch {
	case isExactBIN(query):
		search.order = nil
	case sortBy == companyindicators.CompanySearchSortRiskScore:
		search.order = []*analyticsv1.Order{order("risk", true), order("total", true), order("name_order", false)}
	default:
		search.order = []*analyticsv1.Order{order("total", true), order("risk", true), order("name_order", false)}
	}

	ranked, err := r.client.aggregate(ctx, search.rank(uint32(min(limit, maxPageSize)), offset))
	if err != nil {
		return nil, fmt.Errorf("analytics: search companies: %w", err)
	}
	result := &companyindicators.SearchCompaniesResult{
		Companies:  make([]companyindicators.CompanyWithIndicatorCounts, 0, len(ranked.records)),
		TotalCount: int32(ranked.total),
	}
	if len(ranked.records) == 0 {
		return result, nil
	}

	type card struct {
		bin string
		pid int64
	}
	bins := make([]string, 0, len(ranked.records))
	pids := make([]int64, 0, len(ranked.records))
	for _, row := range ranked.records {
		bins = append(bins, row.text("bin"))
		pids = append(pids, row.integer("pid"))
	}
	details, err := r.client.aggregate(ctx, search.details(bins, pids))
	if err != nil {
		return nil, fmt.Errorf("analytics: search companies: page: %w", err)
	}
	byCard := make(map[card]record, len(details.records))
	for _, row := range details.records {
		byCard[card{row.text("bin"), row.integer("pid")}] = row
	}
	for _, row := range ranked.records {
		detail, found := byCard[card{row.text("bin"), row.integer("pid")}]
		if !found {
			return nil, fmt.Errorf("analytics: search companies: card %s/%d of the page has no details", row.text("bin"), row.integer("pid"))
		}
		company := companyindicators.CompanyWithIndicatorCounts{
			BIN:        detail.text("bin"),
			PID:        detail.integer("pid"),
			NameRu:     detail.text("name_ru"),
			FullNameRu: detail.text("full_name_ru"),
			NameKk:     detail.text("name_kk"),
			FullNameKk: detail.text("full_name_kk"),
			TotalCount: int32(row.integer("total")),
			RiskScore:  int32(row.integer("risk")),
		}
		for _, column := range searchIndicators {
			*column.field(&company) = int32(detail.integer("count_" + string(column.indicator)))
		}
		// A company without scored contracts has no risk level at all.
		if row.integer("scored_contracts") > 0 {
			company.RiskLevel = companyindicators.CompanyRiskLevel(company.RiskScore)
		}
		result.Companies = append(result.Companies, company)
	}
	return result, nil
}

// companySearch is one search, read from the national table when the caller
// may read every region and from the table per set of regions otherwise.
type companySearch struct {
	regions region.Regions
	where   []*analyticsv1.Clause
	visible []string
	minimum int64
	order   []*analyticsv1.Order
}

func (s companySearch) national() bool {
	_, all := s.regions.AccessFilterInt32s()
	return all
}

func (s companySearch) table() string {
	if s.national() {
		return "company_search"
	}
	return "company_search_regions"
}

func sum(name string, columns ...string) *analyticsv1.Measure {
	return &analyticsv1.Measure{Name: name, Function: analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_SUM, Columns: columns}
}

// riskMeasures are the measures of the risk of a card and whether it has
// one (scored_contracts > 0). Nationally the risk is stored per company. Over
// a set of regions it is round(sum / n * 0.6 + max * 0.4), halves up,
// computed in integers as (12 * sum + 8 * max * n + 10 * n) div (20 * n).
func (s companySearch) riskMeasures() ([]*analyticsv1.Measure, []*analyticsv1.Formula) {
	if s.national() {
		return []*analyticsv1.Measure{sum("risk", "risk_score"), sum("scored_contracts", "risk_contracts")}, nil
	}
	measures := []*analyticsv1.Measure{
		sum("risk_sum", "risk_score_sum"),
		{Name: "risk_max", Function: analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_MAX, Columns: []string{"risk_score_max"}},
		sum("scored_contracts", "risk_contracts"),
	}
	n := measureRef("scored_contracts")
	numerator := add(add(multiply(integer(12), measureRef("risk_sum")), multiply(multiply(integer(8), measureRef("risk_max")), n)), multiply(integer(10), n))
	return measures, []*analyticsv1.Formula{{Name: "risk", Expression: arithmetic(analyticsv1.ArithmeticOperator_ARITHMETIC_OPERATOR_DIVIDE, numerator, multiply(integer(20), n))}}
}

// rank selects the page of companies: per company its visible total and risk.
func (s companySearch) rank(limit uint32, offset uint64) *analyticsv1.AggregateRequest {
	measures, formulas := s.riskMeasures()
	// A row is a BIN and the participant ID of its card, one per BIN. The ID
	// alone is not enough: companies the portal has no participant for share
	// pid 0.
	return &analyticsv1.AggregateRequest{
		Table:    s.table(),
		Scope:    scopeOf(s.regions),
		Where:    s.where,
		GroupBy:  []string{"bin", "pid", "name_order"},
		Measures: append([]*analyticsv1.Measure{sum("total", s.visible...)}, measures...),
		Formulas: formulas,
		Having: []*analyticsv1.Clause{anyOf(condition("total", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL,
			integerValues([]int64{s.minimum})...))},
		// The grouped columns follow, so the order is stable.
		OrderBy:   s.order,
		Page:      &analyticsv1.Page{Limit: limit, Offset: offset},
		WithTotal: true,
	}
}

// details reads the names and the count of every indicator of the companies. It
// selects every combination of their BINs and pids, which may include rows
// not on the page; the caller picks the page's rows by both.
func (s companySearch) details(bins []string, pids []int64) *analyticsv1.AggregateRequest {
	measures := make([]*analyticsv1.Measure, 0, len(searchIndicators))
	for _, column := range searchIndicators {
		measures = append(measures, sum("count_"+string(column.indicator), string(column.indicator)))
	}
	return &analyticsv1.AggregateRequest{
		Table: s.table(),
		Scope: scopeOf(s.regions),
		Where: []*analyticsv1.Clause{
			anyOf(condition("bin", analyticsv1.Operator_OPERATOR_IN, textValues(bins...)...)),
			anyOf(condition("pid", analyticsv1.Operator_OPERATOR_IN, integerValues(pids)...)),
		},
		GroupBy:  append([]string{"bin", "pid"}, companySearchNames...),
		Measures: measures,
		Page:     &analyticsv1.Page{Limit: maxPageSize},
	}
}

func measureRef(name string) *analyticsv1.Expression {
	return &analyticsv1.Expression{Kind: &analyticsv1.Expression_Measure{Measure: name}}
}

func integer(value int64) *analyticsv1.Expression {
	return &analyticsv1.Expression{Kind: &analyticsv1.Expression_Integer{Integer: value}}
}

func arithmetic(op analyticsv1.ArithmeticOperator, left, right *analyticsv1.Expression) *analyticsv1.Expression {
	return &analyticsv1.Expression{Kind: &analyticsv1.Expression_Arithmetic{Arithmetic: &analyticsv1.Arithmetic{Op: op, Left: left, Right: right}}}
}

func add(left, right *analyticsv1.Expression) *analyticsv1.Expression {
	return arithmetic(analyticsv1.ArithmeticOperator_ARITHMETIC_OPERATOR_ADD, left, right)
}

func multiply(left, right *analyticsv1.Expression) *analyticsv1.Expression {
	return arithmetic(analyticsv1.ArithmeticOperator_ARITHMETIC_OPERATOR_MULTIPLY, left, right)
}

// isExactBIN reports a query of twelve digits.
func isExactBIN(query string) bool {
	return len(query) == 12 && isDigits(query)
}

func isDigits(query string) bool {
	for _, character := range query {
		if !unicode.IsDigit(character) {
			return false
		}
	}
	return query != ""
}

// companySearchConditions turns a search query into conditions.
//
// PostgreSQL matches Russian names with full-text search: every word of the
// query, as a word stem, somewhere in the short or full Russian name; and the
// whole query anywhere in a Kazakh name. The analytics service has no stemming, so a word
// matches where it appears inside a Russian name: a word form other than the
// one written ("ромашки" for "Ромашка") does not match, and part of a word
// does. A query with %, _, or \ is matched literally in every name, as in
// PostgreSQL.
func companySearchConditions(query string) []*analyticsv1.Clause {
	switch {
	case query == "":
		return nil
	case isExactBIN(query):
		return []*analyticsv1.Clause{anyOf(condition("bin", analyticsv1.Operator_OPERATOR_IN, textValues(query)...))}
	case isDigits(query):
		return []*analyticsv1.Clause{anyOf(condition("bin", analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues(query)...))}
	}

	contains := func(column, text string) *analyticsv1.Condition {
		return condition(column, analyticsv1.Operator_OPERATOR_CONTAINS, textValues(text)...)
	}
	if strings.ContainsAny(query, `%_\`) {
		alternatives := make([]*analyticsv1.Condition, 0, len(companySearchNames))
		for _, column := range companySearchNames {
			alternatives = append(alternatives, contains(column, query))
		}
		return []*analyticsv1.Clause{{AnyOf: alternatives}}
	}

	kazakh := []*analyticsv1.Condition{contains("name_kk", query), contains("full_name_kk", query)}
	words := strings.FieldsFunc(query, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	})
	if len(words) == 0 {
		return []*analyticsv1.Clause{{AnyOf: kazakh}}
	}
	// (every word in a Russian name) or (the query in a Kazakh name), as one
	// clause per word.
	clauses := make([]*analyticsv1.Clause, 0, len(words))
	for _, word := range words {
		clauses = append(clauses, &analyticsv1.Clause{AnyOf: append(
			[]*analyticsv1.Condition{contains("name_ru", word), contains("full_name_ru", word)}, kazakh...)})
	}
	return clauses
}

// aggregate reads one page of the groups of a table of the build the client
// reads.
func (c *Client) aggregate(ctx context.Context, request *analyticsv1.AggregateRequest) (result, error) {
	request.BuildId = c.pinned.buildID
	response, err := c.read.Aggregate(ctx, connect.NewRequest(request))
	if err != nil {
		return result{}, fmt.Errorf("analytics: aggregate %s: %w", request.GetTable(), readError(err))
	}
	index := columnIndex(response.Msg.GetColumns())
	page := result{total: response.Msg.GetTotal(), records: make([]record, 0, len(response.Msg.GetRows()))}
	for _, row := range response.Msg.GetRows() {
		page.records = append(page.records, record{index: index, cells: row.GetCells()})
	}
	return page, nil
}

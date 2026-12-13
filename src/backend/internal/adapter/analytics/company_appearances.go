package analytics

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// ErrCompanyAppearancesNotServed reports an indicator whose appearances the
// published build cannot answer yet.
var ErrCompanyAppearancesNotServed = errors.New("company appearances are not served from analytics")

// companyAppearanceInstantLayout prints an instant the way PostgreSQL prints
// a timestamp with time zone in UTC, which is the text the API has always
// carried in an appearance.
const companyAppearanceInstantLayout = "2006-01-02 15:04:05.999999-07"

// companyAppearancePercent converts a share between 0 and 1 to a percentage.
const companyAppearancePercent = 100

// CompanyAppearanceReads serves the company page's appearances from the
// published analytics build: for one company, the rows of each indicator it
// appears in as a customer, a supplier, or a joint bidder.
type CompanyAppearanceReads struct {
	client *Client
}

// CompanyAppearanceReads returns the company page's appearance adapter.
func (c *Client) CompanyAppearanceReads() *CompanyAppearanceReads {
	return &CompanyAppearanceReads{client: c}
}

// companyAppearanceSource describes how one indicator's table answers "the
// rows this company appears in".
type companyAppearanceSource struct {
	indicator companyindicators.IndicatorType
	table     string
	// scopedTable replaces table for a caller restricted to some regions,
	// when the rows of table belong to no region. It repeats a row once per
	// year and region, so rows are read distinct and its year only filters.
	scopedTable string
	// id is the integer column the indicator's own list returns as the row
	// identifier; the page links to that list by it.
	id string
	// year is the financial-year column. Without one an appearance has no
	// year and is listed for every year.
	year string
	// customer and supplier are the BIN columns of the two parties; either
	// is empty when a row has no such party.
	customer, supplier string
	// suppliers is a list of supplier BINs, for a row built from the
	// contracts of several suppliers.
	suppliers string
	// participants are the BIN columns of a group of joint bidders, in
	// order; such a row has no customer or supplier.
	participants []string
	// createdAt is a time column that dates the row.
	createdAt string
	// calculated dates the row by the publish time of the build instead:
	// PostgreSQL returned when the row was computed, which is not stored.
	calculated bool
	// columns are the columns details reads.
	columns []string
	// details returns the indicator's evidence; nil when the page shows
	// none.
	details func(row record) companyindicators.IndicatorDetails
	// metrics is the evidence of an indicator without details of its own,
	// read in place of columns and details.
	metrics signalMetrics
}

// signalMetrics names the columns of an indicator's measured values. A
// value's key is its column name, as the roadmap indicators' lists name
// them, unless names gives another; the page labels values by key.
type signalMetrics struct {
	truCode                 string
	amounts, shares, counts []string
	names                   map[string]string
}

func (m signalMetrics) empty() bool {
	return m.truCode == "" && len(m.amounts)+len(m.shares)+len(m.counts) == 0
}

func (m signalMetrics) columns() []string {
	columns := slices.Concat(m.amounts, m.shares, m.counts)
	if m.truCode != "" {
		columns = append(columns, m.truCode)
	}
	return columns
}

func (m signalMetrics) details(row record) companyindicators.SignalMetricsAppearance {
	key := func(column string) string { return cmp.Or(m.names[column], column) }
	numbers := func(columns []string) map[string]float64 {
		values := make(map[string]float64, len(columns))
		for _, column := range columns {
			if row.has(column) {
				values[key(column)] = row.number(column)
			}
		}
		return values
	}
	details := companyindicators.SignalMetricsAppearance{
		Amounts: numbers(m.amounts),
		Shares:  numbers(m.shares),
		Counts:  make(map[string]int64, len(m.counts)),
	}
	for _, column := range m.counts {
		if row.has(column) {
			details.Counts[key(column)] = row.integer(column)
		}
	}
	if m.truCode != "" {
		details.RefEnstruCode = row.text(m.truCode)
	}
	return details
}

// companyAppearanceSources lists the indicators in the order the page lists
// them when it shows all at once.
var companyAppearanceSources = []companyAppearanceSource{
	{
		indicator: companyindicators.IndicatorSuperDumping,
		table:     "super_dumping", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", createdAt: "contract_date",
		columns: companyAppearanceDumpingColumns, details: companyAppearanceDumping,
	},
	{
		indicator: companyindicators.IndicatorMinimalDumping,
		table:     "minimal_dumping", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", createdAt: "contract_date",
		columns: companyAppearanceDumpingColumns, details: companyAppearanceDumping,
	},
	{
		// A chain is identified by its last contract, whose creation dates
		// the appearance.
		indicator: companyindicators.IndicatorContractSumIncrease,
		table:     "contract_sum_increase", id: "last_id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", createdAt: "last_contract_date",
		columns: []string{"contract_sum_diff_percent", "contract_count", "fakt_trade_name"},
		details: func(row record) companyindicators.IndicatorDetails {
			return companyindicators.ContractDiffAppearance{
				ContractSumDiffPercent: row.number("contract_sum_diff_percent"),
				ContractCount:          int32(row.integer("contract_count")),
				FaktTradeMethod:        row.text("fakt_trade_name"),
			}
		},
	},
	{
		indicator: companyindicators.IndicatorContractFragmentation,
		table:     "contract_fragmentation", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", calculated: true,
		columns: []string{
			"ref_enstru_code", "fakt_trade_name", "month_start", "month_end",
			"total_sum", "avg_month_sum", "months_count", "contract_count",
		},
		details: func(row record) companyindicators.IndicatorDetails {
			return companyindicators.ContractFragmentationAppearance{
				RefEnstruCode:   row.text("ref_enstru_code"),
				FaktTradeMethod: row.text("fakt_trade_name"),
				MonthStart:      int32(row.integer("month_start")),
				MonthEnd:        int32(row.integer("month_end")),
				TotalSum:        row.number("total_sum"),
				AvgMonthSum:     row.number("avg_month_sum"),
				MonthsCount:     int32(row.integer("months_count")),
				ContractCount:   int32(row.integer("contract_count")),
			}
		},
	},
	{
		// The table holds only pairs of a year, so the all-years rows that
		// PostgreSQL had to exclude do not exist.
		indicator: companyindicators.IndicatorPartnershipIntensity,
		table:     "partnership_intensity", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin",
		columns: []string{"count", "customer_percentage", "supplier_percentage"},
		details: func(row record) companyindicators.IndicatorDetails {
			return companyindicators.CustomerSupplierPairAppearance{
				Count:              int32(row.integer("count")),
				CustomerPercentage: row.number("customer_percentage") * companyAppearancePercent,
				SupplierPercentage: row.number("supplier_percentage") * companyAppearancePercent,
			}
		},
	},
	{
		indicator: companyindicators.IndicatorAcceleratedPayments,
		table:     "accelerated_payments", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin",
		columns: []string{
			"contract_number_sys", "reference_date", "pay_date", "pay_sum", "act_types", "fakt_trade_name",
		},
		details: func(row record) companyindicators.IndicatorDetails {
			// The API carries act types as text; a contract without acts
			// has an empty list, never a missing one.
			actTypes := make([]string, 0, len(row.integers("act_types")))
			for _, actType := range row.integers("act_types") {
				actTypes = append(actTypes, strconv.FormatInt(actType, 10))
			}
			return companyindicators.ProblematicContractAppearance{
				ContractNumberSys: row.text("contract_number_sys"),
				Crdate:            companyAppearanceInstant(row.time("reference_date")),
				PayDate:           companyAppearanceInstant(row.time("pay_date")),
				ActTypes:          actTypes,
				PaySum:            row.number("pay_sum"),
				FaktTradeMethod:   row.text("fakt_trade_name"),
			}
		},
	},
	{
		// Pairs and triples are two sources of the one indicator, pairs
		// first, as PostgreSQL lists them. Rows are dated by the build, as
		// PostgreSQL dated them by their computation.
		indicator: companyindicators.IndicatorJointBidders,
		table:     jointBiddersPairsTable, id: "id", year: "year", calculated: true,
		participants: []string{"participant_bin_1", "participant_bin_2"},
		columns:      companyAppearanceCobidderColumns(2),
	},
	{
		indicator: companyindicators.IndicatorJointBidders,
		table:     jointBiddersTriplesTable, id: "id", year: "year", calculated: true,
		participants: []string{"participant_bin_1", "participant_bin_2", "participant_bin_3"},
		columns:      companyAppearanceCobidderColumns(3),
	},
	{
		indicator: companyindicators.IndicatorAnomalousPrices,
		table:     "anomalous_prices", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin",
		columns: []string{
			"contract_id", "ref_enstru_code", "actual_price", "enstru_deviation_pct", "goszakup_deviation_pct",
		},
		details: func(row record) companyindicators.IndicatorDetails {
			return companyindicators.AnomalousPricesAppearance{
				ContractID:           row.integer("contract_id"),
				RefEnstruCode:        row.text("ref_enstru_code"),
				ActualPrice:          row.number("actual_price"),
				EnstruDeviationPct:   companyAppearanceNumber(row, "enstru_deviation_pct"),
				GoszakupDeviationPct: companyAppearanceNumber(row, "goszakup_deviation_pct"),
			}
		},
	},
	{
		indicator: companyindicators.IndicatorSeasonalYearEndSpike,
		table:     "seasonal_year_end_spike", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", calculated: true,
		metrics: signalMetrics{
			amounts: []string{"december_sum", "total_sum"},
			shares:  []string{"december_share"},
			counts:  []string{"december_payment_count", "payment_count"},
		},
	},
	{
		indicator: companyindicators.IndicatorDuplicatePlanCosts,
		table:     "duplicate_plan_costs", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", calculated: true,
		metrics: signalMetrics{
			truCode: "ref_enstru_code",
			amounts: []string{"duplicate_sum", "duplicate_price"},
			counts:  []string{"duplicate_count"},
		},
	},
	{
		indicator: companyindicators.IndicatorUnitQuantityAnomalies,
		table:     "unit_quantity_anomalies", id: "id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", calculated: true,
		metrics: signalMetrics{
			truCode: "ref_enstru_code",
			amounts: []string{"unit_price", "group_avg_unit_price"},
			counts:  []string{"group_size"},
			// The group here is the contracts the price is compared with,
			// not a group of suppliers.
			names: map[string]string{"group_size": "comparison_group_size"},
		},
	},
	{
		// Rows can span regions: The analytics service applies the scope to region_ids.
		indicator: companyindicators.IndicatorDirectAwardConcentration,
		table:     "direct_award_concentration", id: "id", year: "fin_year",
		customer: "customer_bin", supplier: "supplier_bin", calculated: true,
		metrics: signalMetrics{
			truCode: "ref_enstru_prefix",
			amounts: []string{"direct_amount"},
			shares:  []string{"supplier_share"},
			counts:  []string{"direct_contract_count"},
		},
	},
	{
		indicator: companyindicators.IndicatorRepeatedNeed,
		table:     "repeated_need", id: "id", year: "year",
		customer: "customer_bin", suppliers: "supplier_bins", calculated: true,
		metrics: signalMetrics{
			truCode: "ref_enstru_code",
			amounts: []string{"allocated_sum"},
			counts:  []string{"contract_count", "supplier_count"},
		},
	},
	{
		indicator: companyindicators.IndicatorMultiSupplierFragmentation,
		table:     "multi_supplier_fragmentation", id: "id", year: "year",
		customer: "customer_bin", suppliers: "supplier_bins", calculated: true,
		metrics: signalMetrics{
			truCode: "ref_enstru_code",
			amounts: []string{"total_sum"},
			counts:  []string{"months_count", "contract_count", "supplier_count"},
		},
	},
	{
		// One contract per row; the contract identifies the signal.
		indicator: companyindicators.IndicatorPaymentWithoutAct,
		table:     "payment_without_act", id: "contract_id", year: "year",
		customer: "customer_bin", supplier: "supplier_bin", calculated: true,
		metrics: signalMetrics{
			truCode: "ref_enstru_code",
			amounts: []string{"contract_sum", "paid_sum"},
			shares:  []string{"paid_share"},
		},
	},
	{
		// A signal is a supplier and a contact it shares; it has no
		// customer, year, or region. A caller restricted to some regions
		// sees the signals whose supplier has contracts there, in the year
		// asked for, which the dimensions record.
		indicator: companyindicators.IndicatorSharedSupplierContacts,
		table:     "shared_supplier_contacts", scopedTable: "shared_supplier_contact_dimensions", id: "id",
		supplier: "supplier_bin", calculated: true,
		metrics: signalMetrics{counts: []string{"group_size"}},
	},
}

// companyAppearanceSourcesOf returns the sources of one indicator in the
// order the page lists them, or none when the analytics service does not serve it.
func companyAppearanceSourcesOf(indicator companyindicators.IndicatorType) []companyAppearanceSource {
	var sources []companyAppearanceSource
	for _, source := range companyAppearanceSources {
		if source.indicator == indicator {
			sources = append(sources, source)
		}
	}
	return sources
}

// companyAppearanceRead is what one call asks of every source.
type companyAppearanceRead struct {
	scope *analyticsv1.Scope
	bin   string
	// year is the financial year, or 0 for every year.
	year int32
	// calculatedAt dates the rows of sources that are dated by the build.
	calculatedAt string
}

// GetCompanyIndicators returns one page of the rows a company appears in, in
// one indicator or, without one, in every indicator served. A limit of 0
// returns every row.
//
// Rows of one indicator are ordered by newest year, then identifier. All
// indicators together are ordered the same way across indicators when no
// year is asked for, and indicator by indicator for one year, as PostgreSQL
// orders them.
//
// The regions are those of the authenticated user in ctx; a context without
// them reads nothing. Asking for an indicator that is not served returns
// ErrCompanyAppearancesNotServed, and every indicator together leaves such
// an indicator out.
func (r *CompanyAppearanceReads) GetCompanyIndicators(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType *companyindicators.IndicatorType,
	limit, offset uint64,
) ([]companyindicators.IndicatorAppearance, error) {
	regions, ok := authctx.GetRegions(ctx)
	if !ok {
		return []companyindicators.IndicatorAppearance{}, nil
	}
	read := companyAppearanceRead{scope: scopeOf(regions), bin: bin, year: year}

	sources := companyAppearanceSources
	one := indicatorType != nil &&
		*indicatorType != companyindicators.IndicatorUnspecified &&
		*indicatorType != companyindicators.IndicatorAll
	if one {
		sources = companyAppearanceSourcesOf(*indicatorType)
		if len(sources) == 0 {
			return nil, fmt.Errorf("analytics: company appearances of %s: %w", *indicatorType, ErrCompanyAppearancesNotServed)
		}
	}

	// The publish time is the same for every row, so it is read once.
	if slices.ContainsFunc(sources, func(source companyAppearanceSource) bool { return source.calculated }) {
		publishedAt, err := r.client.publishedAt(ctx)
		if err != nil {
			return nil, err
		}
		read.calculatedAt = companyAppearanceInstant(publishedAt)
	}

	// An indicator of several sources is paged like every indicator
	// together, as PostgreSQL pages the pairs and triples of joint bidders.
	switch {
	case len(sources) == 1:
		return r.list(ctx, sources[0], read, limit, offset)
	case year == 0:
		return r.merged(ctx, sources, read, limit, offset)
	case limit == 0:
		// Every row of the year: PostgreSQL ignores the offset here too.
		return r.merged(ctx, sources, read, 0, 0)
	default:
		return r.consecutive(ctx, sources, read, limit, offset)
	}
}

// merged returns a page of every source together, newest year first. Each
// source is ordered that way itself, so its first offset+limit rows suffice.
func (r *CompanyAppearanceReads) merged(
	ctx context.Context,
	sources []companyAppearanceSource,
	read companyAppearanceRead,
	limit, offset uint64,
) ([]companyindicators.IndicatorAppearance, error) {
	fetch := uint64(0)
	if limit > 0 {
		fetch = offset + limit
	}
	perSource := make([][]companyindicators.IndicatorAppearance, len(sources))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(6)
	for idx, source := range sources {
		g.Go(func() error {
			rows, err := r.list(gctx, source, read, fetch, 0)
			if err != nil {
				return err
			}
			perSource[idx] = rows
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	totalLen := 0
	for _, rows := range perSource {
		totalLen += len(rows)
	}
	appearances := make([]companyindicators.IndicatorAppearance, 0, totalLen)
	for _, rows := range perSource {
		appearances = append(appearances, rows...)
	}
	if read.year == 0 {
		slices.SortStableFunc(appearances, func(a, b companyindicators.IndicatorAppearance) int {
			return cmp.Or(
				cmp.Compare(b.Year, a.Year),
				cmp.Compare(a.ID, b.ID),
				cmp.Compare(a.IndicatorType, b.IndicatorType),
			)
		})
	}
	if offset >= uint64(len(appearances)) {
		return nil, nil
	}
	end := uint64(len(appearances))
	if limit > 0 {
		end = min(end, offset+limit)
	}
	return appearances[offset:end], nil
}

// consecutive returns a page of the sources one after another. The number of
// rows of each source comes from the same build as the rows, so pages are
// consistent with each other.
func (r *CompanyAppearanceReads) consecutive(
	ctx context.Context,
	sources []companyAppearanceSource,
	read companyAppearanceRead,
	limit, offset uint64,
) ([]companyindicators.IndicatorAppearance, error) {
	var appearances []companyindicators.IndicatorAppearance
	for _, source := range sources {
		request := source.request(read)
		request.Page = &analyticsv1.Page{Limit: uint32(min(limit, maxPageSize)), Offset: offset}
		request.WithTotal = true
		page, err := r.client.query(ctx, request)
		if err != nil {
			return nil, err
		}
		if offset >= page.total {
			offset -= page.total
			continue
		}
		for _, row := range page.records {
			appearances = append(appearances, source.appearance(row, read))
		}
		taken := uint64(len(page.records))
		if taken == maxPageSize && limit > taken {
			// The page asked for is larger than one analytics service page.
			rest, restErr := r.list(ctx, source, read, limit-taken, offset+taken)
			if restErr != nil {
				return nil, restErr
			}
			appearances = append(appearances, rest...)
			taken += uint64(len(rest))
		}
		limit -= taken
		offset = 0
		if limit == 0 {
			break
		}
	}
	return appearances, nil
}

// list returns the rows of one source from offset on: limit of them, or all
// of them when limit is 0.
func (r *CompanyAppearanceReads) list(
	ctx context.Context,
	source companyAppearanceSource,
	read companyAppearanceRead,
	limit, offset uint64,
) ([]companyindicators.IndicatorAppearance, error) {
	request := source.request(read)
	if limit == 0 && !request.GetDistinct() {
		appearances := []companyindicators.IndicatorAppearance{}
		skipped := uint64(0)
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: request.GetTable(), Scope: request.GetScope(), Where: request.GetWhere(),
			OrderBy: request.GetOrderBy(), Columns: request.GetColumns(),
		}, func(row record) error {
			if skipped < offset {
				skipped++
				return nil
			}
			appearances = append(appearances, source.appearance(row, read))
			return nil
		})
		return appearances, err
	}

	// An export cannot be distinct, so every distinct row is read in pages.
	pageLimit := uint32(math.MaxUint32)
	if limit > 0 {
		pageLimit = uint32(min(limit, math.MaxUint32))
	}
	request.Page = &analyticsv1.Page{Limit: pageLimit, Offset: offset}
	rows, err := r.client.queryRows(ctx, request)
	if err != nil {
		return nil, err
	}
	appearances := make([]companyindicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		appearances = append(appearances, source.appearance(row, read))
	}
	return appearances, nil
}

// request converts a read to a query without a page. The company matches
// when its BIN is the customer's, the supplier's, or one of the suppliers'.
// Regions are not conditions: they travel in the scope.
func (s companyAppearanceSource) request(read companyAppearanceRead) *analyticsv1.QueryRequest {
	in := analyticsv1.Operator_OPERATOR_IN
	request := &analyticsv1.QueryRequest{Table: s.table, Scope: read.scope}
	year := s.year
	if s.scopedTable != "" && !read.scope.GetAllRegions() {
		request.Table, request.Distinct, year = s.scopedTable, true, "year"
	}

	var parties []*analyticsv1.Condition
	for _, column := range append([]string{s.customer, s.supplier}, s.participants...) {
		if column != "" {
			parties = append(parties, condition(column, in, textValues(read.bin)...))
		}
	}
	if s.suppliers != "" {
		parties = append(parties, condition(s.suppliers, analyticsv1.Operator_OPERATOR_HAS_ANY, textValues(read.bin)...))
	}
	request.Where = []*analyticsv1.Clause{anyOf(parties...)}
	if read.year != 0 && year != "" {
		request.Where = append(request.Where, anyOf(condition(year, in, integerValues([]int32{read.year})...)))
	}

	if s.year != "" {
		request.OrderBy = append(request.OrderBy, order(s.year, true))
	}
	request.OrderBy = append(request.OrderBy, order(s.id, false))

	for _, column := range append([]string{s.id, s.year, s.customer, s.supplier, s.suppliers, s.createdAt}, s.participants...) {
		if column != "" {
			request.Columns = append(request.Columns, column)
		}
	}
	request.Columns = append(request.Columns, s.columns...)
	request.Columns = append(request.Columns, s.metrics.columns()...)
	return request
}

// appearance maps one row. CounterpartyName stays empty: the service fills
// it from the company registry.
func (s companyAppearanceSource) appearance(
	row record,
	read companyAppearanceRead,
) companyindicators.IndicatorAppearance {
	appearance := companyindicators.IndicatorAppearance{
		ID:            row.integer(s.id),
		IndicatorType: s.indicator,
		CreatedAt:     read.calculatedAt,
	}
	if s.year != "" {
		appearance.Year = int32(row.integer(s.year))
	}
	if !s.calculated {
		appearance.CreatedAt = ""
		if s.createdAt != "" {
			appearance.CreatedAt = companyAppearanceInstant(row.time(s.createdAt))
		}
	}

	if len(s.participants) > 0 {
		appearance.Role = companyindicators.CompanyRoleTenderParticipant
		appearance.CounterpartyBIN, appearance.Details = companyAppearanceCobidder(row, read.bin, len(s.participants))
		return appearance
	}

	var customer, supplier string
	if s.customer != "" {
		customer = row.text(s.customer)
	}
	if s.supplier != "" {
		supplier = row.text(s.supplier)
	}
	if s.suppliers != "" {
		supplier = companyAppearanceSupplier(row.texts(s.suppliers), read.bin)
	}
	// A company that is not the supplier is listed as the customer, as it is
	// when PostgreSQL serves the page.
	appearance.Role, appearance.CounterpartyBIN = companyindicators.CompanyRoleCustomer, supplier
	if read.bin == supplier {
		appearance.Role, appearance.CounterpartyBIN = companyindicators.CompanyRoleSupplier, customer
	}

	switch {
	case s.details != nil:
		appearance.Details = s.details(row)
	case !s.metrics.empty():
		appearance.Details = s.metrics.details(row)
	}
	return appearance
}

// companyAppearanceSupplier names the supplier of a row built from the
// contracts of several: the company itself when it is one of them, the only
// supplier when there is one, and nobody otherwise.
func companyAppearanceSupplier(bins []string, company string) string {
	var only string
	distinct := 0
	for _, bin := range bins {
		switch bin {
		case company:
			return company
		case "", only:
		default:
			only = bin
			distinct++
		}
	}
	if distinct != 1 {
		return ""
	}
	return only
}

// companyAppearanceInstant prints an instant, or nothing when there is none.
func companyAppearanceInstant(at *time.Time) string {
	if at == nil {
		return ""
	}
	return at.UTC().Format(companyAppearanceInstantLayout)
}

// companyAppearanceNumber returns a number column, or nil when the row has
// no value for it.
func companyAppearanceNumber(row record, column string) *float64 {
	if !row.has(column) {
		return nil
	}
	value := row.number(column)
	return &value
}

var companyAppearanceDumpingColumns = []string{
	"dumping_percentage", "total_planned_sum", "total_contract_sum", "fakt_trade_name",
}

func companyAppearanceDumping(row record) companyindicators.IndicatorDetails {
	return companyindicators.DumpingContractAppearance{
		DumpingPercentage: row.number("dumping_percentage"),
		TotalPlannedSum:   row.number("total_planned_sum"),
		TotalContractSum:  row.number("total_contract_sum"),
		FaktTradeMethod:   row.text("fakt_trade_name"),
	}
}

// companyAppearanceCobidderColumns are the evidence columns of a group of
// size joint bidders.
func companyAppearanceCobidderColumns(size int) []string {
	columns := []string{"joint_tender_count", "max_percentage"}
	for position := 1; position <= size; position++ {
		suffix := strconv.Itoa(position)
		columns = append(columns, "participant_"+suffix+"_total", "participant_"+suffix+"_percentage")
	}
	return columns
}

// companyAppearanceCobidder returns the counterparty of the company in a
// group of joint bidders and the evidence, with percentages between 0 and
// 100, as PostgreSQL derives them: the company is taken to be the first
// participant unless it is a later one. In a pair the other participant is
// the counterparty. In a triple it is the second participant, or the first
// two together when the company is the third, whose counterparty share is
// then the group's largest.
func companyAppearanceCobidder(row record, bin string, size int) (string, companyindicators.FrequentCobiddersAppearance) {
	participant := func(position int) (string, int32, float64) {
		suffix := strconv.Itoa(position)
		return row.text("participant_bin_" + suffix),
			int32(row.integer("participant_" + suffix + "_total")),
			row.number("participant_" + suffix + "_percentage")
	}
	first, firstTotal, firstPercentage := participant(1)
	second, secondTotal, secondPercentage := participant(2)
	details := companyindicators.FrequentCobiddersAppearance{
		JointTenderCount:       int32(row.integer("joint_tender_count")),
		ParticipantTotal:       firstTotal,
		ParticipantPercentage:  firstPercentage,
		CounterpartyPercentage: secondPercentage,
		MaxPercentage:          row.number("max_percentage"),
	}
	switch third, thirdTotal, thirdPercentage := participant(3); {
	case bin == second:
		details.ParticipantTotal, details.ParticipantPercentage = secondTotal, secondPercentage
		details.CounterpartyPercentage = firstPercentage
		return first, details
	case size == 3 && bin == third:
		details.ParticipantTotal, details.ParticipantPercentage = thirdTotal, thirdPercentage
		details.CounterpartyPercentage = details.MaxPercentage
		return first + "," + second, details
	default:
		return second, details
	}
}

package analytics

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/owsjournalshadow"
)

const (
	companiesTable          = "companies"
	contractsTable          = "contracts"
	contractActsTable       = "contract_acts"
	contractPaymentsTable   = "contract_payments"
	tenderParticipantsTable = "tender_participants"

	// noFinYear is the year filter that keeps every financial year.
	noFinYear = 0

	// A chain of amendments and its acts and payments are far smaller; the
	// limit only stops a read from growing without bound.
	maxChainRows = 10_000

	// Timestamps are formatted as the pages and workbooks have always shown
	// them: the instant in UTC.
	contractTimeLayout  = "2006-01-02 15:04:05-07"
	executionTimeLayout = "2006-01-02T15:04:05-07:00"
)

// FactReads serves procurement facts from the published analytics build. They are
// as of that build, like the indicators shown next to them.
//
// Tables without a region are read with an all-regions scope, after the rows
// they belong to were read under the caller's scope. Such a reader goes
// through consistent, so the scope is checked on the build the children come
// from.
type FactReads struct {
	client *Client
}

// FactReads returns the facts adapter.
func (c *Client) FactReads() *FactReads {
	return &FactReads{client: c}
}

// consistent returns these reads on one build; see Client.consistent.
func (r *FactReads) consistent(ctx context.Context) (*FactReads, error) {
	client, err := r.client.consistent(ctx)
	if err != nil {
		return nil, err
	}
	return &FactReads{client: client}, nil
}

// GetByBIN returns a company's card, or nil when no contract named it.
func (r *FactReads) GetByBIN(ctx context.Context, bin string) (*company.Company, error) {
	companies, err := r.ListByBINs(ctx, []string{bin})
	if err != nil {
		return nil, err
	}
	return companies[bin], nil
}

// ListByBINs returns the cards of the companies that exist, by BIN.
func (r *FactReads) ListByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error) {
	result := make(map[string]*company.Company, len(bins))
	for batch := range slices.Chunk(slices.Clone(bins), maxPageSize) {
		page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
			Table: companiesTable, Scope: allRegions(),
			Where: []*analyticsv1.Clause{anyOf(condition("bin", analyticsv1.Operator_OPERATOR_IN, textValues(batch...)...))},
			Page:  &analyticsv1.Page{Limit: uint32(len(batch))},
		})
		if err != nil {
			return nil, err
		}
		for _, row := range page.records {
			card := companyCardOf(row)
			result[card.BIN] = &card
		}
	}
	return result, nil
}

// GetCompanyNames returns the Russian name of each company that exists.
func (r *FactReads) GetCompanyNames(ctx context.Context, bins []string) (map[string]string, error) {
	companies, err := r.ListByBINs(ctx, bins)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(companies))
	for bin, card := range companies {
		names[bin] = card.NameRu
	}
	return names, nil
}

func companyCardOf(row record) company.Company {
	return company.Company{
		PID: row.integer("pid"), BIN: row.text("bin"),
		NameRu: row.text("name_ru"), FullNameRu: row.text("full_name_ru"),
		NameKk: row.text("name_kk"), FullNameKk: row.text("full_name_kk"),
		Email: row.text("email"), Phone: row.text("phone"), Website: row.text("website"),
		CountryCode: row.text("country_code"), Qvazi: row.flagInt("qvazi"), Customer: row.flagInt("customer"),
		Organizer: row.flagInt("organizer"), MarkNationalCompany: row.flagInt("mark_national_company"),
		Year: int(row.integer("year")), Supplier: row.flagInt("supplier"), TypeSupplier: int(row.integer("type_supplier")),
	}
}

// GetJointBidderContracts returns one page of the contracts of the tenders
// every given company applied to, newest first, and how many there are.
func (r *FactReads) GetJointBidderContracts(
	ctx context.Context,
	bins []string,
	year int32,
	month *int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	reads, err := r.consistent(ctx)
	if err != nil {
		return nil, 0, err
	}
	tenders, err := reads.jointTenders(ctx, normalizedBINs(bins))
	if err != nil {
		return nil, 0, err
	}
	if len(tenders) == 0 {
		return []contract.Contract{}, 0, nil
	}

	where := []*analyticsv1.Clause{anyOf(condition("trd_buy_id", analyticsv1.Operator_OPERATOR_IN, integerValues(tenders)...))}
	if year != noFinYear {
		where = append(where, anyOf(condition("fin_year", analyticsv1.Operator_OPERATOR_IN, integerValues([]int32{year})...)))
	}
	if month != nil {
		where = append(where, anyOf(condition("crdate", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues([]int32{*month})...)))
	}
	page, err := reads.client.query(ctx, &analyticsv1.QueryRequest{
		Table: contractsTable, Scope: regionScope(regions), Where: where,
		OrderBy:   []*analyticsv1.Order{{Column: "crdate", Direction: analyticsv1.SortDirection_SORT_DIRECTION_DESC}},
		Page:      &analyticsv1.Page{Limit: uint32(limit), Offset: uint64(offset)},
		WithTotal: true,
	})
	if err != nil {
		return nil, 0, err
	}
	contracts := make([]contract.Contract, 0, len(page.records))
	for _, row := range page.records {
		contracts = append(contracts, contractOf(row))
	}
	return contracts, int64(page.total), nil
}

// jointTenders returns the tenders every company applied to.
func (r *FactReads) jointTenders(ctx context.Context, bins []string) ([]int64, error) {
	if len(bins) == 0 {
		return nil, nil
	}
	var tenders []int64
	for {
		page, err := r.client.aggregate(ctx, &analyticsv1.AggregateRequest{
			Table: tenderParticipantsTable, Scope: allRegions(),
			Where:   []*analyticsv1.Clause{anyOf(condition("supplier_bin", analyticsv1.Operator_OPERATOR_IN, textValues(bins...)...))},
			GroupBy: []string{"trd_buy_id"},
			Measures: []*analyticsv1.Measure{{
				Name: "companies", Function: analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_COUNT_DISTINCT,
				Columns: []string{"supplier_bin"},
			}},
			Having: []*analyticsv1.Clause{anyOf(condition("companies", analyticsv1.Operator_OPERATOR_IN, integerValues([]int{len(bins)})...))},
			Page:   &analyticsv1.Page{Limit: maxPageSize, Offset: uint64(len(tenders))},
		})
		if err != nil {
			return nil, err
		}
		for _, row := range page.records {
			tenders = append(tenders, row.integer("trd_buy_id"))
		}
		if len(page.records) < maxPageSize {
			return tenders, nil
		}
	}
}

func normalizedBINs(bins []string) []string {
	normalized := make([]string, 0, len(bins))
	for _, bin := range bins {
		bin = strings.TrimSpace(bin)
		if bin != "" && !slices.Contains(normalized, bin) {
			normalized = append(normalized, bin)
		}
	}
	return normalized
}

func contractOf(row record) contract.Contract {
	return contract.Contract{
		ID: row.integer("id"), ContractNumberSys: row.text("contract_number_sys"),
		CrDate: contractTime(row.time("crdate")), LastUpdateDate: contractTime(row.time("last_update_date")),
		ContractSum: row.number("contract_sum"), FaktSum: row.number("fakt_sum"),
		RootID: row.integer("root_id"), ParentID: row.integer("parent_id"), FinYear: int(row.integer("fin_year")),
		CustomerBIN: row.text("customer_bin"), SupplierBIN: row.text("supplier_bin"),
		CustomerLegalAddress: row.text("customer_legal_address"), SupplierLegalAddress: row.text("supplier_legal_address"),
		RegionID: int32(row.integer("region_id")), FaktTradeName: row.text("fakt_trade_name"),
		FaktTradeNameKk: row.text("fakt_trade_name_kk"),
	}
}

func contractTime(at *time.Time) string {
	if at == nil {
		return ""
	}
	return at.UTC().Format(contractTimeLayout)
}

func executionTime(at *time.Time) string {
	if at == nil {
		return ""
	}
	return at.UTC().Format(executionTimeLayout)
}

// exportContractColumns are the columns of the contracts sheet; a country-wide
// export reads and spools every one of them for every contract.
var exportContractColumns = []string{
	"id", "contract_number_sys", "crdate", "last_update_date", "contract_sum", "fakt_sum", "root_id", "parent_id",
	"fin_year", "customer_bin", "supplier_bin", "customer_legal_address", "supplier_legal_address", "region_id",
	"fakt_trade_name",
}

// ListContracts returns the contracts after an identifier, in identifier
// order, for the all-indicators export.
func (r *FactReads) ListContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]contract.Contract, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: contractsTable, Scope: scopeOf(filter.Regions), Where: exportContractClauses(filter, afterID, false),
		Columns: exportContractColumns,
		OrderBy: []*analyticsv1.Order{{Column: "id", Direction: analyticsv1.SortDirection_SORT_DIRECTION_ASC}},
		Page:    &analyticsv1.Page{Limit: uint32(limit)},
	})
	if err != nil {
		return nil, err
	}
	contracts := make([]contract.Contract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, contractOf(row))
	}
	return contracts, nil
}

// ListContractPayments returns the payments after a position, in (contract,
// ordinal) order, of the contracts the filter selects. The ordinal tells apart
// payments of one contract, which may share a date. Payments have no region or
// year of their own, so the contracts are read first, a page at a time, and
// each page's payments follow. An afterContractID of zero starts from the top.
func (r *FactReads) ListContractPayments(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterContractID int64,
	afterOrdinal int64,
	limit int32,
) ([]contract.Payment, error) {
	reads, err := r.consistent(ctx)
	if err != nil {
		return nil, err
	}
	payments := make([]contract.Payment, 0, limit)
	cursor, resume := afterContractID, afterContractID != 0
	for {
		// The cursor's own contract may have payments left.
		ids, idsErr := reads.exportContractIDs(ctx, filter, cursor, resume)
		if idsErr != nil {
			return nil, idsErr
		}
		if len(ids) == 0 {
			return payments, nil
		}
		where := []*analyticsv1.Clause{anyOf(condition("contract_id", analyticsv1.Operator_OPERATOR_IN, integerValues(ids)...))}
		if resume {
			where = append(where, anyOf(
				condition("contract_id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{cursor})...),
				condition("ordinal", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterOrdinal})...),
			))
		}
		rows, rowsErr := reads.client.queryRows(ctx, &analyticsv1.QueryRequest{
			Table: contractPaymentsTable, Scope: allRegions(), Where: where,
			Columns: []string{"contract_id", "ordinal", "pay_date", "pay_sum"},
			Page:    &analyticsv1.Page{Limit: uint32(limit) - uint32(len(payments))},
		})
		if rowsErr != nil {
			return nil, rowsErr
		}
		for _, row := range rows {
			payments = append(payments, contract.Payment{
				ContractID: row.integer("contract_id"),
				Ordinal:    row.integer("ordinal"),
				PayDate:    contractTime(row.time("pay_date")),
				PaySum:     row.number("pay_sum"),
			})
		}
		if len(payments) == int(limit) || len(ids) < maxPageSize {
			return payments, nil
		}
		cursor, resume = ids[len(ids)-1], false
	}
}

// exportContractIDs returns one page of the contracts the filter selects,
// after an identifier and optionally including it.
func (r *FactReads) exportContractIDs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	inclusive bool,
) ([]int64, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table: contractsTable, Scope: scopeOf(filter.Regions), Where: exportContractClauses(filter, afterID, inclusive),
		Columns: []string{"id"},
		OrderBy: []*analyticsv1.Order{{Column: "id", Direction: analyticsv1.SortDirection_SORT_DIRECTION_ASC}},
		Page:    &analyticsv1.Page{Limit: maxPageSize},
	})
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(page.records))
	for _, row := range page.records {
		ids = append(ids, row.integer("id"))
	}
	return ids, nil
}

func exportContractClauses(filter export.GetIndicatorFilter, afterID int64, inclusive bool) []*analyticsv1.Clause {
	operator := analyticsv1.Operator_OPERATOR_GREATER
	if inclusive {
		operator = analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL
	}
	where := []*analyticsv1.Clause{anyOf(condition("id", operator, integerValues([]int64{afterID})...))}
	if len(filter.Years) > 0 {
		where = append(where, anyOf(condition("fin_year", analyticsv1.Operator_OPERATOR_IN, integerValues(filter.Years)...)))
	}
	if len(filter.Months) > 0 {
		where = append(where, anyOf(condition("crdate", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(filter.Months)...)))
	}
	if len(filter.TradeMethods) > 0 {
		where = append(where, anyOf(condition("fakt_trade_name", analyticsv1.Operator_OPERATOR_IN, textValues(filter.TradeMethods...)...)))
	}
	search := filter.SearchText
	for _, party := range []struct{ column, bin, text string }{
		{"customer_bin", search.CustomerBIN, search.Customer},
		{"supplier_bin", search.SupplierBIN, search.Supplier},
	} {
		if party.bin != "" {
			where = append(where, anyOf(condition(party.column, analyticsv1.Operator_OPERATOR_CONTAINS, textValues(party.bin)...)))
		}
		// The free-text search also matches names, which contracts do not
		// store: only a number can be a BIN.
		if isDigits(party.text) {
			where = append(where, anyOf(condition(party.column, analyticsv1.Operator_OPERATOR_CONTAINS, textValues(party.text)...)))
		}
	}
	return where
}

// contractNumbers returns the numbers of the contracts that exist. It reads
// across regions, so its callers pass contracts their caller may see.
func (r *FactReads) contractNumbers(ctx context.Context, ids []int64) (map[int64]string, error) {
	numbers := make(map[int64]string, len(ids))
	for batch := range slices.Chunk(slices.Clone(ids), maxPageSize) {
		page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
			Table: contractsTable, Scope: allRegions(),
			Where:   []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues(batch)...))},
			Columns: []string{"id", "contract_number_sys"},
			Page:    &analyticsv1.Page{Limit: uint32(len(batch))},
		})
		if err != nil {
			return nil, err
		}
		for _, row := range page.records {
			numbers[row.integer("id")] = row.text("contract_number_sys")
		}
	}
	return numbers, nil
}

// ContractStates returns the stored state of the contracts that exist.
func (r *FactReads) ContractStates(ctx context.Context, ids []int64) (map[int64]owsjournalshadow.ContractState, error) {
	states := make(map[int64]owsjournalshadow.ContractState, len(ids))
	for batch := range slices.Chunk(slices.Clone(ids), maxPageSize) {
		page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
			Table: contractsTable, Scope: allRegions(),
			Where:   []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues(batch)...))},
			Columns: []string{"id", "last_update_date", "deleted"},
			Page:    &analyticsv1.Page{Limit: uint32(len(batch))},
		})
		if err != nil {
			return nil, err
		}
		for _, row := range page.records {
			state := owsjournalshadow.ContractState{Deleted: row.flag("deleted")}
			if at := row.time("last_update_date"); at != nil {
				state.LastUpdateDate = *at
			}
			states[row.integer("id")] = state
		}
	}
	return states, nil
}

// GetExecutionDetails returns how a contract was executed: the contract, the
// amendments of its chain, and the chain's acts and payments.
func (r *FactReads) GetExecutionDetails(
	ctx context.Context,
	contractID int64,
	allowedRegionIDs []int64,
) (suspiciouscontracts.ExecutionDetails, error) {
	regions := make([]int32, 0, len(allowedRegionIDs))
	for _, id := range allowedRegionIDs {
		regions = append(regions, int32(id))
	}
	scope := regionScope(regions)
	reads, err := r.consistent(ctx)
	if err != nil {
		return suspiciouscontracts.ExecutionDetails{}, err
	}

	page, err := reads.client.query(ctx, &analyticsv1.QueryRequest{
		Table: contractsTable, Scope: scope,
		Where: []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{contractID})...))},
		Page:  &analyticsv1.Page{Limit: 1},
	})
	if err != nil {
		return suspiciouscontracts.ExecutionDetails{}, err
	}
	if len(page.records) == 0 {
		return suspiciouscontracts.ExecutionDetails{}, suspiciouscontracts.ErrContractNotFound
	}
	row := page.records[0]
	details := suspiciouscontracts.ExecutionDetails{
		ContractID: row.integer("id"), StatusID: row.integer("ref_contract_status_id"),
		StatusName: row.text("ref_contract_status_name"), StatusNameKk: row.text("ref_contract_status_name_kk"),
		Deleted: row.flag("deleted"), ActualSum: row.number("fakt_sum"),
		CancellationBasisID: row.integer("ref_contract_cancel_id"),
		CancellationBasis:   row.text("ref_contract_cancel_name"), CancellationBasisKk: row.text("ref_contract_cancel_name_kk"),
		SignedAt: executionTime(row.time("sign_date")), ElectronicEndAt: executionTime(row.time("ec_end_date")),
		PlannedExecutionAt: executionTime(row.time("plan_exec_date")), ActualExecutionAt: executionTime(row.time("fakt_exec_date")),
		EndedAt: executionTime(row.time("contract_end_date")), Currency: row.text("ref_currency_code"),
		ExchangeRate: row.number("exchange_rate"),
	}

	chain, err := reads.chain(ctx, chainRoot(row), scope)
	if err != nil {
		return suspiciouscontracts.ExecutionDetails{}, err
	}
	ids := make([]int64, 0, len(chain))
	details.Amendments = make([]suspiciouscontracts.Amendment, 0, len(chain))
	for _, link := range chain {
		ids = append(ids, link.integer("id"))
		details.Amendments = append(details.Amendments, suspiciouscontracts.Amendment{
			ContractID: link.integer("id"), ParentID: link.integer("parent_id"),
			ContractTypeID: link.integer("ref_contract_type_id"), ContractSum: link.number("contract_sum"),
			ActualSum: link.number("fakt_sum"), StatusID: link.integer("ref_contract_status_id"),
			StatusName: link.text("ref_contract_status_name"), StatusNameKk: link.text("ref_contract_status_name_kk"),
			SignedAt: executionTime(link.time("sign_date")), UpdatedAt: executionTime(link.time("last_update_date")),
			Deleted: link.flag("deleted"),
		})
	}
	details.Events, err = reads.executionEvents(ctx, ids)
	if err != nil {
		return suspiciouscontracts.ExecutionDetails{}, err
	}
	return details, nil
}

// chainRoot is the first contract of the chain a contract belongs to.
func chainRoot(row record) int64 {
	if root := row.integer("root_id"); root > 0 {
		return root
	}
	return row.integer("id")
}

// chain returns the contracts of a chain the scope allows, unsigned ones
// first, then by signing date and identifier.
func (r *FactReads) chain(ctx context.Context, root int64, scope *analyticsv1.Scope) ([]record, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: contractsTable, Scope: scope,
		Where: []*analyticsv1.Clause{anyOf(
			condition("root_id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{root})...),
			condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{root})...),
		)},
		Page: &analyticsv1.Page{Limit: maxChainRows},
	})
	if err != nil {
		return nil, err
	}
	// The conditions also match a contract whose identifier is the root but
	// which itself belongs to another chain.
	rows = slices.DeleteFunc(rows, func(row record) bool { return chainRoot(row) != root })
	slices.SortStableFunc(rows, func(a, b record) int {
		left, right := a.time("sign_date"), b.time("sign_date")
		switch {
		case left == nil && right == nil:
		case left == nil:
			return -1
		case right == nil:
			return 1
		default:
			if order := left.Compare(*right); order != 0 {
				return order
			}
		}
		return cmp.Compare(a.integer("id"), b.integer("id"))
	})
	return rows, nil
}

// executionEvents returns the payments and acts of contracts by date; events
// without a date come last.
func (r *FactReads) executionEvents(ctx context.Context, ids []int64) ([]suspiciouscontracts.ExecutionEvent, error) {
	if len(ids) == 0 {
		return []suspiciouscontracts.ExecutionEvent{}, nil
	}
	ofContracts := []*analyticsv1.Clause{anyOf(condition("contract_id", analyticsv1.Operator_OPERATOR_IN, integerValues(ids)...))}
	var (
		payments []record
		acts     []record
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		payments, err = r.client.queryRows(gctx, &analyticsv1.QueryRequest{
			Table: contractPaymentsTable, Scope: allRegions(), Where: ofContracts, Page: &analyticsv1.Page{Limit: maxChainRows},
		})
		return err
	})
	g.Go(func() error {
		var err error
		acts, err = r.client.queryRows(gctx, &analyticsv1.QueryRequest{
			Table: contractActsTable, Scope: allRegions(),
			Where: append(slices.Clone(ofContracts), anyOf(condition("is_deleted", analyticsv1.Operator_OPERATOR_IN, flagValue(false)))),
			Page:  &analyticsv1.Page{Limit: maxChainRows},
		})
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	events := make([]suspiciouscontracts.ExecutionEvent, 0, len(payments)+len(acts))
	for _, row := range payments {
		events = append(events, suspiciouscontracts.ExecutionEvent{
			Type: "payment", SourceID: row.integer("id"), ContractID: row.integer("contract_id"),
			Date: executionTime(row.time("pay_date")), Amount: row.number("pay_sum"),
			Currency: row.text("currency"), ExchangeRate: row.number("rate"),
		})
	}
	for _, row := range acts {
		date := row.time("approve_date")
		if date == nil {
			date = row.time("akt_date")
		}
		if date == nil {
			date = row.time("create_date_act")
		}
		events = append(events, suspiciouscontracts.ExecutionEvent{
			Type: "act", SourceID: row.integer("id"), ContractID: row.integer("contract_id"),
			Date: executionTime(date), Number: row.text("number_act"), StatusID: row.integer("status_id"),
			StatusName: row.text("status_name_ru"), StatusNameKk: row.text("status_name_kk"),
			Revoked: row.time("revoke_date") != nil, OverdueDays: int32(row.integer("day_overdue")),
			FineSum: row.number("sum_fine"),
		})
	}
	slices.SortStableFunc(events, func(a, b suspiciouscontracts.ExecutionEvent) int {
		if (a.Date == "") != (b.Date == "") {
			if a.Date == "" {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(a.Date, b.Date), cmp.Compare(a.Type, b.Type), cmp.Compare(a.SourceID, b.SourceID))
	})
	return events, nil
}

// regionScope turns an explicit list of regions into a scope; an empty list
// means every region.
func regionScope(regions []int32) *analyticsv1.Scope {
	if len(regions) == 0 {
		return allRegions()
	}
	return &analyticsv1.Scope{Regions: &analyticsv1.Scope_Allowed{Allowed: &analyticsv1.RegionList{RegionIds: regions}}}
}

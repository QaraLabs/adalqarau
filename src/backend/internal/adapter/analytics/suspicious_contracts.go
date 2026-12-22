package analytics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/types/known/timestamppb"

	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	suspiciousContractsTable = "suspicious_contracts"
	// The API's page size: 50 unless asked for, and at most 100.
	suspiciousContractsDefaultPageSize = 50
	suspiciousContractsMaxPageSize     = 100
	// The table lists at most this many bidders of a tender.
	suspiciousContractsParticipantLimit = 500
)

// ErrSuspiciousContractHydrationLimitExceeded reports a contract whose tender
// has more bidders than the table lists. The page is refused rather than
// shown with a silently shortened list, as PostgreSQL refuses it.
var ErrSuspiciousContractHydrationLimitExceeded = errors.New("suspicious contract hydration limit exceeded")

// suspiciousContractsExportColumns are what the export batch shows.
var suspiciousContractsExportColumns = []string{
	"id", "contract_number", "customer_bin", "supplier_bin", "contract_sum",
	"status_id", "score", "risk_level", "top_reasons", "last_update_date",
}

// SuspiciousContractReads serves the reads of the review-priority score from
// the published analytics build: the scored list, its export, and its filter
// options. Score history, execution details, and indicator weights are not
// in the build.
type SuspiciousContractReads struct {
	client *Client
}

// SuspiciousContractReads returns the review-priority score's read adapter.
func (c *Client) SuspiciousContractReads() *SuspiciousContractReads {
	return &SuspiciousContractReads{client: c}
}

// ListContracts returns one page of scored contracts, the number matching
// the filter, and when the build they come from was published.
//
// A contract is listed in a preventive status or, without any, in a status
// that is not final, as PostgreSQL lists it.
func (r *SuspiciousContractReads) ListContracts(
	ctx context.Context,
	filter suspiciouscontracts.ListFilter,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) ([]suspiciouscontracts.Contract, int64, *time.Time, error) {
	scope, matchable := suspiciousContractsScope(filter.AllowedRegionIDs, suspiciousContractsInt64s(filter.RegionIDs), suspiciousContractsRegion(filter.RegionID))
	if !matchable {
		publishedAt, err := r.client.publishedAt(ctx)
		return []suspiciouscontracts.Contract{}, 0, publishedAt, err
	}

	pageNumber := max(filter.Page, 1)
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = suspiciousContractsDefaultPageSize
	}
	pageSize = min(pageSize, suspiciousContractsMaxPageSize)

	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:     suspiciousContractsTable,
		Scope:     scope,
		Where:     suspiciousContractsListClauses(filter, preventiveStatusIDs, finalStatusIDs),
		OrderBy:   suspiciousContractsOrder(filter.SortBy, filter.SortOrder),
		Page:      &analyticsv1.Page{Limit: uint32(pageSize), Offset: uint64(pageNumber-1) * uint64(pageSize)},
		WithTotal: true,
	})
	if err != nil {
		return nil, 0, nil, err
	}

	items := make([]suspiciouscontracts.Contract, 0, len(page.records))
	for _, row := range page.records {
		item, mapErr := suspiciousContract(row)
		if mapErr != nil {
			return nil, 0, nil, mapErr
		}
		items = append(items, item)
	}
	return items, int64(page.total), page.publishedAt, nil
}

// ListExportBatch returns up to limit scored contracts after the contract
// afterID in the order highest score, latest change, then lowest identifier,
// with the fields the export shows. It applies the filters PostgreSQL's
// export applies, which are fewer than the list's: no requested statuses,
// review band, exact BINs, dates, or single region.
func (r *SuspiciousContractReads) ListExportBatch(
	ctx context.Context,
	filter suspiciouscontracts.ListFilter,
	allowedRegionIDs []int64,
	afterID int64,
	limit int32,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) ([]suspiciouscontracts.Contract, error) {
	scope, matchable := suspiciousContractsScope(allowedRegionIDs, suspiciousContractsInt64s(filter.RegionIDs))
	if !matchable || limit <= 0 {
		return []suspiciouscontracts.Contract{}, nil
	}

	where := suspiciousContractsExportClauses(filter, preventiveStatusIDs, finalStatusIDs)
	if afterID != 0 {
		after, found, err := r.exportCursor(ctx, scope, afterID)
		if err != nil {
			return nil, err
		}
		if !found {
			// PostgreSQL compares with the missing cursor's values, which
			// matches nothing.
			return []suspiciouscontracts.Contract{}, nil
		}
		where = append(where, after...)
	}

	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   suspiciousContractsTable,
		Scope:   scope,
		Where:   where,
		Columns: suspiciousContractsExportColumns,
		OrderBy: []*analyticsv1.Order{order("score", true), order("last_update_date", true)},
		Page:    &analyticsv1.Page{Limit: uint32(limit)},
	})
	if err != nil {
		return nil, err
	}
	items := make([]suspiciouscontracts.Contract, 0, len(rows))
	for _, row := range rows {
		items = append(items, suspiciouscontracts.Contract{
			ContractID:     row.integer("id"),
			ContractNumber: row.text("contract_number"),
			CustomerBIN:    row.text("customer_bin"),
			SupplierBIN:    row.text("supplier_bin"),
			ContractSum:    row.number("contract_sum"),
			StatusID:       row.integer("status_id"),
			Score:          int(row.integer("score")),
			RiskLevel:      row.text("risk_level"),
			TopReasons:     suspiciousContractsTexts(row.texts("top_reasons")),
			LastUpdateDate: suspiciousContractsInstant(row.time("last_update_date")),
		})
	}
	return items, nil
}

// exportCursor returns the clauses that select the contracts ordered after
// the contract afterID, or false when that contract is not in the table. The
// order is score descending, last change descending, then identifier
// ascending, written as clauses that must all hold:
//
//	score <= s
//	score < s OR changed <= c
//	score < s OR changed < c OR id > afterID
func (r *SuspiciousContractReads) exportCursor(
	ctx context.Context,
	scope *analyticsv1.Scope,
	afterID int64,
) ([]*analyticsv1.Clause, bool, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:   suspiciousContractsTable,
		Scope:   scope,
		Where:   []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{afterID})...))},
		Columns: []string{"score", "last_update_date"},
		Page:    &analyticsv1.Page{Limit: 1},
	})
	if err != nil {
		return nil, false, err
	}
	if len(page.records) == 0 {
		return nil, false, nil
	}
	cursor := page.records[0]
	score := integerValues([]int64{cursor.integer("score")})
	changed := suspiciousContractsTimeValue(suspiciousContractsInstant(cursor.time("last_update_date")))
	return []*analyticsv1.Clause{
		anyOf(condition("score", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, score...)),
		anyOf(
			condition("score", analyticsv1.Operator_OPERATOR_LESS, score...),
			condition("last_update_date", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, changed),
		),
		anyOf(
			condition("score", analyticsv1.Operator_OPERATOR_LESS, score...),
			condition("last_update_date", analyticsv1.Operator_OPERATOR_LESS, changed),
			condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...),
		),
	}, true, nil
}

// ListFilterOptions returns the financial years, newest first, and the
// procurement methods, in alphabetical order, of the scored contracts. They
// are read across all regions, as PostgreSQL reads them: they describe which
// values exist, not which contracts a user may see.
func (r *SuspiciousContractReads) ListFilterOptions(ctx context.Context) ([]int32, []string, error) {
	var (
		yearRows   []record
		methodRows []record
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		yearRows, err = r.client.distinct(gctx, suspiciousContractsTable, "year", true)
		return err
	})
	g.Go(func() error {
		var err error
		methodRows, err = r.client.distinct(gctx, suspiciousContractsTable, "fakt_trade_name", false)
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, nil, err
	}
	years := make([]int32, 0, len(yearRows))
	for _, row := range yearRows {
		if row.has("year") {
			years = append(years, int32(row.integer("year")))
		}
	}
	methods := make([]string, 0, len(methodRows))
	for _, row := range methodRows {
		if method := row.text("fakt_trade_name"); method != "" {
			methods = append(methods, method)
		}
	}
	return years, methods, nil
}

// ScoringBackfillInProgress reports whether scores are still missing. A
// build is published whole, so scores are missing only while nothing has
// been published.
func (r *SuspiciousContractReads) ScoringBackfillInProgress(ctx context.Context) (bool, error) {
	publishedAt, err := r.client.publishedAt(ctx)
	if err != nil {
		return false, err
	}
	return publishedAt == nil, nil
}

// LastUpdatedAt returns when the build whose scores are served was
// published, or nil before the first one.
func (r *SuspiciousContractReads) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// suspiciousContractsScope intersects the region sets that apply. An empty
// set does not restrict. It reports false when the sets have no region in
// common, so that nothing needs to be read.
func suspiciousContractsScope(sets ...[]int64) (*analyticsv1.Scope, bool) {
	var allowed []int32
	restricted := false
	for _, set := range sets {
		if len(set) == 0 {
			continue
		}
		if !restricted {
			restricted = true
			for _, id := range set {
				if !slices.Contains(allowed, int32(id)) {
					allowed = append(allowed, int32(id))
				}
			}
			continue
		}
		allowed = slices.DeleteFunc(allowed, func(id int32) bool { return !slices.Contains(set, int64(id)) })
	}
	if !restricted {
		return allRegions(), true
	}
	if len(allowed) == 0 {
		return nil, false
	}
	return &analyticsv1.Scope{Regions: &analyticsv1.Scope_Allowed{Allowed: &analyticsv1.RegionList{RegionIds: allowed}}}, true
}

func suspiciousContractsRegion(regionID *int) []int64 {
	if regionID == nil {
		return nil
	}
	return []int64{int64(*regionID)}
}

func suspiciousContractsInt64s(values []int32) []int64 {
	converted := make([]int64, 0, len(values))
	for _, value := range values {
		converted = append(converted, int64(value))
	}
	return converted
}

// suspiciousContractsListClauses converts the list's filter. Regions are not
// conditions: they travel in the scope.
func suspiciousContractsListClauses(
	filter suspiciouscontracts.ListFilter,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) []*analyticsv1.Clause {
	in := analyticsv1.Operator_OPERATOR_IN
	clauses := suspiciousContractsSharedClauses(filter, preventiveStatusIDs, finalStatusIDs,
		strings.TrimSpace(filter.CustomerName), strings.TrimSpace(filter.SupplierName))

	if len(filter.StatusIDs) > 0 {
		clauses = append(clauses, anyOf(condition("status_id", in, integerValues(filter.StatusIDs)...)))
	}
	if filter.ContractID != nil {
		clauses = append(clauses, anyOf(condition("id", in, integerValues([]int64{*filter.ContractID})...)))
	}
	if filter.FromDate != nil {
		clauses = append(clauses, anyOf(condition("last_update_date", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL,
			suspiciousContractsTimeValue(*filter.FromDate))))
	}
	if filter.ToDate != nil {
		clauses = append(clauses, anyOf(condition("last_update_date", analyticsv1.Operator_OPERATOR_LESS,
			suspiciousContractsTimeValue(*filter.ToDate))))
	}
	if filter.RiskLevel != "" {
		clauses = append(clauses, anyOf(condition("risk_level", in, textValues(strings.ToLower(filter.RiskLevel))...)))
	}
	if filter.CustomerBIN != "" {
		clauses = append(clauses, anyOf(condition("customer_bin", in, textValues(filter.CustomerBIN)...)))
	}
	if filter.SupplierBIN != "" {
		clauses = append(clauses, anyOf(condition("supplier_bin", in, textValues(filter.SupplierBIN)...)))
	}
	if filter.FaktTradeMethod != "" {
		clauses = append(clauses, anyOf(condition("fakt_trade_name", in, textValues(filter.FaktTradeMethod)...)))
	}
	return clauses
}

// suspiciousContractsExportClauses converts the export's filter, in which a
// BIN searches like a name when no name is given.
func suspiciousContractsExportClauses(
	filter suspiciouscontracts.ListFilter,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) []*analyticsv1.Clause {
	return suspiciousContractsSharedClauses(filter, preventiveStatusIDs, finalStatusIDs,
		suspiciousContractsFirstText(filter.CustomerName, filter.CustomerBIN),
		suspiciousContractsFirstText(filter.SupplierName, filter.SupplierBIN))
}

// suspiciousContractsSharedClauses converts what the list and the export
// filter alike.
func suspiciousContractsSharedClauses(
	filter suspiciouscontracts.ListFilter,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
	customerSearch string,
	supplierSearch string,
) []*analyticsv1.Clause {
	in, contains := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS
	var clauses []*analyticsv1.Clause

	switch {
	case len(preventiveStatusIDs) > 0:
		clauses = append(clauses, anyOf(condition("status_id", in, integerValues(preventiveStatusIDs)...)))
	case len(finalStatusIDs) > 0:
		clauses = append(clauses, anyOf(condition("status_id", analyticsv1.Operator_OPERATOR_NOT_IN, integerValues(finalStatusIDs)...)))
	}
	if len(filter.Years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(filter.Years)...)))
	}
	if len(filter.Months) > 0 {
		clauses = append(clauses, anyOf(condition("contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(filter.Months)...)))
	}
	if len(filter.TradeMethods) > 0 {
		clauses = append(clauses, anyOf(condition("fakt_trade_name", in, textValues(filter.TradeMethods...)...)))
	}
	if filter.MinScore != nil {
		clauses = append(clauses, anyOf(condition("score", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL,
			integerValues([]int{*filter.MinScore})...)))
	}
	if filter.MaxScore != nil {
		clauses = append(clauses, anyOf(condition("score", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL,
			integerValues([]int{*filter.MaxScore})...)))
	}
	if customerSearch != "" {
		clauses = append(clauses, anyOf(
			condition("customer_bin", contains, textValues(customerSearch)...),
			condition("customer_name", contains, textValues(customerSearch)...),
		))
	}
	if supplierSearch != "" {
		clauses = append(clauses, anyOf(
			condition("supplier_bin", contains, textValues(supplierSearch)...),
			condition("supplier_name", contains, textValues(supplierSearch)...),
		))
	}
	if filter.ContractID != nil {
		// The identifier is the contract's or its tender's.
		id := integerValues([]int64{*filter.ContractID})
		clauses = append(clauses, anyOf(condition("id", in, id...), condition("trd_buy_id", in, id...)))
	}
	if tender := strings.TrimSpace(filter.TenderID); tender != "" {
		// Part of the contract's identifier, its tender's, or its number.
		clauses = append(clauses, anyOf(
			condition("id_text", contains, textValues(tender)...),
			condition("trd_buy_id_text", contains, textValues(tender)...),
			condition("contract_number", contains, textValues(tender)...),
		))
	}
	return clauses
}

// suspiciousContractsOrder sorts by the field asked for, score by default
// and descending unless ascending is asked for, then latest change first.
// The analytics service appends the identifier, ascending, as PostgreSQL's last key.
func suspiciousContractsOrder(sortBy, sortOrder string) []*analyticsv1.Order {
	descending := !strings.EqualFold(sortOrder, "asc")
	switch sortBy {
	case "lastUpdateDate":
		return []*analyticsv1.Order{order("last_update_date", descending)}
	case "contractSum":
		return []*analyticsv1.Order{order("contract_sum", descending), order("last_update_date", true)}
	default:
		return []*analyticsv1.Order{order("score", descending), order("last_update_date", true)}
	}
}

// suspiciousContract maps one row of the list. It refuses a contract whose
// bidders do not all fit in the table's list.
func suspiciousContract(row record) (suspiciouscontracts.Contract, error) {
	id := row.integer("id")
	if row.integer("participant_total") > suspiciousContractsParticipantLimit {
		return suspiciouscontracts.Contract{}, fmt.Errorf(
			"analytics: %w: contract %d has more than %d participants",
			ErrSuspiciousContractHydrationLimitExceeded, id, suspiciousContractsParticipantLimit)
	}

	breakdown := []suspiciouscontracts.FactorBreakdown{}
	if text := row.text("factor_breakdown"); text != "" {
		if err := json.Unmarshal([]byte(text), &breakdown); err != nil {
			return suspiciouscontracts.Contract{}, fmt.Errorf("analytics: decode breakdown of suspicious contract %d: %w", id, err)
		}
	}

	reasons := []suspiciouscontracts.Reason{}
	if text := row.text("reason_details"); text != "" {
		if err := json.Unmarshal([]byte(text), &reasons); err != nil {
			return suspiciouscontracts.Contract{}, fmt.Errorf("analytics: decode reasons of suspicious contract %d: %w", id, err)
		}
	}

	return suspiciouscontracts.Contract{
		ContractID:       id,
		ContractNumber:   row.text("contract_number"),
		TrdBuyID:         row.integer("trd_buy_id"),
		CustomerBIN:      row.text("customer_bin"),
		CustomerName:     row.text("customer_name"),
		CustomerPID:      row.integer("customer_pid"),
		SupplierBIN:      row.text("supplier_bin"),
		SupplierName:     row.text("supplier_name"),
		SupplierPID:      row.integer("supplier_pid"),
		Participants:     suspiciousContractParticipants(row),
		ContractSum:      row.number("contract_sum"),
		StatusID:         row.integer("status_id"),
		LastUpdateDate:   suspiciousContractsInstant(row.time("last_update_date")),
		Score:            int(row.integer("score")),
		RiskLevel:        row.text("risk_level"),
		TopReasons:       suspiciousContractsTexts(row.texts("top_reasons")),
		Reasons:          reasons,
		FactorBreakdown:  breakdown,
		AlgorithmVersion: int(row.integer("algorithm_version")),
	}, nil
}

// suspiciousContractParticipants pairs the aligned bidder lists. A contract
// without a tender has none.
func suspiciousContractParticipants(row record) []suspiciouscontracts.Participant {
	bins, names, pids := row.texts("participant_bins"), row.texts("participant_names"), row.integers("participant_pids")
	participants := make([]suspiciouscontracts.Participant, 0, len(bins))
	for position, bin := range bins {
		participant := suspiciouscontracts.Participant{SupplierBIN: bin}
		if position < len(names) {
			participant.SupplierName = names[position]
		}
		if position < len(pids) {
			participant.SupplierPID = pids[position]
		}
		participants = append(participants, participant)
	}
	return participants
}

// suspiciousContractsTexts returns a list that is empty, not nil, when the
// row has none, as PostgreSQL's decoded JSON is.
func suspiciousContractsTexts(values []string) []string {
	return append([]string{}, values...)
}

// suspiciousContractsInstant returns the instant, or the zero time when the
// row has none. The analytics service always records when a contract last changed.
func suspiciousContractsInstant(at *time.Time) time.Time {
	if at == nil {
		return time.Time{}
	}
	return *at
}

func suspiciousContractsTimeValue(at time.Time) *analyticsv1.Value {
	return &analyticsv1.Value{Kind: &analyticsv1.Value_Time{Time: timestamppb.New(at)}}
}

// suspiciousContractsFirstText returns the first value that is not blank,
// trimmed.
func suspiciousContractsFirstText(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

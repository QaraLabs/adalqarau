package analytics

import (
	"context"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const acceleratedPaymentsTable = "accelerated_payments"

// AcceleratedPaymentsReads serves the accelerated-payments indicator's reads
// from the published analytics build.
type AcceleratedPaymentsReads struct {
	client *Client
}

// AcceleratedPaymentsReads returns the indicator's read adapter.
func (c *Client) AcceleratedPaymentsReads() *AcceleratedPaymentsReads {
	return &AcceleratedPaymentsReads{client: c}
}

// acceleratedPaymentsSortable maps the API's sort fields to table columns.
// The API calls the reference date (signing date, else creation date)
// "crdate".
var acceleratedPaymentsSortable = map[string]string{
	"id":                  "id",
	"contract_number_sys": "contract_number_sys",
	"crdate":              "reference_date",
	"pay_date":            "pay_date",
	"pay_sum":             "pay_sum",
	"customer_bin":        "customer_bin",
	"supplier_bin":        "supplier_bin",
	"year":                "year",
	"region_id":           "region_id",
}

// List returns one page of contracts, or every matching contract in
// identifier order when the filter asks for all of them.
func (r *AcceleratedPaymentsReads) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ProblematicContract, error) {
	where := acceleratedPaymentsClauses(filter)
	if filter.IsFetchAll {
		var contracts []analysis.ProblematicContract
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: acceleratedPaymentsTable, Scope: scopeOf(filter.Regions), Where: where,
		}, func(row record) error {
			contracts = append(contracts, acceleratedPayment(row))
			return nil
		})
		return contracts, err
	}

	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   acceleratedPaymentsTable,
		Scope:   scopeOf(filter.Regions),
		Where:   where,
		OrderBy: orderOf(filter.SortCriteria, acceleratedPaymentsSortable),
		Page:    &analyticsv1.Page{Limit: uint32(max(filter.Limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, err
	}
	return acceleratedPayments(rows), nil
}

// ListExportBatch returns up to limit contracts with an identifier greater
// than afterID, in identifier order.
func (r *AcceleratedPaymentsReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.ProblematicContract, error) {
	where := append(acceleratedPaymentsClauses(filter),
		anyOf(condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...)))
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: acceleratedPaymentsTable,
		Scope: scopeOf(filter.Regions),
		Where: where,
		Page:  &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	return acceleratedPayments(rows), nil
}

// Count returns the number of contracts matching the filter.
func (r *AcceleratedPaymentsReads) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table:     acceleratedPaymentsTable,
		Scope:     scopeOf(filter.Regions),
		Where:     acceleratedPaymentsClauses(filter),
		Page:      &analyticsv1.Page{},
		WithTotal: true,
	})
	if err != nil {
		return 0, err
	}
	return int64(page.total), nil
}

// AvailableYears returns the financial years present in the indicator,
// newest first.
func (r *AcceleratedPaymentsReads) AvailableYears(ctx context.Context) ([]int32, error) {
	rows, err := r.client.distinct(ctx, acceleratedPaymentsTable, "year", true)
	if err != nil {
		return nil, err
	}
	years := make([]int32, 0, len(rows))
	for _, row := range rows {
		years = append(years, int32(row.integer("year")))
	}
	return years, nil
}

// AvailableTradeMethods returns the trade method names present in the
// indicator, in alphabetical order.
func (r *AcceleratedPaymentsReads) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	rows, err := r.client.distinct(ctx, acceleratedPaymentsTable, "fakt_trade_name", false)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		if name := row.text("fakt_trade_name"); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// LastUpdatedAt returns when the build serving the indicator was published,
// or nil when nothing has been published yet.
func (r *AcceleratedPaymentsReads) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// acceleratedPaymentsClauses converts the filter. It differs from the shared
// contract filter in one place: the month filter of this indicator selects by
// the month of the payment, not of the contract.
func acceleratedPaymentsClauses(filter export.GetIndicatorFilter) []*analyticsv1.Clause {
	months := filter.Months
	filter.Months = nil
	clauses := contractClauses(filter)
	if len(months) > 0 {
		clauses = append(clauses,
			anyOf(condition("pay_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues(months)...)))
	}
	return clauses
}

func acceleratedPayments(rows []record) []analysis.ProblematicContract {
	contracts := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, acceleratedPayment(row))
	}
	return contracts
}

func acceleratedPayment(row record) analysis.ProblematicContract {
	// The API carries act types as text; a contract without acts has an empty
	// list, never a missing one.
	actTypes := make([]string, 0, len(row.integers("act_types")))
	for _, actType := range row.integers("act_types") {
		actTypes = append(actTypes, strconv.FormatInt(actType, 10))
	}
	return analysis.ProblematicContract{
		ID:                row.integer("id"),
		ContractNumberSys: row.text("contract_number_sys"),
		CrDate:            acceleratedPaymentsDate(row, "reference_date"),
		PayDate:           acceleratedPaymentsDate(row, "pay_date"),
		ActTypes:          actTypes,
		PaySum:            row.number("pay_sum"),
		CustomerBIN:       row.text("customer_bin"),
		SupplierBIN:       row.text("supplier_bin"),
		RegionID:          int32(row.integer("region_id")),
		Year:              int32(row.integer("year")),
		FaktTradeName:     row.text("fakt_trade_name"),
		LastContractDate:  row.calendarDate("contract_date"),
	}
}

// acceleratedPaymentsDate returns a time column as a date in Kazakhstan, or
// an empty string when the row has none.
func acceleratedPaymentsDate(row record, column string) string {
	if date := row.calendarDate(column); date != nil {
		return *date
	}
	return ""
}

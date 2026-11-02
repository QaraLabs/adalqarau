package analytics

import (
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// AcceleratedPaymentsReads returns the accelerated-payments indicator's reads
// from the published analytics build.
func (c *Client) AcceleratedPaymentsReads() *Table[analysis.ProblematicContract] {
	return newTable(c, tableSpec[analysis.ProblematicContract]{
		name:         "accelerated_payments",
		row:          acceleratedPayment,
		clauses:      acceleratedPaymentsClauses,
		sort:         sortedBy(acceleratedPaymentsSortable),
		tradeMethods: tradeMethodColumn,
	})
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

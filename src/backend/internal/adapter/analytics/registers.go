package analytics

import (
	"context"
	"slices"
	"time"

	activetenders "github.com/QaraLabs/adalqarau/src/backend/internal/model/active_tenders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	rnuEntriesTable        = "rnu_entries"
	activeTendersTable     = "active_tenders"
	activeTenderItemsTable = "active_tender_items"
	planPricesTable        = "plan_prices"
)

// RegisterReads serves the register of unreliable suppliers and the open
// tenders from the published analytics build, and replaces them. A read reflects
// the replacements frozen into that build.
type RegisterReads struct {
	client *Client
}

// RegisterReads returns the registers adapter.
func (c *Client) RegisterReads() *RegisterReads {
	return &RegisterReads{client: c}
}

// ReplaceAll replaces the register.
func (r *RegisterReads) ReplaceAll(ctx context.Context, entries []rnu.Entry) error {
	return r.client.ReplaceRNU(ctx, entries)
}

// ReplaceWindow replaces the tenders published from windowStart on.
func (r *RegisterReads) ReplaceWindow(ctx context.Context, windowStart time.Time, tenders []activetenders.Tender) error {
	return r.client.ReplaceActiveTenders(ctx, windowStart, tenders)
}

// Count returns the number of entries in the published register.
func (r *RegisterReads) Count(ctx context.Context) (int64, error) {
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{Table: rnuEntriesTable, Scope: allRegions(), WithTotal: true})
	if err != nil {
		return 0, err
	}
	return int64(page.total), nil
}

// ListCompany returns the entries of a company, those still in force first,
// when the caller may read one of the regions where it has a contract.
func (r *RegisterReads) ListCompany(ctx context.Context, bin string, regionIDs []int32, hasAllRegions bool) ([]rnu.Entry, error) {
	scope := allRegions()
	if !hasAllRegions {
		scope = &analyticsv1.Scope{Regions: &analyticsv1.Scope_Allowed{Allowed: &analyticsv1.RegionList{RegionIds: regionIDs}}}
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: rnuEntriesTable, Scope: scope,
		Where: []*analyticsv1.Clause{anyOf(condition("supplier_bin", analyticsv1.Operator_OPERATOR_IN, textValues(bin)...))},
		Page:  &analyticsv1.Page{Limit: maxPageSize},
	})
	if err != nil {
		return nil, err
	}
	entries := make([]rnu.Entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, rnu.Entry{
			SourceEntryID: row.text("source_entry_id"), RNUID: row.integer("rnu_id"),
			SupplierBIN: row.text("supplier_bin"), SupplierNameRu: row.text("supplier_name_ru"),
			SupplierNameKk: row.text("supplier_name_kk"), ReasonID: row.integer("reason_id"),
			SourceSystemID: row.integer("source_system_id"), StartDate: row.time("start_date"),
			EndDate: row.time("end_date"), IndexDate: row.time("index_date"),
		})
	}
	slices.SortStableFunc(entries, compareRNUEntries)
	return entries, nil
}

// compareRNUEntries orders by end date, newest first with open entries ahead
// of every dated one, then by descending identifiers.
func compareRNUEntries(a, b rnu.Entry) int {
	switch {
	case a.EndDate == nil && b.EndDate != nil:
		return -1
	case a.EndDate != nil && b.EndDate == nil:
		return 1
	case a.EndDate != nil:
		if order := b.EndDate.Compare(*a.EndDate); order != 0 {
			return order
		}
	}
	if a.RNUID != b.RNUID {
		if a.RNUID > b.RNUID {
			return -1
		}
		return 1
	}
	switch {
	case a.SourceEntryID > b.SourceEntryID:
		return -1
	case a.SourceEntryID < b.SourceEntryID:
		return 1
	}
	return 0
}

// List returns tenders still taking applications, after an identifier, with
// their items and each item's average planned price over the last days of
// history.
func (r *RegisterReads) List(
	ctx context.Context,
	after int64,
	limit, historyDays int32,
	regionIDs []int32,
	allRegionsAllowed bool,
) ([]activetenders.Tender, error) {
	scope := allRegions()
	if !allRegionsAllowed {
		scope = &analyticsv1.Scope{Regions: &analyticsv1.Scope_Allowed{Allowed: &analyticsv1.RegionList{RegionIds: regionIDs}}}
	}
	now := time.Now()
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table: activeTendersTable, Scope: scope,
		Where: []*analyticsv1.Clause{
			anyOf(condition("application_deadline", analyticsv1.Operator_OPERATOR_GREATER, timeValue(now))),
			anyOf(condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{after})...)),
		},
		OrderBy: []*analyticsv1.Order{{Column: "id", Direction: analyticsv1.SortDirection_SORT_DIRECTION_ASC}},
		Page:    &analyticsv1.Page{Limit: uint32(limit)},
	})
	if err != nil {
		return nil, err
	}
	tenders := make([]activetenders.Tender, 0, len(page.records))
	ids := make([]int64, 0, len(page.records))
	positions := make(map[int64]int, len(page.records))
	for i, row := range page.records {
		tender := activetenders.Tender{
			ID: row.integer("id"), Number: row.text("number"), NameRu: row.text("name_ru"), NameKk: row.text("name_kk"),
			CustomerBin: row.text("customer_bin"), CustomerNameRu: row.text("customer_name_ru"),
			CustomerNameKk: row.text("customer_name_kk"), CustomerRegion: int32(row.integer("customer_region_id")),
			StatusID: int32(row.integer("status_id")), StatusRu: row.text("status_ru"), StatusKk: row.text("status_kk"),
			TotalSum: row.number("total_sum"),
		}
		if at := row.time("published_at"); at != nil {
			tender.PublishedAt = *at
		}
		if at := row.time("application_deadline"); at != nil {
			tender.Deadline = *at
		}
		tenders = append(tenders, tender)
		ids = append(ids, tender.ID)
		positions[tender.ID] = i
	}
	if len(ids) == 0 {
		return tenders, nil
	}

	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: activeTenderItemsTable, Scope: scope,
		Where: []*analyticsv1.Clause{anyOf(condition("tender_id", analyticsv1.Operator_OPERATOR_IN, integerValues(ids)...))},
		Page:  &analyticsv1.Page{Limit: uint32(maxTenderItems)},
	})
	if err != nil {
		return nil, err
	}
	items := make([]activetenders.Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, activetenders.Item{
			ID: row.integer("id"), LotID: row.integer("lot_id"), TenderID: row.integer("tender_id"),
			NameRu: row.text("name_ru"), NameKk: row.text("name_kk"),
			EnstruCode: row.text("enstru_code"), UnitCode: row.text("unit_code"),
			Quantity: row.number("quantity"), Amount: row.number("amount"),
		})
	}
	averages, err := r.averagePrices(ctx, items, firstHistoryDay(now, historyDays), scope)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if average, ok := averages[priceKey{items[i].EnstruCode, items[i].UnitCode}]; ok {
			items[i].HistoricalAveragePrice = &average
		}
		position := positions[items[i].TenderID]
		tenders[position].Items = append(tenders[position].Items, items[i])
	}
	return tenders, nil
}

// firstHistoryDay is the first calendar day of a history of the given days, as
// the instant it starts in Kazakhstan. Prices are stored per such day, so the
// whole first day counts.
func firstHistoryDay(now time.Time, days int32) time.Time {
	local := now.In(calendarZone)
	return time.Date(local.Year(), local.Month(), local.Day()-int(days), 0, 0, 0, 0, calendarZone)
}

// maxTenderItems bounds the items read for one page of tenders.
const maxTenderItems = 100_000

type priceKey struct{ code, unit string }

// averagePrices returns the average planned price of each code and unit of
// the items, from a calendar day on. An item without a code or unit has
// nothing comparable.
func (r *RegisterReads) averagePrices(
	ctx context.Context,
	items []activetenders.Item,
	firstDay time.Time,
	scope *analyticsv1.Scope,
) (map[priceKey]float64, error) {
	var codes, units []string
	for _, item := range items {
		if item.EnstruCode != "" && item.UnitCode != "" {
			codes = append(codes, item.EnstruCode)
			units = append(units, item.UnitCode)
		}
	}
	if len(codes) == 0 {
		return map[priceKey]float64{}, nil
	}
	slices.Sort(codes)
	slices.Sort(units)
	codes, units = slices.Compact(codes), slices.Compact(units)

	averages := make(map[priceKey]float64)
	for offset := uint64(0); ; offset += maxPageSize {
		page, err := r.client.aggregate(ctx, &analyticsv1.AggregateRequest{
			Table: planPricesTable, Scope: scope,
			Where: []*analyticsv1.Clause{
				anyOf(condition("ref_enstru_code", analyticsv1.Operator_OPERATOR_IN, textValues(codes...)...)),
				anyOf(condition("ref_units_code", analyticsv1.Operator_OPERATOR_IN, textValues(units...)...)),
				anyOf(condition("created_on", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, timeValue(firstDay))),
			},
			GroupBy: []string{"ref_enstru_code", "ref_units_code"},
			Measures: []*analyticsv1.Measure{
				sum("prices", "price_sum"),
				sum("priced_items", "price_count"),
			},
			Page: &analyticsv1.Page{Limit: maxPageSize, Offset: offset},
		})
		if err != nil {
			return nil, err
		}
		for _, row := range page.records {
			if count := row.integer("priced_items"); count > 0 {
				averages[priceKey{row.text("ref_enstru_code"), row.text("ref_units_code")}] = row.number("prices") / float64(count)
			}
		}
		if len(page.records) < maxPageSize {
			return averages, nil
		}
	}
}

package analytics

import (
	"context"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	tradeMethodColumn = "fakt_trade_name"
	yearColumn        = "year"
)

// tableSpec declares how one indicator table answers the shared indicator
// filter. The name repeats the table's declaration in the analytics service on
// purpose: the API reaches that service only over Connect and cannot import it.
type tableSpec[T any] struct {
	name string
	row  func(record) T
	// clauses converts the filter. Regions are not conditions: every read
	// carries them in its scope.
	clauses func(export.GetIndicatorFilter) []*analyticsv1.Clause
	// sort orders a page. Without an order the analytics service reads in the
	// table's key order.
	sort func(criteria []string) []*analyticsv1.Order
	// exportSort orders a complete list. Nil reads in the table's key order.
	exportSort func(criteria []string) []*analyticsv1.Order
	// cursor is the identifier column export batches continue after; "id"
	// when empty.
	cursor string
	// cursorIsNotKey marks a table whose key does not start with the cursor,
	// so a batch has to ask for the cursor's order.
	cursorIsNotKey bool
	// defaultLimit is the page served when the filter has no limit. Zero
	// serves no rows.
	defaultLimit int32
	// tradeMethods is the column of the procurement method. Empty for a table
	// that does not record it, which offers no methods to filter by.
	tradeMethods string
	// complete fills in what a workbook shows and the table does not store. Nil
	// when it stores everything.
	complete func(context.Context, *Client, []T) error
}

// Table serves the reads every indicator table shares: a page or a complete
// list, an export batch, a count, the filter values, and the freshness. An
// indicator with further reads embeds it.
type Table[T any] struct {
	client *Client
	spec   tableSpec[T]
}

func newTable[T any](client *Client, spec tableSpec[T]) *Table[T] {
	return &Table[T]{client: client, spec: spec}
}

// sortedBy orders by the first criterion the table can sort by, or by fallback
// when there is none.
func sortedBy(sortable map[string]string, fallback ...*analyticsv1.Order) func([]string) []*analyticsv1.Order {
	return func(criteria []string) []*analyticsv1.Order {
		if orderBy := orderOf(criteria, sortable); orderBy != nil {
			return orderBy
		}
		return fallback
	}
}

// List returns one page of rows, or every matching row when the filter asks
// for all of them.
func (t *Table[T]) List(ctx context.Context, filter export.GetIndicatorFilter) ([]T, error) {
	where := t.spec.clauses(filter)
	if filter.IsFetchAll {
		request := &analyticsv1.ExportRequest{Table: t.spec.name, Scope: scopeOf(filter.Regions), Where: where}
		if t.spec.exportSort != nil {
			request.OrderBy = t.spec.exportSort(filter.SortCriteria)
		}
		items := []T{}
		err := t.client.export(ctx, request, func(row record) error {
			items = append(items, t.spec.row(row))
			return nil
		})
		if err != nil {
			return nil, err
		}
		return items, nil
	}

	limit := filter.Limit
	if limit < 1 && t.spec.defaultLimit > 0 {
		limit = t.spec.defaultLimit
	}
	rows, err := t.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   t.spec.name,
		Scope:   scopeOf(filter.Regions),
		Where:   where,
		OrderBy: t.spec.sort(filter.SortCriteria),
		Page:    &analyticsv1.Page{Limit: uint32(max(limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, err
	}
	if filter.ForWorkbook {
		return t.page(ctx, rows)
	}
	return t.items(rows), nil
}

// Stream reads every row the filter matches in the order of List, in one
// pass, and hands the rows on in batches of up to size, completed as a
// workbook shows them. Paging the same rows would sort the list again for
// every page.
func (t *Table[T]) Stream(ctx context.Context, filter export.GetIndicatorFilter, size int, yield func([]T) error) error {
	request := &analyticsv1.ExportRequest{
		Table:   t.spec.name,
		Scope:   scopeOf(filter.Regions),
		Where:   t.spec.clauses(filter),
		OrderBy: t.spec.sort(filter.SortCriteria),
	}
	return t.client.exportBatches(ctx, request, size, func(rows []record) error {
		items, err := t.page(ctx, rows)
		if err != nil {
			return err
		}
		return yield(items)
	})
}

// ListExportBatch returns up to limit rows with an identifier greater than
// afterID, in identifier order. The filter's page and sort do not apply.
func (t *Table[T]) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]T, error) {
	cursor := t.spec.cursor
	if cursor == "" {
		cursor = "id"
	}
	request := &analyticsv1.QueryRequest{
		Table: t.spec.name,
		Scope: scopeOf(filter.Regions),
		Where: append(t.spec.clauses(filter),
			anyOf(condition(cursor, analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...))),
		Page: &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	}
	if t.spec.cursorIsNotKey {
		request.OrderBy = []*analyticsv1.Order{order(cursor, false)}
	}
	rows, err := t.client.queryRows(ctx, request)
	if err != nil {
		return nil, err
	}
	return t.page(ctx, rows)
}

// Count returns the number of rows matching the filter.
func (t *Table[T]) Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	return t.client.count(ctx, t.spec.name, scopeOf(filter.Regions), t.spec.clauses(filter))
}

// AvailableYears returns the years present in the table, newest first.
func (t *Table[T]) AvailableYears(ctx context.Context) ([]int32, error) {
	return t.client.availableYears(ctx, t.spec.name)
}

// AvailableTradeMethods returns the trade method names present in the table,
// in alphabetical order, without empty names.
func (t *Table[T]) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	if t.spec.tradeMethods == "" {
		return []string{}, nil
	}
	rows, err := t.client.distinct(ctx, t.spec.name, t.spec.tradeMethods, false)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		if name := row.text(t.spec.tradeMethods); name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// LastUpdatedAt returns when the build serving the table was published, or
// nil when nothing has been published yet.
func (t *Table[T]) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return t.client.publishedAt(ctx)
}

func (t *Table[T]) items(rows []record) []T {
	items := make([]T, 0, len(rows))
	for _, row := range rows {
		items = append(items, t.spec.row(row))
	}
	return items
}

func (t *Table[T]) page(ctx context.Context, rows []record) ([]T, error) {
	items := t.items(rows)
	if t.spec.complete == nil || len(items) == 0 {
		return items, nil
	}
	if err := t.spec.complete(ctx, t.client, items); err != nil {
		return nil, err
	}
	return items, nil
}

// count returns the number of rows of a table matching the conditions.
func (c *Client) count(
	ctx context.Context,
	table string,
	scope *analyticsv1.Scope,
	where []*analyticsv1.Clause,
) (int64, error) {
	page, err := c.query(ctx, &analyticsv1.QueryRequest{
		Table: table, Scope: scope, Where: where, Page: &analyticsv1.Page{}, WithTotal: true,
	})
	if err != nil {
		return 0, err
	}
	return int64(page.total), nil
}

// availableYears returns the years present in a table, newest first.
func (c *Client) availableYears(ctx context.Context, table string) ([]int32, error) {
	rows, err := c.distinct(ctx, table, yearColumn, true)
	if err != nil {
		return nil, err
	}
	years := make([]int32, 0, len(rows))
	for _, row := range rows {
		years = append(years, int32(row.integer(yearColumn)))
	}
	return years, nil
}

// orderOf converts the API's sort criteria using the first one whose field
// the table can sort by.
func orderOf(criteria []string, sortable map[string]string) []*analyticsv1.Order {
	field, ascending := selectSort(criteria, sortable)
	if field == nil {
		return nil
	}
	direction := analyticsv1.SortDirection_SORT_DIRECTION_ASC
	if !*ascending {
		direction = analyticsv1.SortDirection_SORT_DIRECTION_DESC
	}
	return []*analyticsv1.Order{{Column: *field, Direction: direction}}
}

// selectSort picks the first criterion whose field the table can sort by.
func selectSort(criteria []string, supportedFields map[string]string) (*string, *bool) {
	for _, criterion := range criteria {
		parts := strings.Fields(criterion)
		if len(parts) < 2 || strings.EqualFold(parts[0], "CASE") {
			continue
		}

		field := parts[0]
		if dot := strings.LastIndex(field, "."); dot >= 0 {
			field = field[dot+1:]
		}

		mappedField, ok := supportedFields[field]
		if !ok {
			continue
		}

		asc := !strings.EqualFold(parts[1], "DESC")
		return new(mappedField), new(asc)
	}

	return nil, nil
}

package analytics

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// calendarZone is the zone calendar dates are shown in: the portal publishes
// Kazakhstan local time.
var calendarZone = loadCalendarZone()

func loadCalendarZone() *time.Location {
	zone, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		// Without a timezone database only the current offset is known;
		// dates before the 2024 change to UTC+5 near midnight may be off by
		// a day. The runtime image ships tzdata, so this is a last resort.
		return time.FixedZone("Asia/Almaty", 5*60*60)
	}
	return zone
}

// record is one row of a result, read by column name.
type record struct {
	index map[string]int
	cells []*analyticsv1.Cell
}

func (r record) cell(column string) *analyticsv1.Cell {
	position, ok := r.index[column]
	if !ok || position >= len(r.cells) {
		return nil
	}
	return r.cells[position]
}

func (r record) integer(column string) int64  { return r.cell(column).GetInteger() }
func (r record) number(column string) float64 { return r.cell(column).GetNumber() }
func (r record) text(column string) string    { return r.cell(column).GetText() }
func (r record) flag(column string) bool      { return r.cell(column).GetFlag() }

// flagInt returns a flag column as the 0 or 1 the source and the company
// model use.
func (r record) flagInt(column string) int {
	if r.flag(column) {
		return 1
	}
	return 0
}

// time returns the instant of a time column, or nil when the row has none.
func (r record) time(column string) *time.Time {
	value := r.cell(column).GetTime()
	if value == nil {
		return nil
	}
	at := value.AsTime()
	return &at
}

// calendarDate returns a time column as a date in Kazakhstan, or nil.
func (r record) calendarDate(column string) *string {
	at := r.time(column)
	if at == nil {
		return nil
	}
	date := at.In(calendarZone).Format(time.DateOnly)
	return &date
}

func (r record) integers(column string) []int64 { return r.cell(column).GetIntegers().GetValues() }
func (r record) texts(column string) []string   { return r.cell(column).GetTexts().GetValues() }

// has reports whether the row carries a value for the column.
func (r record) has(column string) bool {
	cell := r.cell(column)
	return cell != nil && cell.GetKind() != nil
}

func columnIndex(columns []string) map[string]int {
	index := make(map[string]int, len(columns))
	for position, column := range columns {
		index[column] = position
	}
	return index
}

// result is one page of a query.
type result struct {
	records     []record
	total       uint64
	publishedAt *time.Time
}

// query reads one page of a table of the build the client reads.
func (c *Client) query(ctx context.Context, request *analyticsv1.QueryRequest) (result, error) {
	request.BuildId = c.pinned.buildID
	response, err := c.read.Query(ctx, connect.NewRequest(request))
	if err != nil {
		return result{}, fmt.Errorf("analytics: query %s: %w", request.GetTable(), readError(err))
	}
	index := columnIndex(response.Msg.GetColumns())
	page := result{total: response.Msg.GetTotal(), records: make([]record, 0, len(response.Msg.GetRows()))}
	for _, row := range response.Msg.GetRows() {
		page.records = append(page.records, record{index: index, cells: row.GetCells()})
	}
	if publishedAt := response.Msg.GetPublishedAt(); publishedAt != nil {
		at := publishedAt.AsTime()
		page.publishedAt = &at
	}
	return page, nil
}

// maxPageSize is the largest page the analytics service returns in one query.
const maxPageSize = 1000

// queryRows reads the page a request asks for. The analytics service refuses a
// page above its limit while exports ask for larger batches, so a large page
// is read as consecutive smaller ones. A page of no rows is not asked for.
func (c *Client) queryRows(ctx context.Context, request *analyticsv1.QueryRequest) ([]record, error) {
	limit, offset := int(request.GetPage().GetLimit()), request.GetPage().GetOffset()
	var rows []record
	for len(rows) < limit {
		size := min(limit-len(rows), maxPageSize)
		request.Page = &analyticsv1.Page{Limit: uint32(size), Offset: offset + uint64(len(rows))}
		page, err := c.query(ctx, request)
		if err != nil {
			return nil, err
		}
		rows = append(rows, page.records...)
		if len(page.records) < size {
			break
		}
	}
	return rows[:min(len(rows), limit)], nil
}

// export reads every matching row of a table of the build the client reads.
func (c *Client) export(ctx context.Context, request *analyticsv1.ExportRequest, each func(record) error) error {
	request.BuildId = c.pinned.buildID
	stream, err := c.read.Export(ctx, connect.NewRequest(request))
	if err != nil {
		return fmt.Errorf("analytics: export %s: %w", request.GetTable(), readError(err))
	}
	defer stream.Close()

	var index map[string]int
	for stream.Receive() {
		if columns := stream.Msg().GetColumns(); len(columns) > 0 {
			index = columnIndex(columns)
		}
		for _, row := range stream.Msg().GetRows() {
			if err = each(record{index: index, cells: row.GetCells()}); err != nil {
				return err
			}
		}
	}
	if err = stream.Err(); err != nil {
		return fmt.Errorf("analytics: export %s: %w", request.GetTable(), readError(err))
	}
	return nil
}

// exportBatches reads every matching row of a table in one export stream and
// hands the rows on in batches of up to size. The stream is read only as
// batches are handled, so a slow consumer holds the read back instead of
// buffering the table.
func (c *Client) exportBatches(ctx context.Context, request *analyticsv1.ExportRequest, size int, each func([]record) error) error {
	size = max(size, 1)
	batch := make([]record, 0, size)
	err := c.export(ctx, request, func(row record) error {
		batch = append(batch, row)
		if len(batch) < size {
			return nil
		}
		full := batch
		batch = make([]record, 0, size)
		return each(full)
	})
	if err != nil {
		return err
	}
	if len(batch) > 0 {
		return each(batch)
	}
	return nil
}

// readError names the two failed preconditions of a read: the published build
// was computed by another release and lacks what the read needs, or nothing is
// published at all.
func readError(err error) error {
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		return err
	}
	if connectErr, ok := errors.AsType[*connect.Error](err); ok {
		for _, detail := range connectErr.Details() {
			if value, valueErr := detail.Value(); valueErr == nil {
				if _, outdated := value.(*analyticsv1.OutdatedBuild); outdated {
					return fmt.Errorf("%w: %w", apperror.ErrAnalyticsOutdated, err)
				}
			}
		}
	}
	return fmt.Errorf("%w: %w", apperror.ErrAnalyticsNotBuilt, err)
}

// publishedAt returns when the build queries read was published, or nil when
// nothing has been published yet.
func (c *Client) publishedAt(ctx context.Context) (*time.Time, error) {
	if c.pinned.buildID != "" {
		return c.pinned.publishedAt, nil
	}
	build, err := c.publishedBuild(ctx)
	if err != nil {
		return nil, err
	}
	return build.publishedAt, nil
}

// pin names the build a client reads.
type pin struct {
	// buildID is empty for the build published at the time of each read.
	buildID     string
	publishedAt *time.Time
}

func (c *Client) publishedBuild(ctx context.Context) (pin, error) {
	response, err := c.build.GetPublishedBuild(ctx, connect.NewRequest(&analyticsv1.GetPublishedBuildRequest{}))
	if err != nil {
		return pin{}, fmt.Errorf("analytics: published build: %w", err)
	}
	build := response.Msg.GetBuild()
	if build.GetPublishedAt() == nil {
		return pin{}, nil
	}
	at := build.GetPublishedAt().AsTime()
	return pin{buildID: build.GetBuildId(), publishedAt: &at}, nil
}

// Pinned returns a client whose every read names the build published now,
// so a reader that pages through results, or reads several tables, sees one
// build even when another is published meanwhile. Retention keeps a
// superseded build for a few publishes; a read of one already dropped fails,
// and the reader starts again on the new build.
//
// With nothing published yet the returned client reads the published build,
// whose reads fail until there is one.
func (c *Client) Pinned(ctx context.Context) (*Client, error) {
	published, err := c.publishedBuild(ctx)
	if err != nil {
		return nil, err
	}
	pinned := *c
	pinned.pinned = published
	return &pinned, nil
}

// consistent returns a client whose reads all name one build: this client when
// it is already pinned, otherwise one pinned to the build published now. A
// reader that finds rows under the caller's scope and then reads their
// children across all regions needs it: on a later build those rows may
// belong to another region, and the children would be read for a caller who
// no longer sees the parent. With nothing published it fails, so such a reader
// cannot start on one build and finish on another.
func (c *Client) consistent(ctx context.Context) (*Client, error) {
	if c.pinned.buildID != "" {
		return c, nil
	}
	pinned, err := c.Pinned(ctx)
	if err != nil {
		return nil, err
	}
	if pinned.pinned.buildID == "" {
		return nil, fmt.Errorf("analytics: consistent read: %w", apperror.ErrAnalyticsNotBuilt)
	}
	return pinned, nil
}

// distinct returns the distinct values of one column across all regions:
// they describe which values exist, not which rows a user may see. Without a
// build no value exists yet.
func (c *Client) distinct(ctx context.Context, table, column string, descending bool) ([]record, error) {
	direction := analyticsv1.SortDirection_SORT_DIRECTION_ASC
	if descending {
		direction = analyticsv1.SortDirection_SORT_DIRECTION_DESC
	}
	page, err := c.query(ctx, &analyticsv1.QueryRequest{
		Table:    table,
		Scope:    allRegions(),
		Columns:  []string{column},
		Distinct: true,
		OrderBy:  []*analyticsv1.Order{{Column: column, Direction: direction}},
		Page:     &analyticsv1.Page{Limit: 1000},
	})
	if errors.Is(err, apperror.ErrAnalyticsNotBuilt) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return page.records, nil
}

func allRegions() *analyticsv1.Scope {
	return &analyticsv1.Scope{Regions: &analyticsv1.Scope_AllRegions{AllRegions: true}}
}

// scopeOf converts the regions of a filter to a scope. The API has already
// reduced them to what the authenticated user may read; an empty set means
// the user may read every region.
func scopeOf(regions region.Regions) *analyticsv1.Scope {
	regionIDs, all := regions.AccessFilterInt32s()
	if all {
		return allRegions()
	}
	return &analyticsv1.Scope{Regions: &analyticsv1.Scope_Allowed{Allowed: &analyticsv1.RegionList{RegionIds: regionIDs}}}
}

// callerScope is the scope of the authenticated caller. A context without
// regions was not built by authentication, so it reads nothing.
func callerScope(ctx context.Context) (*analyticsv1.Scope, error) {
	regions, ok := authctx.GetRegions(ctx)
	if !ok {
		return nil, errors.New("analytics: caller regions not found in context")
	}
	return scopeOf(regions), nil
}

// contractSuppliers returns the supplier BIN of each given contract the scope
// allows; a contract that is missing is not the caller's to see. Some rows
// belong to one region and name contracts of others, such as the purchase a
// price was compared with. A reader of such a row asks here before it passes
// them on, with the client the row was read with: see consistent.
func (c *Client) contractSuppliers(ctx context.Context, scope *analyticsv1.Scope, ids []int64) (map[int64]string, error) {
	suppliers := make(map[int64]string, len(ids))
	slices.Sort(ids)
	for batch := range slices.Chunk(slices.Compact(ids), maxPageSize) {
		page, err := c.query(ctx, &analyticsv1.QueryRequest{
			Table: contractsTable, Scope: scope,
			Where:   []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues(batch)...))},
			Columns: []string{"id", "supplier_bin"},
			Page:    &analyticsv1.Page{Limit: uint32(len(batch))},
		})
		if err != nil {
			return nil, err
		}
		for _, row := range page.records {
			suppliers[row.integer("id")] = row.text("supplier_bin")
		}
	}
	return suppliers, nil
}

// Condition builders. Each returns a clause that must hold.

func anyOf(conditions ...*analyticsv1.Condition) *analyticsv1.Clause {
	return &analyticsv1.Clause{AnyOf: conditions}
}

func condition(column string, op analyticsv1.Operator, values ...*analyticsv1.Value) *analyticsv1.Condition {
	return &analyticsv1.Condition{Column: column, Op: op, Values: values}
}

func integerValues[T ~int32 | ~int64 | ~int](values []T) []*analyticsv1.Value {
	converted := make([]*analyticsv1.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, &analyticsv1.Value{Kind: &analyticsv1.Value_Integer{Integer: int64(value)}})
	}
	return converted
}

func textValues(values ...string) []*analyticsv1.Value {
	converted := make([]*analyticsv1.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, &analyticsv1.Value{Kind: &analyticsv1.Value_Text{Text: value}})
	}
	return converted
}

func numberValues(values ...float64) []*analyticsv1.Value {
	converted := make([]*analyticsv1.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, &analyticsv1.Value{Kind: &analyticsv1.Value_Number{Number: value}})
	}
	return converted
}

// order sorts by one column.
func order(column string, descending bool) *analyticsv1.Order {
	direction := analyticsv1.SortDirection_SORT_DIRECTION_ASC
	if descending {
		direction = analyticsv1.SortDirection_SORT_DIRECTION_DESC
	}
	return &analyticsv1.Order{Column: column, Direction: direction}
}

func flagValue(value bool) *analyticsv1.Value {
	return &analyticsv1.Value{Kind: &analyticsv1.Value_Flag{Flag: value}}
}

func timeValue(at time.Time) *analyticsv1.Value {
	return &analyticsv1.Value{Kind: &analyticsv1.Value_Time{Time: timestamppb.New(at)}}
}

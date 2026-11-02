package rpc

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/build"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// ReadHandler serves analytics.v1.ReadService from the published build.
type ReadHandler struct {
	reader  *query.Reader
	manager *build.Manager
	tables  map[string]module.Table
	logger  *slog.Logger
}

var _ analyticsv1connect.ReadServiceHandler = (*ReadHandler)(nil)

// NewReadHandler returns a handler that reads the tables modules declare.
func NewReadHandler(reader *query.Reader, manager *build.Manager, modules []module.Module, logger *slog.Logger) *ReadHandler {
	tables := make(map[string]module.Table)
	for _, m := range modules {
		for _, table := range m.Tables {
			tables[table.Name] = table
		}
	}
	return &ReadHandler{reader: reader, manager: manager, tables: tables, logger: logger}
}

// build returns the build a read names, or the published build when it names
// none. A named build must have been published: an open build is still being
// computed, and a dropped one no longer exists, so both are not found.
func (h *ReadHandler) build(ctx context.Context, buildID string) (build.Build, error) {
	if buildID == "" {
		return h.manager.Published(ctx)
	}
	named, err := h.manager.Get(ctx, buildID)
	if err != nil {
		return build.Build{}, err
	}
	if named.Status != build.StatusPublished {
		return build.Build{}, fmt.Errorf("read build %s: %w", buildID, build.ErrNotFound)
	}
	return named, nil
}

func (h *ReadHandler) table(name string) (module.Table, error) {
	table, ok := h.tables[name]
	if !ok {
		return module.Table{}, fmt.Errorf("%w: unknown table %q", query.ErrInvalid, name)
	}
	return table, nil
}

// Query returns one page of a table of the published build.
func (h *ReadHandler) Query(
	ctx context.Context,
	request *connect.Request[analyticsv1.QueryRequest],
) (*connect.Response[analyticsv1.QueryResponse], error) {
	message := request.Msg
	fail := func(err error) (*connect.Response[analyticsv1.QueryResponse], error) {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}

	table, err := h.table(message.GetTable())
	if err != nil {
		return fail(err)
	}
	where, err := clausesFromProto(message.GetWhere())
	if err != nil {
		return fail(err)
	}
	published, err := h.build(ctx, message.GetBuildId())
	if err != nil {
		return fail(err)
	}

	result, err := h.reader.Query(ctx, published.ID, table, query.Request{
		Scope:     scopeFromProto(message.GetScope()),
		Where:     where,
		OrderBy:   ordersFromProto(message.GetOrderBy()),
		Columns:   message.GetColumns(),
		Distinct:  message.GetDistinct(),
		Limit:     message.GetPage().GetLimit(),
		Offset:    message.GetPage().GetOffset(),
		WithTotal: message.GetWithTotal(),
	})
	if err != nil {
		return fail(err)
	}
	return connect.NewResponse(&analyticsv1.QueryResponse{
		Columns:     result.Columns,
		Rows:        rowsToProto(result.Rows),
		Total:       result.Total,
		Build:       &analyticsv1.BuildRef{BuildId: published.ID},
		PublishedAt: optionalTimestamp(published.PublishedAt),
	}), nil
}

// Export streams every matching row of a table of the published build.
func (h *ReadHandler) Export(
	ctx context.Context,
	request *connect.Request[analyticsv1.ExportRequest],
	stream *connect.ServerStream[analyticsv1.ExportResponse],
) error {
	message := request.Msg
	fail := func(err error) error {
		return toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}

	table, err := h.table(message.GetTable())
	if err != nil {
		return fail(err)
	}
	where, err := clausesFromProto(message.GetWhere())
	if err != nil {
		return fail(err)
	}
	published, err := h.build(ctx, message.GetBuildId())
	if err != nil {
		return fail(err)
	}

	headerSent := false
	err = h.reader.Export(ctx, published.ID, table, query.Request{
		Scope:   scopeFromProto(message.GetScope()),
		Where:   where,
		OrderBy: ordersFromProto(message.GetOrderBy()),
		Columns: message.GetColumns(),
	}, func(columns []string, rows [][]any) error {
		response := &analyticsv1.ExportResponse{Rows: rowsToProto(rows)}
		if !headerSent {
			response.Columns = columns
			headerSent = true
		}
		return stream.Send(response)
	})
	if err != nil {
		return fail(err)
	}
	return nil
}

// scopeFromProto converts the caller's scope. A missing or empty scope
// converts to the zero Scope, which the reader rejects.
func scopeFromProto(scope *analyticsv1.Scope) query.Scope {
	return query.Scope{
		AllRegions: scope.GetAllRegions(),
		Regions:    scope.GetAllowed().GetRegionIds(),
	}
}

var operators = map[analyticsv1.Operator]query.Operator{
	analyticsv1.Operator_OPERATOR_IN:               query.In,
	analyticsv1.Operator_OPERATOR_NOT_IN:           query.NotIn,
	analyticsv1.Operator_OPERATOR_CONTAINS:         query.Contains,
	analyticsv1.Operator_OPERATOR_STARTS_WITH:      query.StartsWith,
	analyticsv1.Operator_OPERATOR_GREATER:          query.Greater,
	analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL: query.GreaterOrEqual,
	analyticsv1.Operator_OPERATOR_LESS:             query.Less,
	analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL:    query.LessOrEqual,
	analyticsv1.Operator_OPERATOR_MONTH_IN:         query.MonthIn,
	analyticsv1.Operator_OPERATOR_HAS_ANY:          query.HasAny,
}

func clausesFromProto(clauses []*analyticsv1.Clause) ([]query.Clause, error) {
	converted := make([]query.Clause, 0, len(clauses))
	for _, clause := range clauses {
		conditions := make(query.Clause, 0, len(clause.GetAnyOf()))
		for _, condition := range clause.GetAnyOf() {
			operator, known := operators[condition.GetOp()]
			if !known {
				return nil, fmt.Errorf("%w: unknown operator %s", query.ErrInvalid, condition.GetOp())
			}
			values := make([]any, 0, len(condition.GetValues()))
			for _, value := range condition.GetValues() {
				switch kind := value.GetKind().(type) {
				case *analyticsv1.Value_Integer:
					values = append(values, kind.Integer)
				case *analyticsv1.Value_Number:
					values = append(values, kind.Number)
				case *analyticsv1.Value_Text:
					values = append(values, kind.Text)
				case *analyticsv1.Value_Flag:
					values = append(values, kind.Flag)
				case *analyticsv1.Value_Time:
					values = append(values, kind.Time.AsTime())
				default:
					return nil, fmt.Errorf("%w: condition on %s has an empty value", query.ErrInvalid, condition.GetColumn())
				}
			}
			conditions = append(conditions, query.Condition{Column: condition.GetColumn(), Op: operator, Values: values})
		}
		converted = append(converted, conditions)
	}
	return converted, nil
}

func ordersFromProto(orders []*analyticsv1.Order) []query.Order {
	converted := make([]query.Order, 0, len(orders))
	for _, order := range orders {
		converted = append(converted, query.Order{
			Column:     order.GetColumn(),
			Descending: order.GetDirection() == analyticsv1.SortDirection_SORT_DIRECTION_DESC,
		})
	}
	return converted
}

func rowsToProto(rows [][]any) []*analyticsv1.Row {
	converted := make([]*analyticsv1.Row, 0, len(rows))
	for _, row := range rows {
		cells := make([]*analyticsv1.Cell, 0, len(row))
		for _, value := range row {
			cell := &analyticsv1.Cell{}
			switch typed := value.(type) {
			case int64:
				cell.Kind = &analyticsv1.Cell_Integer{Integer: typed}
			case float64:
				cell.Kind = &analyticsv1.Cell_Number{Number: typed}
			case string:
				cell.Kind = &analyticsv1.Cell_Text{Text: typed}
			case bool:
				cell.Kind = &analyticsv1.Cell_Flag{Flag: typed}
			case time.Time:
				cell.Kind = &analyticsv1.Cell_Time{Time: timestamppb.New(typed)}
			case []int64:
				cell.Kind = &analyticsv1.Cell_Integers{Integers: &analyticsv1.IntegerList{Values: typed}}
			case []string:
				cell.Kind = &analyticsv1.Cell_Texts{Texts: &analyticsv1.TextList{Values: typed}}
			}
			cells = append(cells, cell)
		}
		converted = append(converted, &analyticsv1.Row{Cells: cells})
	}
	return converted
}

// Aggregate returns one page of the groups of a table of the published build.
func (h *ReadHandler) Aggregate(
	ctx context.Context,
	request *connect.Request[analyticsv1.AggregateRequest],
) (*connect.Response[analyticsv1.AggregateResponse], error) {
	message := request.Msg
	fail := func(err error) (*connect.Response[analyticsv1.AggregateResponse], error) {
		return nil, toConnectError(ctx, h.logger, request.Spec().Procedure, err)
	}

	table, err := h.table(message.GetTable())
	if err != nil {
		return fail(err)
	}
	where, err := clausesFromProto(message.GetWhere())
	if err != nil {
		return fail(err)
	}
	having, err := clausesFromProto(message.GetHaving())
	if err != nil {
		return fail(err)
	}
	measures := make([]query.Measure, 0, len(message.GetMeasures()))
	for _, measure := range message.GetMeasures() {
		function, known := aggregateFunctions[measure.GetFunction()]
		if !known {
			return fail(fmt.Errorf("%w: measure %s has no known function", query.ErrInvalid, measure.GetName()))
		}
		measures = append(measures, query.Measure{Name: measure.GetName(), Function: function, Columns: measure.GetColumns()})
	}
	formulas := make([]query.Formula, 0, len(message.GetFormulas()))
	for _, formula := range message.GetFormulas() {
		expression, expressionErr := expressionFromProto(formula.GetExpression(), 0)
		if expressionErr != nil {
			return fail(fmt.Errorf("formula %s: %w", formula.GetName(), expressionErr))
		}
		formulas = append(formulas, query.Formula{Name: formula.GetName(), Expression: expression})
	}
	published, err := h.build(ctx, message.GetBuildId())
	if err != nil {
		return fail(err)
	}

	result, err := h.reader.Aggregate(ctx, published.ID, table, query.AggregateRequest{
		Scope:     scopeFromProto(message.GetScope()),
		Where:     where,
		GroupBy:   message.GetGroupBy(),
		Measures:  measures,
		Formulas:  formulas,
		Having:    having,
		OrderBy:   ordersFromProto(message.GetOrderBy()),
		Limit:     message.GetPage().GetLimit(),
		Offset:    message.GetPage().GetOffset(),
		WithTotal: message.GetWithTotal(),
	})
	if err != nil {
		return fail(err)
	}
	return connect.NewResponse(&analyticsv1.AggregateResponse{
		Columns:     result.Columns,
		Rows:        rowsToProto(result.Rows),
		Total:       result.Total,
		Build:       &analyticsv1.BuildRef{BuildId: published.ID},
		PublishedAt: optionalTimestamp(published.PublishedAt),
	}), nil
}

var aggregateFunctions = map[analyticsv1.AggregateFunction]query.AggregateFunction{
	analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_COUNT_DISTINCT: query.CountDistinct,
	analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_SUM:            query.Sum,
	analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_MAX:            query.Max,
}

var arithmeticOperators = map[analyticsv1.ArithmeticOperator]query.ArithmeticOperator{
	analyticsv1.ArithmeticOperator_ARITHMETIC_OPERATOR_ADD:      query.Add,
	analyticsv1.ArithmeticOperator_ARITHMETIC_OPERATOR_SUBTRACT: query.Subtract,
	analyticsv1.ArithmeticOperator_ARITHMETIC_OPERATOR_MULTIPLY: query.Multiply,
	analyticsv1.ArithmeticOperator_ARITHMETIC_OPERATOR_DIVIDE:   query.Divide,
}

// maxExpressionDepth bounds the nesting of a formula, so a malicious request
// cannot exhaust the stack while it is converted.
const maxExpressionDepth = 16

func expressionFromProto(expression *analyticsv1.Expression, depth int) (query.Expression, error) {
	if depth > maxExpressionDepth {
		return query.Expression{}, fmt.Errorf("%w: expression nested deeper than %d", query.ErrInvalid, maxExpressionDepth)
	}
	switch kind := expression.GetKind().(type) {
	case *analyticsv1.Expression_Measure:
		if kind.Measure == "" {
			return query.Expression{}, fmt.Errorf("%w: expression names no measure", query.ErrInvalid)
		}
		return query.Expression{Measure: kind.Measure}, nil
	case *analyticsv1.Expression_Integer:
		return query.Expression{Integer: kind.Integer}, nil
	case *analyticsv1.Expression_Arithmetic:
		operator, known := arithmeticOperators[kind.Arithmetic.GetOp()]
		if !known {
			return query.Expression{}, fmt.Errorf("%w: unknown arithmetic operator", query.ErrInvalid)
		}
		left, err := expressionFromProto(kind.Arithmetic.GetLeft(), depth+1)
		if err != nil {
			return query.Expression{}, err
		}
		right, err := expressionFromProto(kind.Arithmetic.GetRight(), depth+1)
		if err != nil {
			return query.Expression{}, err
		}
		return query.Expression{Operator: operator, Left: &left, Right: &right}, nil
	default:
		return query.Expression{}, fmt.Errorf("%w: empty expression", query.ErrInvalid)
	}
}

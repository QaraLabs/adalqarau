//nolint:errcheck
package contractsumincrease_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type contractDiffDBStub struct {
	execFunc     func(context.Context, string, ...any) (pgconn.CommandTag, error)
	queryFunc    func(context.Context, string, ...any) (pgx.Rows, error)
	queryRowFunc func(context.Context, string, ...any) pgx.Row
}

func (s contractDiffDBStub) Exec(
	ctx context.Context,
	query string,
	args ...any,
) (pgconn.CommandTag, error) {
	if s.execFunc != nil {
		return s.execFunc(ctx, query, args...)
	}

	return pgconn.CommandTag{}, errors.New("unexpected Exec call")
}

func (s contractDiffDBStub) Query(
	ctx context.Context,
	query string,
	args ...any,
) (pgx.Rows, error) {
	if s.queryFunc != nil {
		return s.queryFunc(ctx, query, args...)
	}

	return nil, errors.New("unexpected Query call")
}

func (s contractDiffDBStub) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if s.queryRowFunc != nil {
		return s.queryRowFunc(ctx, query, args...)
	}

	return contractDiffRowStub{err: errors.New("unexpected QueryRow call")}
}

type contractDiffRowStub struct {
	values []any
	err    error
}

func (r contractDiffRowStub) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) > len(r.values) {
		return fmt.Errorf(
			"not enough row values: got %d destinations, have %d values",
			len(dest),
			len(r.values),
		)
	}
	for i, value := range r.values {
		assignContractDiffScanValue(dest[i], value)
	}
	return nil
}

type contractDiffRowsStub struct {
	rows  [][]any
	index int
	err   error
}

func (r *contractDiffRowsStub) Close() {}

func (r *contractDiffRowsStub) Err() error {
	return r.err
}

func (r *contractDiffRowsStub) CommandTag() pgconn.CommandTag {
	return pgconn.NewCommandTag(fmt.Sprintf("SELECT %d", len(r.rows)))
}

func (r *contractDiffRowsStub) TypeMap() *pgtype.Map { return nil }

func (r *contractDiffRowsStub) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (r *contractDiffRowsStub) Next() bool {
	if r.index >= len(r.rows) {
		return false
	}
	r.index++
	return true
}

func (r *contractDiffRowsStub) Scan(dest ...any) error {
	values := r.rows[r.index-1]
	if len(dest) > len(values) {
		return fmt.Errorf(
			"not enough row values: got %d destinations, have %d values",
			len(dest),
			len(values),
		)
	}
	for i, value := range values {
		assignContractDiffScanValue(dest[i], value)
	}
	return nil
}

func (r *contractDiffRowsStub) Values() ([]any, error) {
	if r.index == 0 || r.index > len(r.rows) {
		return nil, nil
	}
	return r.rows[r.index-1], nil
}

func (r *contractDiffRowsStub) RawValues() [][]byte {
	return nil
}

func (r *contractDiffRowsStub) Conn() *pgx.Conn {
	return nil
}

func assignContractDiffScanValue(dest any, value any) {
	switch target := dest.(type) {
	case *int64:
		*target = value.(int64)
	case *int32:
		*target = value.(int32)
	case *float64:
		*target = value.(float64)
	case *string:
		*target = value.(string)
	case **string:
		if value == nil {
			*target = nil
			return
		}
		v := value.(string)
		*target = &v
	case *pgtype.Numeric:
		*target = value.(pgtype.Numeric)
	case *pgtype.Timestamptz:
		*target = value.(pgtype.Timestamptz)
	case *any:
		*target = value
	default:
		panic(fmt.Sprintf("unsupported scan target %T", dest))
	}
}

var _ pgx.Row = contractDiffRowStub{}
var _ pgx.Rows = (*contractDiffRowsStub)(nil)

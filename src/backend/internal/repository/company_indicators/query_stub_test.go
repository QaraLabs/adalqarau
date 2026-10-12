package companyindicators

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type recordedCall struct {
	query string
	args  []any
}

type queryPoolStub struct {
	queryCalls    []recordedCall
	queryRowCalls []recordedCall
}

func (p *queryPoolStub) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	p.queryCalls = append(p.queryCalls, recordedCall{query: query, args: args})
	return emptyRows{}, nil
}

func (p *queryPoolStub) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	p.queryRowCalls = append(p.queryRowCalls, recordedCall{query: query, args: args})
	return emptyRow{}
}

func (*queryPoolStub) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

type emptyRow struct{}

func (emptyRow) Scan(...any) error { return pgx.ErrNoRows }

type emptyRows struct{}

func (emptyRows) Close()                                       {}
func (emptyRows) Err() error                                   { return nil }
func (emptyRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (emptyRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (emptyRows) Next() bool                                   { return false }
func (emptyRows) Scan(...any) error                            { return nil }
func (emptyRows) Values() ([]any, error)                       { return nil, nil }
func (emptyRows) RawValues() [][]byte                          { return nil }
func (emptyRows) Conn() *pgx.Conn                              { return nil }
func (emptyRows) TypeMap() *pgtype.Map                         { return nil }

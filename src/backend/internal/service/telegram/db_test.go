//nolint:errcheck
package telegram_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	telegramrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/telegram"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type telegramDBStub struct {
	execFunc     func(context.Context, string, ...any) (pgconn.CommandTag, error)
	queryRowFunc func(context.Context, string, ...any) pgx.Row
}

func (s telegramDBStub) Exec(
	ctx context.Context,
	query string,
	args ...any,
) (pgconn.CommandTag, error) {
	if s.execFunc != nil {
		return s.execFunc(ctx, query, args...)
	}

	return pgconn.CommandTag{}, errors.New("unexpected Exec call")
}

func (s telegramDBStub) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query call")
}

func (s telegramDBStub) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if s.queryRowFunc != nil {
		return s.queryRowFunc(ctx, query, args...)
	}

	return telegramRowStub{err: errors.New("unexpected QueryRow call")}
}

type telegramRowStub struct {
	values []any
	err    error
}

func (r telegramRowStub) Scan(dest ...any) error {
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
		switch target := dest[i].(type) {
		case *int32:
			*target = value.(int32)
		case *string:
			*target = value.(string)
		case **int64:
			if value == nil {
				*target = nil
				continue
			}
			v := value.(int64)
			*target = &v
		default:
			return fmt.Errorf("unsupported scan destination %T", target)
		}
	}

	return nil
}

func telegramQueriesWithUser(username string, telegramID *int64) *telegramrepo.Repository {
	return telegramrepo.NewRepository(db.New(telegramDBStub{
		queryRowFunc: func(context.Context, string, ...any) pgx.Row {
			var value any
			if telegramID != nil {
				value = *telegramID
			}

			return telegramRowStub{
				values: []any{int32(1), username, value},
			}
		},
	}))
}

//nolint:errcheck
package admin_test

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type adminDBStub struct {
	recentActions      [][]any
	recentActionsErr   error
	recentActionsArgs  []any
	recentActionsTotal int64
	recentCountErr     error
	recentCountArgs    []any

	companyReports      [][]any
	companyReportsErr   error
	companyReportsArgs  []any
	companyReportsTotal int64
	companyCountArgs    []any

	unloads          [][]any
	unloadsErr       error
	unloadsArgs      []any
	unloadsTotal     int64
	unloadsCountArgs []any

	unloadURLs    []string
	reportObjects [][]any
	truncated     bool

	unloadByID      []any
	unloadByIDErr   error
	deletedUnloadID int64
	deleteUnloadErr error

	reportByID      []any
	reportByIDErr   error
	deletedReportID int64
	deleteReportErr error
}

func newAdminService(dbStub *adminDBStub, storage ...admin.ReportStorage) *admin.Service {
	return admin.NewService(adminrepo.NewRepository(db.New(dbStub)), storage...)
}

func (s *adminDBStub) Exec(
	_ context.Context,
	query string,
	_ ...interface{},
) (pgconn.CommandTag, error) {
	if strings.Contains(query, "TRUNCATE TABLE unload_requests") {
		s.truncated = true
		return pgconn.NewCommandTag("TRUNCATE TABLE"), nil
	}
	return pgconn.CommandTag{}, fmt.Errorf("unexpected exec query: %s", query)
}

func (s *adminDBStub) Query(
	_ context.Context,
	query string,
	args ...interface{},
) (pgx.Rows, error) {
	switch {
	case strings.Contains(query, "FROM indicator_events ie"):
		s.recentActionsArgs = args
		if s.recentActionsErr != nil {
			return nil, s.recentActionsErr
		}
		return &adminRows{values: s.recentActions}, nil
	case strings.Contains(query, "FROM company_reports") && strings.Contains(query, "ORDER BY"):
		s.companyReportsArgs = args
		if s.companyReportsErr != nil {
			return nil, s.companyReportsErr
		}
		return &adminRows{values: s.companyReports}, nil
	case strings.Contains(query, "FROM unload_requests") && strings.Contains(query, "ORDER BY"):
		s.unloadsArgs = args
		if s.unloadsErr != nil {
			return nil, s.unloadsErr
		}
		return &adminRows{values: s.unloads}, nil
	case strings.Contains(query, "SELECT url") && strings.Contains(query, "FROM unload_requests"):
		values := make([][]any, len(s.unloadURLs))
		for i, rawURL := range s.unloadURLs {
			values[i] = []any{rawURL}
		}
		return &adminRows{values: values}, nil
	case strings.Contains(query, "SELECT bucket, object_key") && strings.Contains(query, "FROM company_reports"):
		return &adminRows{values: s.reportObjects}, nil
	default:
		return nil, fmt.Errorf("unexpected query: %s", query)
	}
}

func (s *adminDBStub) QueryRow(
	_ context.Context,
	query string,
	args ...interface{},
) pgx.Row {
	switch {
	case strings.Contains(query, "COUNT(*)") && strings.Contains(query, "indicator_events"):
		s.recentCountArgs = args
		return adminRow{values: []any{s.recentActionsTotal}, err: s.recentCountErr}
	case strings.Contains(query, "COUNT(*)") && strings.Contains(query, "company_reports"):
		s.companyCountArgs = args
		return adminRow{values: []any{s.companyReportsTotal}}
	case strings.Contains(query, "COUNT(*)") && strings.Contains(query, "unload_requests"):
		s.unloadsCountArgs = args
		return adminRow{values: []any{s.unloadsTotal}}
	case strings.Contains(query, "DELETE FROM unload_requests"):
		s.deletedUnloadID = args[0].(int64)
		return adminRow{values: []any{s.deletedUnloadID}, err: s.deleteUnloadErr}
	case strings.Contains(query, "FROM unload_requests") && strings.Contains(query, "WHERE id"):
		return adminRow{values: s.unloadByID, err: s.unloadByIDErr}
	case strings.Contains(query, "DELETE FROM company_reports"):
		s.deletedReportID = args[0].(int64)
		return adminRow{values: []any{s.deletedReportID}, err: s.deleteReportErr}
	case strings.Contains(query, "FROM company_reports") && strings.Contains(query, "WHERE id"):
		return adminRow{values: s.reportByID, err: s.reportByIDErr}
	default:
		return adminRow{err: fmt.Errorf("unexpected query row: %s", query)}
	}
}

type adminRow struct {
	values []any
	err    error
}

func (r adminRow) Scan(dest ...interface{}) error {
	if r.err != nil {
		return r.err
	}
	for i, value := range r.values {
		assignAdminScanValue(dest[i], value)
	}
	return nil
}

type adminRows struct {
	values [][]any
	index  int
}

func (r *adminRows) Close() {}

func (r *adminRows) Err() error {
	return nil
}

func (r *adminRows) CommandTag() pgconn.CommandTag {
	return pgconn.NewCommandTag(fmt.Sprintf("SELECT %d", len(r.values)))
}

func (r *adminRows) FieldDescriptions() []pgconn.FieldDescription {
	return nil
}

func (r *adminRows) Next() bool {
	if r.index >= len(r.values) {
		return false
	}
	r.index++
	return true
}

func (r *adminRows) Scan(dest ...interface{}) error {
	values := r.values[r.index-1]
	for i, value := range values {
		assignAdminScanValue(dest[i], value)
	}
	return nil
}

func (r *adminRows) Values() ([]interface{}, error) {
	return nil, nil
}

func (r *adminRows) RawValues() [][]byte {
	return nil
}

func (r *adminRows) Conn() *pgx.Conn {
	return nil
}

func assignAdminScanValue(dest interface{}, value any) {
	switch target := dest.(type) {
	case *int64:
		*target = value.(int64)
	case *int32:
		*target = value.(int32)
	case *string:
		*target = value.(string)
	case **string:
		if value == nil {
			*target = nil
			return
		}
		valuePtr := value.(*string)
		*target = valuePtr
	case **int16:
		if value == nil {
			*target = nil
			return
		}
		valuePtr := value.(*int16)
		*target = valuePtr
	case *bool:
		*target = value.(bool)
	case *pgtype.Date:
		*target = pgtype.Date{Time: value.(time.Time), Valid: true}
	case *pgtype.Timestamp:
		*target = pgtype.Timestamp{Time: value.(time.Time), Valid: true}
	case *pgtype.Timestamptz:
		*target = pgtype.Timestamptz{Time: value.(time.Time), Valid: true}
	default:
		panic(fmt.Sprintf("unsupported scan target %T", dest))
	}
}

func optionalStringValue(value any) string {
	if value == nil {
		return ""
	}
	return *value.(*string)
}

func companyReportValues(
	id int64,
	bin string,
	reportDate time.Time,
	bucket string,
	objectKey string,
	isDeleted bool,
) []any {
	return []any{
		id,
		bin,
		reportDate,
		"1,2",
		"all",
		bucket,
		objectKey,
		"admin",
		reportDate,
		reportDate,
		isDeleted,
	}
}

var _ pgx.Rows = (*adminRows)(nil)

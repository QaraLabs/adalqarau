//nolint:errcheck
package admin_test

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type adminDBStub struct {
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

	unloadObjects [][]any
	reportObjects [][]any
	truncated     bool
	deleteAllErr  error
	queuedObjects [][]any
	queueOnDelete [][]any
	clearedQueue  []int64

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
	reportStorage := admin.ReportStorage(noopReportStorage{})
	if len(storage) > 0 {
		reportStorage = storage[0]
	}
	service, err := admin.NewService(admin.Dependencies{
		Logger: slog.New(slog.DiscardHandler), Repository: admin.NewStore(db.New(dbStub)), ReportStorage: reportStorage,
		Jobs: noJobs{},
	})
	if err != nil {
		panic(err)
	}
	return service
}

// noJobs is a job engine with nothing to report; these tests do not reach it.
type noJobs struct{}

func (noJobs) ScheduledJobs(context.Context) ([]adminmodel.CronJob, error) { return nil, nil }
func (noJobs) RunScheduledJob(context.Context, string) (adminmodel.Job, error) {
	return adminmodel.Job{}, adminmodel.ErrNotFound
}
func (noJobs) ListJobs(context.Context, adminmodel.JobsFilter) (adminmodel.JobsPage, error) {
	return adminmodel.JobsPage{}, nil
}
func (noJobs) RetryJob(context.Context, int64) (adminmodel.Job, error) {
	return adminmodel.Job{}, adminmodel.ErrNotFound
}
func (noJobs) SetSyncPaused(context.Context, bool) error { return nil }

type noopReportStorage struct{}

func (noopReportStorage) DeleteFile(context.Context, string, string) error { return nil }
func (noopReportStorage) GetBucket() string                                { return "reports" }

func (s *adminDBStub) Exec(
	_ context.Context,
	query string,
	args ...any,
) (pgconn.CommandTag, error) {
	if strings.Contains(query, "TRUNCATE TABLE unload_requests") {
		s.truncated = true
		return pgconn.NewCommandTag("TRUNCATE TABLE"), nil
	}
	if strings.Contains(query, "DELETE FROM export_object_cleanup_queue") {
		id := args[0].(int64)
		s.clearedQueue = append(s.clearedQueue, id)
		for i, object := range s.queuedObjects {
			if object[0] == id {
				s.queuedObjects = append(s.queuedObjects[:i], s.queuedObjects[i+1:]...)
				break
			}
		}
		return pgconn.NewCommandTag("DELETE 1"), nil
	}
	return pgconn.CommandTag{}, fmt.Errorf("unexpected exec query: %s", query)
}

func (s *adminDBStub) Query(
	_ context.Context,
	query string,
	args ...any,
) (pgx.Rows, error) {
	switch {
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
	case strings.Contains(query, "SELECT output_bucket, output_key") && strings.Contains(query, "FROM unload_requests"):
		return &adminRows{values: s.unloadObjects}, nil
	case strings.Contains(query, "SELECT bucket, object_key") && strings.Contains(query, "FROM company_reports"):
		return &adminRows{values: s.reportObjects}, nil
	case strings.Contains(query, "FROM export_object_cleanup_queue"):
		return &adminRows{values: s.queuedObjects}, nil
	default:
		return nil, fmt.Errorf("unexpected query: %s", query)
	}
}

func (s *adminDBStub) QueryRow(
	_ context.Context,
	query string,
	args ...any,
) pgx.Row {
	switch {
	case strings.Contains(query, "WITH deleted_unloads AS"):
		if s.deleteAllErr != nil {
			return adminRow{err: s.deleteAllErr}
		}
		s.truncated = true
		s.queuedObjects = s.queueOnDelete
		return adminRow{values: []any{int32(2)}}
	case strings.Contains(query, "DELETE FROM unload_requests"):
		s.deletedUnloadID = args[0].(int64)
		if s.deleteUnloadErr == nil {
			s.queuedObjects = s.queueOnDelete
		}
		return adminRow{values: []any{s.deletedUnloadID}, err: s.deleteUnloadErr}
	case strings.Contains(query, "FROM unload_requests") && strings.Contains(query, "WHERE id"):
		return adminRow{values: s.unloadByID, err: s.unloadByIDErr}
	case strings.Contains(query, "DELETE FROM company_reports"):
		s.deletedReportID = args[0].(int64)
		if s.deleteReportErr == nil {
			s.queuedObjects = s.queueOnDelete
		}
		return adminRow{values: []any{s.deletedReportID}, err: s.deleteReportErr}
	case strings.Contains(query, "COUNT(*)") && strings.Contains(query, "company_reports"):
		s.companyCountArgs = args
		return adminRow{values: []any{s.companyReportsTotal}}
	case strings.Contains(query, "COUNT(*)") && strings.Contains(query, "unload_requests"):
		s.unloadsCountArgs = args
		return adminRow{values: []any{s.unloadsTotal}}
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

func (r adminRow) Scan(dest ...any) error {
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

func (r *adminRows) TypeMap() *pgtype.Map { return nil }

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

func (r *adminRows) Scan(dest ...any) error {
	values := r.values[r.index-1]
	for i, value := range values {
		assignAdminScanValue(dest[i], value)
	}
	return nil
}

func (r *adminRows) Values() ([]any, error) {
	return nil, nil
}

func (r *adminRows) RawValues() [][]byte {
	return nil
}

func (r *adminRows) Conn() *pgx.Conn {
	return nil
}

func assignAdminScanValue(dest any, value any) {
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

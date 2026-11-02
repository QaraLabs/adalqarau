package companyrisk

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

// contractsPerBatch is about how many contracts one batch of batch.sql joins
// with their scores. On the 2025 slice a batch took about 27 MiB plus
// 0.55 KiB per contract (60 MiB for 59 thousand, 158 MiB for 235 thousand),
// so a batch peaks near 300 MiB.
const contractsPerBatch = 500_000

var (
	//go:embed sql/prepare.sql
	prepareSQL string
	//go:embed sql/batch.sql
	batchSQL string
	//go:embed sql/trend.sql
	trendSQL string
)

// countContracts estimates how many contracts have a score in the trend's
// window. An estimate is enough to size the batches, and unlike an exact
// count it does not hold every identifier.
const countContracts = "SELECT uniq(contract_id) FROM ${build}.company_risk_trend_scores"

func run(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) error {
	asOf := params[ParamAsOf]
	if asOf != float64(int64(asOf)) || asOf <= 0 {
		return fmt.Errorf("%w: %s must be a positive whole number of seconds", module.ErrInvalid, ParamAsOf)
	}
	exec := func(what, sql string, args ...any) error {
		args = append(args, clickhouse.Named(ParamAsOf, asOf))
		for i, statement := range chdb.SplitStatements(sql) {
			if err := db.Exec(ctx, db.Render(statement, buildID), args...); err != nil {
				return fmt.Errorf("%s: statement %d: %w", what, i+1, err)
			}
		}
		return nil
	}

	if err := exec("prepare", prepareSQL); err != nil {
		return err
	}
	var contracts uint64
	if err := db.QueryRow(ctx, db.Render(countContracts, buildID)).Scan(&contracts); err != nil {
		return fmt.Errorf("count contracts of the trend: %w", err)
	}
	buckets := max(1, (contracts+contractsPerBatch-1)/contractsPerBatch)
	for bucket := range buckets {
		err := exec(fmt.Sprintf("trend, batch %d of %d", bucket+1, buckets), batchSQL,
			clickhouse.Named("bucket_count", buckets), clickhouse.Named("bucket", bucket))
		if err != nil {
			return err
		}
	}
	return exec("trend", trendSQL)
}

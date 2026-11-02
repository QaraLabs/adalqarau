// Package tendercompetition declares how much competition tenders draw: the
// average number of participants per tender in each financial year, and how
// many tenders had each number of participants.
//
// Both tables come from one module because they share the participant count
// of every tender, the largest part of the work.
//
// Memory does not grow with the history. Participants are counted in batches
// of tenders of a fixed size; tenders are matched with their direct contracts
// and participant counts by merging tables sorted by tender; and the average
// of each financial year is computed on its own.
package tendercompetition

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/yearly"
)

// ParamMaxParticipants is the participant count from which tenders share the
// last bucket of the distribution, labelled "N+".
const ParamMaxParticipants = "max_participants"

// participantsPerBatch is about how many participants one batch of
// tenders.sql counts. Counting distinct suppliers per tender took about
// 140 bytes per participant on the 2025 slice (467 MiB for 3.5 million), so a
// batch peaks near 550 MiB.
const participantsPerBatch = 4_000_000

var (
	//go:embed sql/prepare.sql
	prepareSQL string
	//go:embed sql/tenders.sql
	tendersSQL string
	//go:embed sql/distribution.sql
	distributionSQL string
	//go:embed sql/year.sql
	yearSQL string
)

func run(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) error {
	limit := params[ParamMaxParticipants]
	if limit != float64(int(limit)) || limit < 1 {
		return fmt.Errorf("%w: %s must be a positive whole number", module.ErrInvalid, ParamMaxParticipants)
	}
	step, err := yearly.New(db, buildID, params)
	if err != nil {
		return err
	}
	if err = step.Exec(ctx, prepareSQL); err != nil {
		return fmt.Errorf("prepare: %w", err)
	}

	var participants uint64
	count := db.Render("SELECT count() FROM ${build}.tender_participants", buildID)
	if err = db.QueryRow(ctx, count).Scan(&participants); err != nil {
		return fmt.Errorf("count participants: %w", err)
	}
	buckets := max(1, (participants+participantsPerBatch-1)/participantsPerBatch)
	for bucket := range buckets {
		err = step.Exec(ctx, tendersSQL,
			clickhouse.Named("bucket_count", buckets), clickhouse.Named("bucket", bucket))
		if err != nil {
			return fmt.Errorf("tenders, batch %d of %d: %w", bucket+1, buckets, err)
		}
	}

	if err = step.Exec(ctx, distributionSQL); err != nil {
		return fmt.Errorf("participant distribution: %w", err)
	}
	return step.EachYear(ctx, yearSQL)
}

// Module is the tender competition projection.
//
// Both tables are national: they are country-wide figures, and PostgreSQL
// shows them to every caller, also to one restricted to some regions.
var Module = module.Module{
	Name:   "tender_competition",
	Params: []string{ParamMaxParticipants, yearly.ParamMinYear, yearly.ParamMaxYear},
	Run:    run,
	Tables: []module.Table{
		{
			Name:     "tender_competition",
			National: true,
			Key:      []string{"exclude_direct_procurement", "fin_year"},
			Columns: []module.Column{
				// Whether the row leaves out tenders with a direct contract.
				{Name: "exclude_direct_procurement", Kind: module.Flag},
				{Name: "fin_year", Kind: module.Integer},
				// Rounded to four decimals.
				{Name: "avg_participants", Kind: module.Number},
				{Name: "total_tenders", Kind: module.Integer},
			},
		},
		{
			Name:     "participant_distribution",
			National: true,
			Key:      []string{"exclude_direct_procurement", "participant_count"},
			Columns: []module.Column{
				{Name: "exclude_direct_procurement", Kind: module.Flag},
				// The bucket: the participant count, at most max_participants.
				{Name: "participant_count", Kind: module.Integer},
				{Name: "tender_count", Kind: module.Integer},
				// The bucket as shown, such as "3" or "10+".
				{Name: "label", Kind: module.Text},
				// Tenders in all buckets of the same exclude_direct_procurement.
				{Name: "total_tenders", Kind: module.Integer},
			},
		},
	},
}

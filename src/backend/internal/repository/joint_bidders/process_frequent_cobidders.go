package jointbidders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	_pairCombinationSize   int16 = 2
	_tripleCombinationSize int16 = 3
)

func (r *Repository) Process(ctx context.Context, windowEnd time.Time) (bool, error) {
	const op = "joint_bidders.Service.Process"

	start := time.Now()
	run, err := r.queries.StartOrResumeJointBiddersRecalculation(
		ctx,
		db.StartOrResumeJointBiddersRecalculationParams{
			TargetThreshold: serviceconfig.DefaultFrequentCobiddersThreshold,
			ThroughYear:     int32(time.Now().UTC().Year()),
		},
	)
	if err != nil {
		return false, fmt.Errorf("%s: start or resume run: %w", op, err)
	}
	if !run.ShouldRun {
		logger.Info(ctx, "Frequent cobidder generation is already published",
			"analytics_pending", run.AnalyticsPending,
		)
		return run.AnalyticsPending, nil
	}

	var snapshot db.PrepareJointBiddersMembershipSnapshotRow
	for {
		if jointBiddersWindowElapsed(windowEnd) {
			logger.Info(ctx, "Frequent cobidder generation window ended; progress will resume", "run_id", run.ID)
			return false, nil
		}
		snapshot, err = r.queries.PrepareJointBiddersMembershipSnapshot(ctx, run.ID)
		if err != nil {
			return false, fmt.Errorf("%s: prepare membership snapshot chunk: %w", op, err)
		}
		if snapshot.Ready {
			break
		}
		if err = ctx.Err(); err != nil {
			return false, fmt.Errorf("%s: snapshot interrupted: %w", op, err)
		}
	}

	if jointBiddersWindowElapsed(windowEnd) {
		return false, nil
	}
	preflight, err := r.preflightFrequentCobidders(ctx, run.ID)
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	for _, combinationSize := range []int16{_pairCombinationSize, _tripleCombinationSize} {
		var paused bool
		paused, err = r.processCombinationBatches(ctx, run.ID, combinationSize, windowEnd)
		if err != nil {
			return false, fmt.Errorf("%s: %w", op, err)
		}
		if paused {
			logger.Info(ctx, "Frequent cobidder generation window ended; progress will resume", "run_id", run.ID)
			return false, nil
		}
		if combinationSize == _pairCombinationSize {
			preflight, err = r.preflightFrequentCobidders(ctx, run.ID)
			if err != nil {
				return false, fmt.Errorf("%s: post-pair %w", op, err)
			}
		}
	}

	for _, participantCount := range []int16{_pairCombinationSize, _tripleCombinationSize} {
		if jointBiddersWindowElapsed(windowEnd) {
			return false, nil
		}
		if _, err = r.queries.ProcessJointBiddersCollusion(ctx, db.ProcessJointBiddersCollusionParams{
			RunID:            run.ID,
			ParticipantCount: participantCount,
		}); err != nil {
			return false, fmt.Errorf("%s: process collusion participant count %d: %w", op, participantCount, err)
		}
	}
	if _, err = r.queries.PublishJointBiddersCollusion(ctx, run.ID); err != nil {
		return false, fmt.Errorf("%s: publish collusion evidence: %w", op, err)
	}

	var publication db.PublishJointBiddersRecalculationRow
	for {
		if jointBiddersWindowElapsed(windowEnd) {
			logger.Info(ctx, "Frequent cobidder publication window ended; progress will resume", "run_id", run.ID)
			return false, nil
		}
		publication, err = r.queries.PublishJointBiddersRecalculation(ctx, run.ID)
		if err != nil {
			return false, fmt.Errorf("%s: publish run %d: %w", op, run.ID, err)
		}
		if publication.Published {
			break
		}
		if !publication.Progressed {
			return false, fmt.Errorf("%s: publication validation or progress failed for run %d", op, run.ID)
		}
	}
	if cleanupErr := r.queries.CleanupRetainedJointBiddersRecalculations(ctx); cleanupErr != nil {
		logger.Warn(ctx, "Failed to clean retained frequent cobidder generations", logger.WithError(cleanupErr))
	}

	logger.Info(ctx, "Processed frequent cobidder generation",
		"run_id", run.ID,
		"published", publication.Published,
		"pair_candidates", preflight.PairCandidates,
		"triple_candidates", preflight.TripleCandidates,
		"estimated_staging_bytes", preflight.EstimatedStagingBytes,
		"snapshot_memberships", snapshot.MembershipCount,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return publication.Published, nil
}

func (r *Repository) preflightFrequentCobidders(
	ctx context.Context,
	runID int64,
) (db.PreflightJointBiddersRecalculationRow, error) {
	preflight, err := r.queries.PreflightJointBiddersRecalculation(ctx, runID)
	if err != nil {
		return preflight, fmt.Errorf("capacity preflight: %w", err)
	}
	if preflight.Allowed {
		return preflight, nil
	}
	reason := fmt.Sprintf("capacity preflight paused generation: %s", preflight.Reason)
	return preflight, r.markRecalculationFailed(ctx, runID, reason)
}

func (r *Repository) processCombinationBatches(
	ctx context.Context,
	runID int64,
	combinationSize int16,
	windowEnd time.Time,
) (bool, error) {
	const op = "joint_bidders.Service.processCombinationBatches"

	batches, err := r.queries.ListIncompleteJointBiddersBatches(
		ctx,
		db.ListIncompleteJointBiddersBatchesParams{RunID: runID, CombinationSize: combinationSize},
	)
	if err != nil {
		return false, fmt.Errorf("%s: list incomplete batches: %w", op, err)
	}

	for _, batch := range batches {
		for {
			if jointBiddersWindowElapsed(windowEnd) {
				return true, nil
			}
			stepStart := time.Now()
			var removedCount int32
			var upsertedCount int32
			var processedCandidates int32
			var completed bool

			switch combinationSize {
			case _pairCombinationSize:
				row, processErr := r.queries.ProcessJointBiddersPairBatch(
					ctx,
					db.ProcessJointBiddersPairBatchParams{RunID: runID, Year: batch.Year, Month: batch.Month},
				)
				if processErr != nil {
					return false, fmt.Errorf("%s: process pair batch %d-%02d: %w", op, batch.Year, batch.Month, processErr)
				}
				removedCount, upsertedCount, completed = row.RemovedCount, row.UpsertedCount, row.Completed
				processedCandidates = row.ProcessedCandidates
			case _tripleCombinationSize:
				row, processErr := r.queries.ProcessJointBiddersTripleBatch(
					ctx,
					db.ProcessJointBiddersTripleBatchParams{RunID: runID, Year: batch.Year, Month: batch.Month},
				)
				if processErr != nil {
					return false, fmt.Errorf("%s: process triple packet %d-%02d: %w", op, batch.Year, batch.Month, processErr)
				}
				removedCount, upsertedCount, completed = row.RemovedCount, row.UpsertedCount, row.Completed
				processedCandidates = row.ProcessedCandidates
			default:
				return false, fmt.Errorf("%s: unsupported combination size %d", op, combinationSize)
			}

			logger.Info(ctx, "Processed frequent cobidder packet",
				"run_id", runID,
				"combination_size", combinationSize,
				"year", batch.Year,
				"month", batch.Month,
				"processed_candidates", processedCandidates,
				"removed", removedCount,
				"upserted", upsertedCount,
				"completed", completed,
				"duration_ms", time.Since(stepStart).Milliseconds(),
			)
			if completed {
				break
			}
			if processedCandidates > 0 {
				gate, gateErr := r.queries.CheckJointBiddersPacketCapacity(ctx, runID)
				if gateErr != nil {
					return false, fmt.Errorf("%s: packet capacity gate: %w", op, gateErr)
				}
				if !gate.Allowed {
					reason := fmt.Sprintf("packet capacity gate paused generation: %s", gate.Reason)
					return false, fmt.Errorf("%s: %w", op, r.markRecalculationFailed(ctx, runID, reason))
				}
			}
			if processedCandidates <= 0 {
				reason := fmt.Sprintf("batch %d-%02d size %d made no progress", batch.Year, batch.Month, combinationSize)
				return false, fmt.Errorf("%s: %w", op, r.markRecalculationFailed(ctx, runID, reason))
			}
		}
	}
	return false, nil
}

func (r *Repository) markRecalculationFailed(ctx context.Context, runID int64, reason string) error {
	reasonErr := errors.New(reason)
	_, err := r.queries.MarkJointBiddersRecalculationFailed(
		ctx,
		db.MarkJointBiddersRecalculationFailedParams{RunID: runID, FailureReason: reason},
	)
	if err != nil {
		return errors.Join(reasonErr, fmt.Errorf("mark joint bidders recalculation %d failed: %w", runID, err))
	}
	return reasonErr
}

func jointBiddersWindowElapsed(windowEnd time.Time) bool {
	return !windowEnd.IsZero() && !time.Now().Before(windowEnd)
}

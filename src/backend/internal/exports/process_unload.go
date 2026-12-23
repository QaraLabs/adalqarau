package exports

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// errUnloadLeaseLost is an attempt finding that a newer attempt or a
// cancellation replaced its lease token.
var errUnloadLeaseLost = errors.New("unload lease was lost")

// ErrUnloadWaitsForBuild is an attempt that needs a build this release has not
// published yet. The request is waiting again and should be retried later
// without counting the attempt.
var ErrUnloadWaitsForBuild = errors.New("unload waits for the next analytics build")

// ProcessUnload makes one attempt at an export. River runs it with the ID its
// job carries, never two attempts of one job at once except after rescuing a
// stuck one, and sets final on the last attempt it will make.
//
// The claim gives the attempt a fresh lease token, which fences out any earlier
// attempt still running: it can no longer record, publish, or complete. It
// returns nil when the request needs no more work: it is gone, canceled, or
// settled, or a cancellation or newer attempt took it over. A failed attempt
// puts the request back to wait for River's next attempt or, when final,
// fails it and schedules its author's notice; either way the error is
// returned for River to retry or record.
func (s *Service) ProcessUnload(ctx context.Context, unloadID int64, final bool) error {
	attempt, err := s.repo.ClaimUnload(ctx, unloadID)
	if errors.Is(err, export.ErrNoPendingWork) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("claim unload %d: %w", unloadID, err)
	}

	unload := attempt.Unload
	if err = s.runUnloadAttempt(ctx, attempt); err != nil {
		if errors.Is(err, errUnloadLeaseLost) {
			// A cancellation or a newer attempt took the request over.
			s.logger.InfoContext(ctx, "Unload attempt lost its request", slog.Int64("unload_id", unload.ID))
			return nil
		}
		// A shutdown cancels the attempt, and River runs it again without
		// counting it, so the request is not failed yet. A timeout ends the
		// attempt with a deadline instead.
		if errors.Is(ctx.Err(), context.Canceled) {
			final = false
		}
		// After a deploy the next build is on its way and takes longer than
		// the attempts of an export.
		if errors.Is(err, apperror.ErrAnalyticsOutdated) && time.Since(unload.CreatedAt) < unloadBuildWait {
			final = false
			err = fmt.Errorf("%w: %w", ErrUnloadWaitsForBuild, err)
		}
		return errors.Join(
			fmt.Errorf("process unload %d: %w", unload.ID, err),
			s.failUnloadAttempt(ctx, unload, err, final),
		)
	}

	s.logger.InfoContext(ctx, "Successfully processed unload request", slog.Int64("unload_id", unload.ID))
	return nil
}

func (s *Service) runUnloadAttempt(ctx context.Context, attempt UnloadAttempt) error {
	if err := s.settleLeftovers(ctx, attempt); err != nil {
		return err
	}
	if s.allIndicatorsSpool == nil {
		return errors.New("export spool budget is not configured")
	}
	spoolCtx, releaseSpool, err := s.allIndicatorsSpool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("admit export spool: %w", err)
	}
	defer func() {
		if releaseErr := releaseSpool(); releaseErr != nil {
			s.logger.ErrorContext(spoolCtx, "Failed to release export spool", logging.WithError(releaseErr))
		}
	}()

	unload := attempt.Unload
	reader, fileName, err := s.generateExcelFile(spoolCtx, unload)
	if err != nil {
		if reader != nil {
			_ = reader.Close()
		}
		return fmt.Errorf("generate Excel file for unload %d: %w", unload.ID, err)
	}
	return s.uploadAndCompleteUnload(spoolCtx, unload, reader, fileName)
}

// settleLeftovers removes the objects an earlier attempt recorded and did not
// settle before this one records its own: a request has room for one of each.
// The claim fenced that attempt out, so its objects are stale.
func (s *Service) settleLeftovers(ctx context.Context, attempt UnloadAttempt) error {
	if staging := attempt.LeftoverStaging; staging != nil {
		if err := s.settleStaging(ctx, *staging); err != nil {
			return fmt.Errorf("settle an earlier attempt's staging object: %w", err)
		}
	}
	if publication := attempt.LeftoverPublication; publication != nil {
		if err := s.settlePublication(ctx, *publication); err != nil {
			return fmt.Errorf("settle an earlier attempt's publication: %w", err)
		}
	}
	return nil
}

// failUnloadAttempt records a failed attempt. It outlives the attempt's
// context, which River cancels at the timeout, because the request must still
// say what happened. A final attempt that cannot record its failure leaves the
// request in progress until ReconcileObjects gives up on it.
func (s *Service) failUnloadAttempt(ctx context.Context, unload export.Unload, cause error, final bool) error {
	settleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), unloadSettleTimeout)
	defer cancel()
	changed, err := s.repo.FailUnload(
		settleCtx, unload.ID, unload.LeaseToken, cause, final, s.queue.EnqueueFailureNotificationTx,
	)
	if err != nil {
		return fmt.Errorf("record unload %d failure: %w", unload.ID, err)
	}
	if !changed {
		s.logger.InfoContext(ctx, "Failed unload attempt no longer held its request", slog.Int64("unload_id", unload.ID))
	}
	return nil
}

// generateFileName creates a filename with format: {indicator_name}_{id}_{hash}.xlsx
// where hash is derived from the unload ID using the same password hashing algorithm.
func generateFileName(indicatorName string, id int64, secretKey string) (string, error) {
	// Validate secret key
	if secretKey == "" {
		return "", errors.New("secret key cannot be empty")
	}

	// Convert ID to string to use as input for hash generation
	idStr := strconv.FormatInt(id, 10)

	// Generate hash using HMAC-SHA256
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(idStr))
	fullHash := hex.EncodeToString(h.Sum(nil))

	const hashLength = 10
	// Take first 10 characters of the hash
	shortHash := fullHash
	if len(fullHash) > hashLength {
		shortHash = fullHash[:hashLength]
	}

	return fmt.Sprintf("%s_%d_%s.xlsx", indicatorName, id, shortHash), nil
}

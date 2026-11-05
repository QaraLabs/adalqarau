package exports

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

// NotifyUnloadCreated tells the export channel that a request was created.
// River may run it again after it succeeded, so the request records the notice
// and a repeat finds nothing to send. A notice whose record failed is sent
// again.
func (s *Service) NotifyUnloadCreated(ctx context.Context, unloadID int64) error {
	unload, err := s.repo.GetUnloadCreationNotification(ctx, unloadID)
	if errors.Is(err, export.ErrNoPendingWork) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = s.telegram.NotifyUnloadCreated(ctx, unload); err != nil {
		return fmt.Errorf("send unload creation notification: %w", err)
	}
	return s.repo.CompleteUnloadCreationNotification(ctx, unloadID)
}

// NotifyUnloadFailed tells the author of a request that failed for good. Like
// NotifyUnloadCreated, a repeat after it succeeded sends nothing.
func (s *Service) NotifyUnloadFailed(ctx context.Context, unloadID int64) error {
	unload, err := s.repo.GetUnloadFailureNotification(ctx, unloadID)
	if errors.Is(err, export.ErrNoPendingWork) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = s.telegram.NotifyUserUnloadCompleted(ctx, unload); err != nil {
		return fmt.Errorf("send unload failure notification: %w", err)
	}
	return s.repo.CompleteUnloadFailureNotification(ctx, unloadID)
}

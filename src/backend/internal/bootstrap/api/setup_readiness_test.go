package api

import (
	"context"
	"strings"
	"testing"
	"time"
)

type readinessQueries struct {
	Queries
	notificationIndexReady          bool
	notificationIndexWaitForContext bool
}

func (queries *readinessQueries) IsUnloadCreationNotificationQueueIndexReady(
	ctx context.Context,
) (bool, error) {
	if queries.notificationIndexWaitForContext {
		<-ctx.Done()
		return false, ctx.Err()
	}
	return queries.notificationIndexReady, nil
}

func TestUnloadCreationNotificationQueueReadinessRequiresExactIndex(t *testing.T) {
	if err := ensureUnloadCreationNotificationQueueReady(
		t.Context(),
		&readinessQueries{notificationIndexReady: true},
	); err != nil {
		t.Fatalf("ready notification queue index: %v", err)
	}

	err := ensureUnloadCreationNotificationQueueReady(t.Context(), &readinessQueries{})
	if err == nil || !strings.Contains(err.Error(), "exact ready, valid partial index") {
		t.Fatalf("invalid notification queue index error = %v", err)
	}
}

func TestDatabaseReadinessHasStartupDeadline(t *testing.T) {
	startedAt := time.Now()
	err := ensureDatabaseReadiness(
		t.Context(),
		&readinessQueries{notificationIndexWaitForContext: true},
		10*time.Millisecond,
	)
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("readiness deadline error = %v", err)
	}
	if elapsed := time.Since(startedAt); elapsed > time.Second {
		t.Fatalf("readiness deadline took %s", elapsed)
	}
}

package e2elifecycle

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

const (
	releaseTimeout = 5 * time.Second
	acquireTimeout = 5 * time.Second
)

type Manager struct {
	pool           *pgxpool.Pool
	queriesForConn QueriesForConn
}

type ReleaseFunc = func() error

type Queries interface {
	AcquireE2ESessionSharedLock(context.Context, int64) error
	AcquireE2ESessionExclusiveLock(context.Context, int64) error
	AcquireE2ETestRunLease(
		context.Context,
		db.AcquireE2ETestRunLeaseParams,
	) (pgtype.UUID, error)
	DeleteE2ETestRunLease(context.Context, pgtype.UUID) error
	ReleaseE2ESessionSharedLock(context.Context, int64) (bool, error)
	ReleaseE2ESessionExclusiveLock(context.Context, int64) (bool, error)
}

type QueriesForConn func(*pgxpool.Conn) Queries

func NewManager(pool *pgxpool.Pool, queriesForConn QueriesForConn) *Manager {
	return &Manager{pool: pool, queriesForConn: queriesForConn}
}

func (m *Manager) Acquire(
	ctx context.Context,
	actorID int32,
	runID string,
	operationKind string,
) (ReleaseFunc, error) {
	if m == nil || m.pool == nil || m.queriesForConn == nil {
		return nil, fmt.Errorf("E2E lifecycle manager is not configured")
	}
	parsedRunID, err := uuid.Parse(runID)
	if err != nil {
		return nil, fmt.Errorf("parse E2E run ID: %w", err)
	}

	acquireCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	conn, err := m.pool.Acquire(acquireCtx)
	if err != nil {
		return nil, fmt.Errorf("acquire E2E lease connection: %w", err)
	}
	releaseConnection := true
	defer func() {
		if releaseConnection {
			conn.Release()
		}
	}()
	queries := m.queriesForConn(conn)
	if err = queries.AcquireE2ESessionSharedLock(acquireCtx, authsvc.E2ELifecycleLockKey); err != nil {
		releaseConnection = false
		return nil, errors.Join(
			fmt.Errorf("lock E2E lifecycle: %w", err),
			discardConnection(conn),
		)
	}

	leaseID := uuid.New()
	insertedLeaseID, err := queries.AcquireE2ETestRunLease(acquireCtx, db.AcquireE2ETestRunLeaseParams{
		RunID:         pgtype.UUID{Bytes: parsedRunID, Valid: true},
		AppUserID:     actorID,
		LeaseID:       pgtype.UUID{Bytes: leaseID, Valid: true},
		OperationKind: operationKind,
	})
	if err != nil {
		registerErr := fmt.Errorf("register E2E run lease: %w", err)
		if unlockErr := releaseSharedLifecycleLock(queries); unlockErr != nil {
			releaseConnection = false
			return nil, errors.Join(registerErr, unlockErr, discardConnection(conn))
		}
		return nil, registerErr
	}
	if !insertedLeaseID.Valid || insertedLeaseID.Bytes != leaseID {
		registerErr := fmt.Errorf("register E2E run lease: run is not active")
		if unlockErr := releaseSharedLifecycleLock(queries); unlockErr != nil {
			releaseConnection = false
			return nil, errors.Join(registerErr, unlockErr, discardConnection(conn))
		}
		return nil, registerErr
	}
	releaseConnection = false

	var (
		once       sync.Once
		releaseErr error
	)
	return func() error {
		once.Do(func() {
			releaseCtx, releaseCancel := context.WithTimeout(context.Background(), releaseTimeout)
			defer releaseCancel()
			if deleteErr := queries.DeleteE2ETestRunLease(
				releaseCtx,
				pgtype.UUID{Bytes: leaseID, Valid: true},
			); deleteErr != nil {
				releaseErr = fmt.Errorf("delete E2E run lease: %w", deleteErr)
			}
			unlocked, unlockErr := queries.ReleaseE2ESessionSharedLock(
				releaseCtx, authsvc.E2ELifecycleLockKey,
			)
			if unlockErr != nil {
				releaseErr = errors.Join(
					releaseErr,
					fmt.Errorf("unlock E2E lifecycle: %w", unlockErr),
					discardConnection(conn),
				)
				return
			}
			if !unlocked {
				releaseErr = errors.Join(
					releaseErr,
					fmt.Errorf("unlock E2E lifecycle: lock was not held"),
					discardConnection(conn),
				)
				return
			}
			conn.Release()
		})
		return releaseErr
	}, nil
}

func (m *Manager) AcquireExclusive(ctx context.Context) (ReleaseFunc, error) {
	if m == nil || m.pool == nil || m.queriesForConn == nil {
		return nil, fmt.Errorf("E2E lifecycle manager is not configured")
	}
	acquireCtx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	conn, err := m.pool.Acquire(acquireCtx)
	if err != nil {
		return nil, fmt.Errorf("acquire exclusive E2E lifecycle connection: %w", err)
	}
	queries := m.queriesForConn(conn)
	if err = queries.AcquireE2ESessionExclusiveLock(
		acquireCtx,
		authsvc.E2ELifecycleLockKey,
	); err != nil {
		return nil, errors.Join(
			fmt.Errorf("lock exclusive E2E lifecycle: %w", err),
			discardConnection(conn),
		)
	}

	var (
		once       sync.Once
		releaseErr error
	)
	return func() error {
		once.Do(func() {
			releaseCtx, releaseCancel := context.WithTimeout(
				context.Background(),
				releaseTimeout,
			)
			defer releaseCancel()
			unlocked, unlockErr := queries.ReleaseE2ESessionExclusiveLock(
				releaseCtx,
				authsvc.E2ELifecycleLockKey,
			)
			if unlockErr != nil || !unlocked {
				if unlockErr != nil {
					releaseErr = fmt.Errorf("unlock exclusive E2E lifecycle: %w", unlockErr)
				} else {
					releaseErr = fmt.Errorf("unlock exclusive E2E lifecycle: lock was not held")
				}
				releaseErr = errors.Join(releaseErr, discardConnection(conn))
				return
			}
			conn.Release()
		})
		return releaseErr
	}, nil
}

func releaseSharedLifecycleLock(queries Queries) error {
	releaseCtx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()
	unlocked, err := queries.ReleaseE2ESessionSharedLock(
		releaseCtx,
		authsvc.E2ELifecycleLockKey,
	)
	if err != nil {
		return fmt.Errorf("unlock E2E lifecycle: %w", err)
	}
	if !unlocked {
		return fmt.Errorf("unlock E2E lifecycle: lock was not held")
	}
	return nil
}

func discardConnection(conn *pgxpool.Conn) error {
	rawConnection := conn.Hijack()
	closeCtx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()
	if err := rawConnection.Close(closeCtx); err != nil {
		return fmt.Errorf("close E2E lifecycle connection: %w", err)
	}
	return nil
}

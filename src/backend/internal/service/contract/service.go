package contract

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const syncStatusPending = "pending"

//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"
type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type Service struct {
	pool       *pgxpool.Pool
	queries    *db.Queries
	configRepo ConfigRepository
}

func NewContractService(pool *pgxpool.Pool, configRepo ConfigRepository) *Service {
	var queries *db.Queries
	if pool != nil {
		queries = db.New(pool)
	}

	return &Service{
		pool:       pool,
		queries:    queries,
		configRepo: configRepo,
	}
}

func (s *Service) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	const op = "contract.Service.GetLastSyncTime"

	lastSyncTime, err := s.queries.GetLastSyncTime(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Now().AddDate(0, 0, -7), nil
		}
		return time.Time{}, fmt.Errorf("%s: %w", op, err)
	}
	if !lastSyncTime.Valid {
		return time.Now().AddDate(0, 0, -7), nil
	}
	return lastSyncTime.Time, nil
}

func (s *Service) UpdateLastSyncTime(
	ctx context.Context,
	entityType string,
	syncTime time.Time,
) error {
	const op = "contract.Service.UpdateLastSyncTime"

	err := s.queries.UpsertLastSyncTime(ctx, db.UpsertLastSyncTimeParams{
		EntityType: entityType,
		LastSyncTime: pgtype.Timestamptz{
			Time:  syncTime,
			Valid: true,
		},
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
